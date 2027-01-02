//go:build pact

// Consumer-contract reception. This file replays the committed consumer pact
// of the daemon's only known client, the ONVIF bridge
// (contracts/pacts/emeet-onvif-bridge-emeet-pixyd.json), against the daemon's
// real HTTP stack, so the daemon's CI fails as soon as it stops answering that
// client as promised. The replay goes through the Pact FFI (cgo), so the file
// sits behind the `pact` build tag: a plain `go test ./...` never compiles it.
//
// Run it (libpact_ffi 0.5.x must be installed):
//
//	go install github.com/pact-foundation/pact-go/v2@v2.9.2 && pact-go install --libDir "$HOME/.cache/pact-lib"
//	export PACT_LIB_DIR="$HOME/.cache/pact-lib"
//	export CGO_LDFLAGS="-L$PACT_LIB_DIR -Wl,-rpath,$PACT_LIB_DIR" # the tagged test binary links and loads the library
//	go test -tags=pact -count=1 -v -run '^TestPact_ProviderReplaysBridgeContract$' .
//
// Environment:
//
//	PACT_LIB_DIR   directory that holds libpact_ffi.so. Unset, or without the
//	               library: the test skips and says why.
//	PACT_REQUIRED  "1" turns that skip into a failure; CI sets it.
//	PACT_PACT_DIR  directory with the pact files to replay (default:
//	               contracts/pacts). A copy with one field changed must fail.
//
// The skip is the only soft spot that is reachable at run time: a test binary
// that links the library already loaded it. On a machine without the library
// `go test -tags=pact` fails to link before any test runs (`cannot find
// -lpact_ffi`), which the build tag keeps out of the untagged test run.

package main

import (
	"bufio"
	"context"
	"encoding/json/v2"
	"io"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sync/atomic"
	"testing"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	"github.com/pact-foundation/pact-go/v2/models"
	"github.com/pact-foundation/pact-go/v2/provider"
)

const (
	pactProviderName = "emeet-pixyd"
	pactLibDirEnv    = "PACT_LIB_DIR"
	pactRequiredEnv  = "PACT_REQUIRED"
	pactDirEnv       = "PACT_PACT_DIR"
	defaultPactDir   = "contracts/pacts"
	pactFFILibName   = "libpact_ffi.so"
	pactInstallHint  = "go install github.com/pact-foundation/pact-go/v2@v2.9.2 " +
		"&& pact-go install --libDir DIR"

	// The provider states of the pact, spelled exactly as the bridge's
	// consumer tests name them (its internal/realpixyd uses the same strings).
	pactStateOffline     = "the camera is offline"
	pactStateOnlineIdle  = "the camera is online and idle"
	pactStatePresetDoor  = "the camera is online and a preset named door exists"
	pactStateNoPresetXYZ = "the camera is online and no preset named xyz exists"
	pactStatePrivacy     = "the camera is online and in privacy mode"

	// pactDoorPreset is the preset the bridge's pact saves, loads and deletes.
	pactDoorPreset = "door"
)

// pactFile is the part of a pact file this test reads: who it was written
// for, and the provider state of every interaction. The verifier reads the
// whole file itself.
type pactFile struct {
	Provider     pactProvider     `json:"provider"`
	Interactions []pactInteraction `json:"interactions"`
}

type pactProvider struct {
	Name string `json:"name"`
}

type pactInteraction struct {
	Description    string              `json:"description"`
	ProviderStates []pactProviderState `json:"providerStates"`
}

type pactProviderState struct {
	Name string `json:"name"`
}

// pactStateSetup builds the daemon a provider state needs and returns the
// function the verifier calls before every interaction of that state, which
// puts that daemon back into the state.
type pactStateSetup func(t *testing.T) (*Daemon, func())

// TestPact_ProviderReplaysBridgeContract replays the bridge's consumer pact
// against the daemon: one daemon per provider state, each served through
// d.newHTTPServer() (the real mux and middleware stack) on a free loopback
// port. A state the pact names without a daemon here fails the test, so a
// re-recorded pact cannot add an unverified state quietly.
func TestPact_ProviderReplaysBridgeContract(t *testing.T) {
	t.Parallel()

	requirePactLibrary(t)

	files := pactFiles(t)
	interactions := readPacts(t, files)
	coverage := countPactStates(t, interactions)
	setups := pactStateSetups()

	requireKnownPactStates(t, coverage, setups)

	for _, state := range coverage.sorted() {
		t.Run(state, func(t *testing.T) { //nolint:paralleltest // one verifier at a time: the FFI and its log output are process-wide
			verifyPactState(t, state, files, coverage[state], setups[state])
		})
	}
}

// verifyPactState replays every interaction of one provider state against the
// daemon that state's setup builds and fails on any mismatch. The verifier's
// report (status, headers, body rules per interaction) goes to the test's
// log output; the error names the state and the verdict.
func verifyPactState(t *testing.T, state string, files []string, want int, setup pactStateSetup) {
	t.Helper()

	daemon, prepare := setup(t)
	baseURL := startStackServer(t, daemon).url

	var setups atomic.Int32

	err := provider.NewVerifier().VerifyProvider(t, provider.VerifyRequest{
		Provider:        pactProviderName,
		ProviderBaseURL: baseURL,
		PactFiles:       files,
		FilterState:     "^" + regexp.QuoteMeta(state) + "$",
		StateHandlers: models.StateHandlers{
			state: func(isSetup bool, _ models.ProviderState) (models.ProviderStateResponse, error) {
				if !isSetup {
					return nil, nil //nolint:nilnil // the StateHandler signature; a teardown injects nothing
				}

				prepare()
				setups.Add(1)

				return nil, nil //nolint:nilnil // the StateHandler signature; no value is injected
			},
		},
	})
	if err != nil {
		t.Fatalf("provider state %q: %v (the verifier's report is in the log output)", state, err)
	}

	// Guards against a state filter that selected nothing.
	if got := int(setups.Load()); got != want {
		t.Fatalf("verified %d interactions with state %q, the pact has %d", got, state, want)
	}

	t.Logf("state %q: %d interactions verified", state, want)
}

// requirePactLibrary skips unless the Pact FFI is installed: PACT_LIB_DIR
// must name a directory that holds libpact_ffi.so. PACT_REQUIRED=1 turns the
// skip into a failure, which is what CI sets.
func requirePactLibrary(t *testing.T) {
	t.Helper()

	problem := pactLibraryProblem()
	if problem == "" {
		return
	}

	if os.Getenv(pactRequiredEnv) == "1" {
		t.Fatalf("%s; PACT_REQUIRED=1, so this is a failure and not a skip", problem)
	}

	t.Skipf("%s; skipping the consumer-contract replay (CI sets PACT_REQUIRED=1)", problem)
}

// pactLibraryProblem says what is missing for the replay, or nothing.
func pactLibraryProblem() string {
	dir := os.Getenv(pactLibDirEnv)
	if dir == "" {
		return pactLibDirEnv + " is not set: it names the directory that holds " + pactFFILibName +
			" (" + pactInstallHint + ")"
	}

	if _, err := os.Stat(filepath.Join(dir, pactFFILibName)); err != nil {
		return pactFFILibName + " is missing from " + dir + " (" + pactInstallHint + ")"
	}

	return ""
}

// pactFiles returns the pact files to replay: every *.json of PACT_PACT_DIR,
// or of the committed contracts/pacts directory.
func pactFiles(t *testing.T) []string {
	t.Helper()

	dir := os.Getenv(pactDirEnv)
	if dir == "" {
		dir = defaultPactDir
	}

	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		t.Fatalf("list the pact files in %s: %v", dir, err)
	}

	if len(files) == 0 {
		t.Fatalf("no pact files in %s: the consumer pact is committed under %s", dir, defaultPactDir)
	}

	slices.Sort(files)

	return files
}

// readPacts reads every pact file; each must be written for this provider.
func readPacts(t *testing.T, files []string) []pactInteraction {
	t.Helper()

	var interactions []pactInteraction

	for _, file := range files {
		interactions = append(interactions, readPact(t, file)...)
	}

	return interactions
}

func readPact(t *testing.T, file string) []pactInteraction {
	t.Helper()

	body, err := os.ReadFile(file)
	if err != nil {
		t.Fatalf("read the pact %s: %v", file, err)
	}

	var parsed pactFile

	if err := json.Unmarshal(body, &parsed); err != nil {
		t.Fatalf("parse the pact %s: %v", file, err)
	}

	if parsed.Provider.Name != pactProviderName {
		t.Fatalf("the pact %s is written for provider %q, want %q", file, parsed.Provider.Name, pactProviderName)
	}

	return parsed.Interactions
}

// pactCoverage counts the interactions of each provider state.
type pactCoverage map[string]int

// countPactStates counts the interactions per state and fails an interaction
// that does not name exactly one state (the bridge's consumer tests give one).
func countPactStates(t *testing.T, interactions []pactInteraction) pactCoverage {
	t.Helper()

	coverage := pactCoverage{}

	for _, interaction := range interactions {
		states := interaction.ProviderStates
		if len(states) != 1 {
			t.Fatalf("interaction %q names %d provider states, want 1", interaction.Description, len(states))
		}

		coverage[states[0].Name]++
	}

	return coverage
}

// sorted returns the states in a stable order.
func (c pactCoverage) sorted() []string {
	return slices.Sorted(maps.Keys(c))
}

// requireKnownPactStates fails naming every state of the pact that has no
// daemon in setups: such interactions would run against no premise at all.
func requireKnownPactStates(t *testing.T, coverage pactCoverage, setups map[string]pactStateSetup) {
	t.Helper()

	var unknown []string

	for _, state := range coverage.sorted() {
		if _, known := setups[state]; !known {
			unknown = append(unknown, state)
		}
	}

	if len(unknown) > 0 {
		t.Fatalf("the pact names provider states without a daemon in this test, add them to pactStateSetups: %q", unknown)
	}
}

// pactStateSetups maps every provider state the bridge's pact names to the
// daemon that state needs. An online state runs against the HID simulator, and
// no daemon here ever probes the real sysfs: on a machine with a camera
// wired, the probe would find it and end the state's premise (the stub the
// API contract tests use for the same reason).
func pactStateSetups() map[string]pactStateSetup {
	return map[string]pactStateSetup{
		pactStateOffline: offlinePactDaemon,
		pactStateOnlineIdle: simulatorPactDaemon(pixy.DesiredIdle, func(daemon *Daemon) {
			setGestureEnabled(daemon, false)
			setPresets(daemon, pixy.PresetMap{})
		}),
		pactStatePresetDoor: simulatorPactDaemon(pixy.DesiredIdle, func(daemon *Daemon) {
			setPresets(daemon, pixy.PresetMap{pactDoorPreset: {Pan: -40, Tilt: 5, Zoom: 120}})
		}),
		pactStateNoPresetXYZ: simulatorPactDaemon(pixy.DesiredIdle, func(daemon *Daemon) {
			setPresets(daemon, pixy.PresetMap{})
		}),
		pactStatePrivacy: simulatorPactDaemon(pixy.DesiredPrivacy, nil),
	}
}

// offlinePactDaemon is "the camera is offline": no video node and no HID
// node, the mode intent unchanged, as on a real build without a camera.
func offlinePactDaemon(t *testing.T) (*Daemon, func()) {
	t.Helper()

	daemon := newTestDaemon(t, pixy.DesiredPrivacy, "", "")
	daemon.deps.probeDevices = func([]pixy.USBProductID) probeResult { return probeResult{} }

	return daemon, func() { setCameraMode(daemon, pixy.DesiredPrivacy) }
}

// simulatorPactDaemon is an online state: a protocol-faithful simulated
// camera behind both device nodes, its live view ending after one frame
// (withOneFrameStream). Before every interaction the daemon is put back into
// mode, then extra (nil does nothing) restores the rest of the state.
func simulatorPactDaemon(mode pixy.DesiredCameraMode, extra func(*Daemon)) pactStateSetup {
	return func(t *testing.T) (*Daemon, func()) {
		t.Helper()

		_, withSimulator := withPixySimulator()
		daemon := newTestDaemon(t, mode, testVideoDev, testHIDDev, withSimulator, withOneFrameStream())
		daemon.deps.probeDevices = func([]pixy.USBProductID) probeResult {
			return probeResult{VideoDev: testVideoDev, HidrawDev: testHIDDev}
		}

		return daemon, func() {
			setCameraMode(daemon, mode)
			if extra != nil {
				extra(daemon)
			}
		}
	}
}

// withOneFrameStream stands in for the ffmpeg capture behind the openStream
// seam (deps.go). The first open delivers one JPEG frame and ends; every later
// open refuses with the daemon's own "camera gone" refusal, which makes the
// frame hub end every viewer's response at once instead of restarting the
// capture for as long as a viewer stays. The pact verifier reads a whole
// response before it matches one, so the live view must end (the bridge's
// fake-pixyd limits its stream for the same reason); the pact pins the status
// and the content type of the live view, not its frames.
func withOneFrameStream() testDaemonOption {
	var opens atomic.Int32

	return func(d *Daemon) {
		d.deps.openStream = func(context.Context, string) (*bufio.Reader, func(), error) {
			if opens.Add(1) > 1 {
				return nil, nil, errStreamNoDevice
			}

			reader, stop := oneFrameReader()

			return reader, stop, nil
		}
	}
}

// oneFrameReader is a capture source that yields testJPEGFrame once, then EOF.
func oneFrameReader() (*bufio.Reader, func()) {
	pipeReader, pipeWriter := io.Pipe()

	go func() {
		defer func() { _ = pipeWriter.Close() }()

		_, _ = pipeWriter.Write(testJPEGFrame)
	}()

	return bufio.NewReaderSize(pipeReader, streamBufSize), func() { _ = pipeWriter.Close() }
}
