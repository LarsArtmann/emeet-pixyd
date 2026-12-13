//go:build linux

package main

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	errorfamily "github.com/larsartmann/go-error-family"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	// lifecycleTimeout bounds every wait for a lifecycle transition; it is
	// generous because the machine running the suite can be slow.
	lifecycleTimeout = 30 * time.Second
	// lifecycleDialTimeout bounds one TCP dial to the daemon's web port.
	lifecycleDialTimeout = 2 * time.Second
	// lifecycleHTTPTimeout bounds one request to the daemon's web server.
	lifecycleHTTPTimeout = 5 * time.Second
	// lifecyclePollInterval is the short poll interval the polling spec configures.
	lifecyclePollInterval = 20 * time.Millisecond
	// lifecycleMinProbes is the number of polls that prove the poll loop runs.
	lifecycleMinProbes = 2
	// lifecycleProbeStep is the amount the counting probe stub adds per call.
	lifecycleProbeStep = 1
	// lifecycleDoneBuffer lets Run deliver its result without a waiting receiver.
	lifecycleDoneBuffer = 1
	// lifecycleEphemeralAddr asks the kernel for any free loopback port.
	lifecycleEphemeralAddr = "127.0.0.1:0"
	// lifecycleFileMode is the permission of the regular file that blocks the socket path.
	lifecycleFileMode = 0o600
	// lifecycleExitHelperEnv names the error family the exit helper dies with.
	lifecycleExitHelperEnv = "EMEET_PIXYD_SPEC_EXIT_HELPER"
	// lifecycleExitHelperArg runs only the exit helper inside the child test binary.
	lifecycleExitHelperArg = "-test.run=^TestExitHelper$"
	// lifecycleExitCode and lifecycleExitMessage build the error the exit helper carries.
	lifecycleExitCode    = "spec.exit"
	lifecycleExitMessage = "boom"
	// lifecycleDaemonDirEnv turns the exit helper into a daemon running the real
	// Run method: the value is the daemon's state directory.
	lifecycleDaemonDirEnv = "EMEET_PIXYD_SPEC_DAEMON_DIR"
	// lifecycleDaemonWebEnv is the web address that daemon binds, when given.
	lifecycleDaemonWebEnv = "EMEET_PIXYD_SPEC_DAEMON_WEB_ADDR"
	// lifecycleDaemonSinkEnv makes the daemon child keep catching SIGTERM for
	// the rest of its life, so a repeated SIGTERM that lands after Run released
	// its own handler cannot end the test binary through the default action.
	lifecycleDaemonSinkEnv = "EMEET_PIXYD_SPEC_DAEMON_SINK"
	// lifecycleStateDirPattern prefixes the state directory of a daemon child.
	// It lives under /tmp because Unix socket paths must stay short.
	lifecycleStateDirPattern = "pxd-lifecycle-"
	// lifecycleSinkBuffer lets the daemon child's SIGTERM sink hold one signal.
	lifecycleSinkBuffer = 1
	// lifecycleStackBytes is the first size of the buffer holding every goroutine's stack.
	lifecycleStackBytes = 1 << 20
	// lifecycleAcceptLoopFrame names the accept loop inside a goroutine's stack.
	lifecycleAcceptLoopFrame = "(*Daemon).acceptUnixLoop("
	// lifecycleExitClean is how a child process reports an exit without an error.
	lifecycleExitClean = "exit status 0"
)

// lifecycleRunning is a daemon whose run method, all of Run but the wiring of
// the process signals, executes in a goroutine.
type lifecycleRunning struct {
	daemon *Daemon
	// signals stands in for the channel Run forwards the process signals into:
	// the spec owns it and hands the daemon its signals directly.
	signals chan os.Signal
	// done receives run's result exactly once.
	done chan error
	// stopped is closed once the result was collected into runErr.
	stopped chan struct{}
	runErr  error
}

// lifecycleChild is a daemon running the real Run method in a child process,
// the only place this suite can send a real signal: Ginkgo hooks SIGINT and
// SIGTERM in the test process and aborts the suite on the first one.
type lifecycleChild struct {
	// config locates the daemon's files inside the state directory the spec made.
	config pixy.Config
	// cmd is the child test binary running the daemon helper.
	cmd *exec.Cmd
	// output collects everything the child wrote.
	output *bytes.Buffer
	// done receives the child's Wait result exactly once.
	done chan error
	// ended is set once that result was collected into waitErr.
	ended bool
	// waitErr is the child's Wait result.
	waitErr error
}

// lifecycleReply is one answer of the daemon's web server.
type lifecycleReply struct {
	Status int
	Body   string
}

// lifecycleHealth mirrors the /api/health fields the lifecycle specs read.
type lifecycleHealth struct {
	Status  string `json:"status"`
	Version string `json:"version"`
}

// lifecycleNewDaemon builds a camera-less daemon for the real run method with
// every external effect stubbed so no hardware or real device scan is touched:
// the uevent listener is a no-op because the harness leaves it nil (the event
// loop would panic in its goroutine) and the device probe reports no device.
// The returned counter counts the probe calls.
func lifecycleNewDaemon() (*Daemon, *atomic.Int64) {
	GinkgoHelper()

	daemon := newSpecDaemon(pixy.DesiredPrivacy, "", "", withConfig(specShortDir()))
	probeCalls := &atomic.Int64{}

	daemon.deps.ueventListener = noopUeventListener{}
	daemon.deps.probeDevices = func([]pixy.USBProductID) probeResult {
		probeCalls.Add(lifecycleProbeStep)

		return probeResult{}
	}

	return daemon, probeCalls
}

// lifecycleLaunch starts the daemon's run method in a goroutine and registers
// the cleanup that stops the daemon should the spec end early.
//
// Safety rule: Ginkgo hooks SIGINT and SIGTERM in this process and aborts the
// whole suite on the first one, so no spec may send a real one here. The daemon
// reads its signals from a channel and the spec owns that channel, so the
// daemon is stopped through lifecycleSignal alone. Real signals go to a child
// process (lifecycleSpawn).
func lifecycleLaunch(daemon *Daemon) *lifecycleRunning {
	GinkgoHelper()

	running := &lifecycleRunning{
		daemon:  daemon,
		signals: make(chan os.Signal, lifecycleDoneBuffer),
		done:    make(chan error, lifecycleDoneBuffer),
		stopped: make(chan struct{}),
	}

	DeferCleanup(func() { _ = lifecycleStop(running) })

	go func() { running.done <- daemon.run(running.signals) }()

	return running
}

// lifecycleStart launches the daemon and waits until its control socket is bound.
func lifecycleStart(daemon *Daemon) *lifecycleRunning {
	GinkgoHelper()

	running := lifecycleLaunch(daemon)

	Eventually(daemon.config.SocketPath, lifecycleTimeout).Should(BeAnExistingFile())

	return running
}

// lifecycleSocketBound reports whether the daemon's control socket file exists.
func lifecycleSocketBound(daemon *Daemon) bool {
	_, statErr := os.Stat(daemon.config.SocketPath())

	return statErr == nil
}

// lifecycleSignal hands the running daemon a signal the way the kernel would
// deliver one into the channel Run forwards.
func lifecycleSignal(running *lifecycleRunning, sig syscall.Signal) {
	GinkgoHelper()

	Eventually(func() bool {
		select {
		case running.signals <- sig:
			return true
		default:
			return false
		}
	}, lifecycleTimeout).Should(BeTrue(), "the daemon did not take the %s signal", sig)
}

// lifecycleAwait waits until the daemon's run method has returned and reports
// its result. Calling it again afterwards replays the collected result.
func lifecycleAwait(running *lifecycleRunning) error {
	GinkgoHelper()

	select {
	case <-running.stopped:
		return running.runErr
	default:
	}

	var runErr error

	Eventually(running.done, lifecycleTimeout).Should(Receive(&runErr))

	running.runErr = runErr
	close(running.stopped)

	return runErr
}

// lifecycleStop asks the daemon to shut down the way systemd does, with
// SIGTERM, and reports its result. A daemon whose run method already returned
// is left alone, so the registered cleanup is harmless after a regular stop,
// and so is one that never bound its socket: it has already failed.
func lifecycleStop(running *lifecycleRunning) error {
	GinkgoHelper()

	select {
	case <-running.stopped:
		return running.runErr
	default:
	}

	if lifecycleSocketBound(running.daemon) {
		lifecycleSignal(running, syscall.SIGTERM)
	}

	return lifecycleAwait(running)
}

// lifecycleDial opens one connection to a control socket the way the CLI does
// and closes it again, so a poll can tell whether a daemon accepts.
func lifecycleDial(socketPath string) error {
	conn, dialErr := (&net.Dialer{}).DialContext(GinkgoT().Context(), "unix", socketPath)
	if dialErr != nil {
		return dialErr
	}

	return conn.Close()
}

// lifecycleStatus polls the control socket until the daemon answers the status
// command, the way the CLI does, and returns the reply.
func lifecycleStatus(daemon *Daemon) string {
	GinkgoHelper()

	return lifecycleStatusAt(daemon.config.SocketPath())
}

// lifecycleStatusAt is lifecycleStatus for a socket path, which also reaches a
// daemon running in a child process.
func lifecycleStatusAt(socketPath string) string {
	GinkgoHelper()

	ctx := GinkgoT().Context()

	var reply string

	Eventually(func() error {
		answer, sendErr := pixy.SendCommand(ctx, socketPath, cmdStatus)
		reply = answer

		return sendErr
	}, lifecycleTimeout).Should(Succeed())

	return reply
}

// lifecycleAcceptLoops counts the goroutines that are currently inside the
// daemon's accept loop, the goroutine a returning Run used to leave behind.
func lifecycleAcceptLoops() int {
	buffer := make([]byte, lifecycleStackBytes)

	for {
		written := runtime.Stack(buffer, true)
		if written < len(buffer) {
			return strings.Count(string(buffer[:written]), lifecycleAcceptLoopFrame)
		}

		buffer = make([]byte, len(buffer)*2)
	}
}

// lifecycleSpawn starts a daemon child with a fresh state directory and waits
// until its control socket accepts a connection. The extra environment entries
// configure the helper. The socket accepts only once Run registered the
// daemon's signal handlers, so every signal sent afterwards is caught. The
// child is killed when the spec ends before it exited.
func lifecycleSpawn(extraEnv ...string) *lifecycleChild {
	GinkgoHelper()

	stateDir, dirErr := os.MkdirTemp("/tmp", lifecycleStateDirPattern)
	Expect(dirErr).NotTo(HaveOccurred())
	DeferCleanup(func() { _ = os.RemoveAll(stateDir) })

	cmd := exec.CommandContext(GinkgoT().Context(), os.Args[0], lifecycleExitHelperArg)
	cmd.Env = slices.Concat(
		os.Environ(), extraEnv, []string{lifecycleDaemonDirEnv + "=" + stateDir},
	)

	output := &bytes.Buffer{}
	cmd.Stdout = io.MultiWriter(output, GinkgoWriter)
	cmd.Stderr = cmd.Stdout
	Expect(cmd.Start()).To(Succeed())

	child := &lifecycleChild{
		config: pixy.Config{StateDir: stateDir},
		cmd:    cmd,
		output: output,
		done:   make(chan error, lifecycleDoneBuffer),
	}

	go func() { child.done <- cmd.Wait() }()

	DeferCleanup(func() { _ = cmd.Process.Kill() })

	Eventually(func() error {
		return lifecycleDial(child.config.SocketPath())
	}, lifecycleTimeout).Should(Succeed())

	return child
}

// signal sends a real signal to the daemon child.
func (child *lifecycleChild) signal(sig syscall.Signal) {
	GinkgoHelper()

	Expect(child.cmd.Process.Signal(sig)).To(Succeed(), "sending %s to the daemon child", sig)
}

// exitState waits until the daemon child ended and reports how it ended:
// lifecycleExitClean for a normal exit, "signal: terminated" and alike when a
// signal ended it.
func (child *lifecycleChild) exitState() string {
	GinkgoHelper()

	if !child.ended {
		Eventually(child.done, lifecycleTimeout).Should(
			Receive(&child.waitErr),
			"the daemon child did not end within %s",
			lifecycleTimeout,
		)
		child.ended = true

		// A child ended by a signal cannot report a race it detected on exit.
		Expect(child.output.String()).NotTo(ContainSubstring("DATA RACE"))
	}

	return child.cmd.ProcessState.String()
}

// lifecycleExpectCleanExit asserts that the daemon child exited with code 0
// and shows everything it wrote otherwise.
func lifecycleExpectCleanExit(child *lifecycleChild) {
	GinkgoHelper()

	state := child.exitState()
	Expect(state).To(Equal(lifecycleExitClean), "daemon output:\n%s", child.output.String())
}

// lifecycleListen binds an ephemeral loopback port.
func lifecycleListen() net.Listener {
	GinkgoHelper()

	listener, listenErr := (&net.ListenConfig{}).Listen(
		GinkgoT().Context(), "tcp", lifecycleEphemeralAddr,
	)
	Expect(listenErr).NotTo(HaveOccurred())

	return listener
}

// lifecycleFreeAddr returns a loopback address whose port was free a moment
// ago: it listens on an ephemeral port, reads it and closes the listener again
// so the daemon can bind it.
func lifecycleFreeAddr() string {
	GinkgoHelper()

	listener := lifecycleListen()

	addr := listener.Addr().String()

	closeErr := listener.Close()
	Expect(closeErr).NotTo(HaveOccurred())

	return addr
}

// lifecycleOccupyPort binds an ephemeral loopback port and keeps it bound for
// the rest of the spec, so the daemon cannot bind it; it returns the address.
func lifecycleOccupyPort() string {
	GinkgoHelper()

	occupant := lifecycleListen()

	DeferCleanup(func() { _ = occupant.Close() })

	return occupant.Addr().String()
}

// lifecycleWebRefuses reports whether the address refuses a TCP connection.
func lifecycleWebRefuses(addr string) bool {
	conn, dialErr := (&net.Dialer{Timeout: lifecycleDialTimeout}).DialContext(
		GinkgoT().Context(), "tcp", addr,
	)
	if dialErr != nil {
		return true
	}

	_ = conn.Close()

	return false
}

// lifecycleFetch performs one GET against the daemon's web server without
// asserting, so it can be polled: the error stays non-nil until the server
// answers.
func lifecycleFetch(ctx context.Context, addr, path string) (lifecycleReply, error) {
	request, requestErr := http.NewRequestWithContext(
		ctx, http.MethodGet, "http://"+addr+path, nil,
	)
	if requestErr != nil {
		return lifecycleReply{}, requestErr
	}

	client := http.Client{Timeout: lifecycleHTTPTimeout}

	response, responseErr := client.Do(request)
	if responseErr != nil {
		return lifecycleReply{}, responseErr
	}

	defer response.Body.Close()

	body, readErr := io.ReadAll(response.Body)
	if readErr != nil {
		return lifecycleReply{}, readErr
	}

	return lifecycleReply{Status: response.StatusCode, Body: string(body)}, nil
}

// lifecycleExpectWeb polls until the daemon's web server answers the path and
// returns the status code with the body.
func lifecycleExpectWeb(addr, path string) lifecycleReply {
	GinkgoHelper()

	ctx := GinkgoT().Context()

	var reply lifecycleReply

	Eventually(func() error {
		fetched, fetchErr := lifecycleFetch(ctx, addr, path)
		reply = fetched

		return fetchErr
	}, lifecycleTimeout).Should(Succeed())

	return reply
}

// lifecycleDecodeHealth decodes a /api/health body, failing the spec when the
// daemon did not answer JSON.
func lifecycleDecodeHealth(body string) lifecycleHealth {
	GinkgoHelper()

	var health lifecycleHealth

	Expect(json.Unmarshal([]byte(body), &health)).To(Succeed())

	return health
}

// lifecycleExitError returns the project error the exit helper dies with.
func lifecycleExitError(family errorfamily.Family) error {
	return errorfamily.New(family, lifecycleExitCode, lifecycleExitMessage)
}

// lifecycleExitHelper runs this test binary's exit helper in a child process
// and returns the child's exit code with everything it wrote to stderr.
func lifecycleExitHelper(family errorfamily.Family) (int, string) {
	GinkgoHelper()

	var stderr bytes.Buffer

	cmd := exec.CommandContext(GinkgoT().Context(), os.Args[0], lifecycleExitHelperArg)

	cmd.Env = append(os.Environ(), lifecycleExitHelperEnv+"="+family.String())
	cmd.Stderr = &stderr

	runErr := cmd.Run()

	exitErr, ok := errors.AsType[*exec.ExitError](runErr)

	Expect(ok).To(BeTrue(), "the exit helper must exit by itself, got: %v", runErr)

	return exitErr.ExitCode(), stderr.String()
}

// lifecycleDaemonChild is the daemon mode of the exit helper: it runs a
// camera-less daemon, built like the in-process lifecycle subject, through the
// real Run method until a signal stops it. The child's exit code is the
// verdict, so everything Run gets wrong fails the test: an error from Run, a
// control socket that outlived it, a web port still accepting connections.
func lifecycleDaemonChild(t *testing.T, stateDir string) {
	t.Helper()

	daemon := newTestDaemon(
		t, pixy.DesiredPrivacy, "", "", withNoopV4L2(), withNoopParsePTZ(), withConfig(stateDir),
	)
	daemon.deps.ueventListener = noopUeventListener{}
	daemon.deps.probeDevices = func([]pixy.USBProductID) probeResult { return probeResult{} }

	webAddr := os.Getenv(lifecycleDaemonWebEnv)
	if webAddr != "" {
		daemon.config.WebAddr = webAddr
	}

	if os.Getenv(lifecycleDaemonSinkEnv) != "" {
		// Run releases its own SIGTERM handler when it returns, and a second
		// SIGTERM arriving after that would end the test binary through the
		// default action. The sink keeps catching it instead.
		sink := make(chan os.Signal, lifecycleSinkBuffer)
		signal.Notify(sink, syscall.SIGTERM)
	}

	runErr := daemon.Run()
	if runErr != nil {
		t.Fatalf("Run returned an error: %v", runErr)
	}

	if _, statErr := os.Stat(daemon.config.SocketPath()); statErr == nil {
		t.Errorf("the control socket %s still exists after Run returned", daemon.config.SocketPath())
	}

	if webAddr != "" {
		conn, dialErr := (&net.Dialer{Timeout: lifecycleDialTimeout}).DialContext(
			t.Context(), "tcp", webAddr,
		)
		if dialErr == nil {
			_ = conn.Close()

			t.Errorf("the web port %s still accepts connections after Run returned", webAddr)
		}
	}
}

// TestExitHelper is the child-process body of the specs that need a process of
// their own. When the environment variable names an error family it exits
// through exitWithDaemonError and never returns; when the environment variable
// names a state directory it runs a daemon until a signal stops it. Without
// either it returns at once, so the regular suite run never notices it.
//
//nolint:paralleltest // child-process helper for specs that need their own process, it must not run in parallel
func TestExitHelper(t *testing.T) {
	family := os.Getenv(lifecycleExitHelperEnv)
	if family != "" {
		exitWithDaemonError(lifecycleExitError(errorfamily.ParseFamily(family)))

		return
	}

	if stateDir := os.Getenv(lifecycleDaemonDirEnv); stateDir != "" {
		lifecycleDaemonChild(t, stateDir)
	}
}

var _ = Describe("Daemon lifecycle", func() {
	Context("when it starts", func() {
		It("returns an error without binding the control socket when the socket path cannot be created", func() {
			daemon, _ := lifecycleNewDaemon()
			daemon.config.WebAddr = lifecycleFreeAddr()

			notDir := filepath.Join(daemon.config.StateDir, "state")
			Expect(os.WriteFile(notDir, []byte("x"), lifecycleFileMode)).To(Succeed())

			daemon.config.StateDir = notDir

			running := lifecycleLaunch(daemon)

			runErr := lifecycleAwait(running)
			Expect(runErr).To(HaveOccurred())
			Expect(errorfamily.ExitCode(runErr)).NotTo(BeZero())
			Expect(lifecycleSocketBound(daemon)).To(BeFalse())
			Expect(lifecycleWebRefuses(daemon.config.WebAddr)).To(BeTrue())
		})

		It("answers the status command over the control socket", func() {
			daemon, _ := lifecycleNewDaemon()
			running := lifecycleStart(daemon)

			Expect(lifecycleStatus(daemon)).To(HavePrefix("camera=offline "))

			Expect(lifecycleStop(running)).NotTo(HaveOccurred())
		})

		It("answers the web API on its configured address", func() {
			daemon, _ := lifecycleNewDaemon()
			daemon.config.WebAddr = lifecycleFreeAddr()
			running := lifecycleStart(daemon)

			status := lifecycleExpectWeb(daemon.config.WebAddr, "/api/status")
			Expect(status.Status).To(Equal(http.StatusOK))
			Expect(status.Body).To(ContainSubstring(`"online":false`))

			health := lifecycleExpectWeb(daemon.config.WebAddr, "/api/health")
			Expect(health.Status).To(Equal(http.StatusServiceUnavailable))

			payload := lifecycleDecodeHealth(health.Body)
			Expect(payload.Status).To(Equal("offline"))
			Expect(payload.Version).To(Equal(buildVersion))

			Expect(lifecycleStop(running)).NotTo(HaveOccurred())
		})

		It("keeps polling for a camera on the configured interval", func() {
			daemon, probeCalls := lifecycleNewDaemon()
			daemon.config.PollInterval = lifecyclePollInterval
			running := lifecycleStart(daemon)

			Eventually(probeCalls.Load, lifecycleTimeout).Should(BeNumerically(">=", lifecycleMinProbes))

			seen := probeCalls.Load()

			Eventually(probeCalls.Load, lifecycleTimeout).Should(BeNumerically(">", seen))

			Expect(lifecycleStop(running)).NotTo(HaveOccurred())
		})

		It("marks itself degraded but keeps answering the control socket when the web port is already taken", func() {
			daemon, _ := lifecycleNewDaemon()
			daemon.config.WebAddr = lifecycleOccupyPort()
			running := lifecycleStart(daemon)

			Expect(lifecycleStatus(daemon)).To(HavePrefix("camera=offline "))

			Eventually(func() []string {
				return daemon.snapshot().DegradedReasons
			}, lifecycleTimeout).Should(ConsistOf(string(degradedWebServer)))

			Expect(lifecycleStop(running)).NotTo(HaveOccurred())
		})
	})

	Context("when it receives SIGHUP", func() {
		It("writes its state file and keeps running", func() {
			child := lifecycleSpawn()

			Expect(child.config.StateFile()).NotTo(BeAnExistingFile())

			child.signal(syscall.SIGHUP)

			Eventually(child.config.StateFile, lifecycleTimeout).Should(BeAnExistingFile())
			Expect(lifecycleStatusAt(child.config.SocketPath())).To(HavePrefix("camera=offline "))

			child.signal(syscall.SIGTERM)
			lifecycleExpectCleanExit(child)
		})
	})

	Context("when it receives SIGTERM", func() {
		It("exits with code 0 and has taken its control socket and its web port down", func() {
			webAddr := lifecycleFreeAddr()
			child := lifecycleSpawn(lifecycleDaemonWebEnv + "=" + webAddr)
			lifecycleExpectWeb(webAddr, "/api/status")

			child.signal(syscall.SIGTERM)

			lifecycleExpectCleanExit(child)
			Expect(child.config.SocketPath()).NotTo(BeAnExistingFile())
		})

		It("writes its state file and exits with code 0", func() {
			child := lifecycleSpawn()

			Expect(child.config.StateFile()).NotTo(BeAnExistingFile())

			child.signal(syscall.SIGTERM)

			lifecycleExpectCleanExit(child)
			Expect(child.config.StateFile()).To(BeAnExistingFile())
		})

		It("still exits with code 0 when the signal arrives twice", func() {
			// The daemon child keeps catching SIGTERM after Run returned, so the
			// repeated signal is judged by what it does to the daemon alone.
			child := lifecycleSpawn(lifecycleDaemonSinkEnv + "=1")

			child.signal(syscall.SIGTERM)
			child.signal(syscall.SIGTERM)

			lifecycleExpectCleanExit(child)
		})

		It("releases its accept loop and its control socket when it returns", func() {
			acceptLoops := lifecycleAcceptLoops()

			daemon, _ := lifecycleNewDaemon()
			running := lifecycleStart(daemon)
			Expect(lifecycleStatus(daemon)).To(HavePrefix("camera=offline "))

			Expect(lifecycleStop(running)).NotTo(HaveOccurred())

			Eventually(lifecycleAcceptLoops, lifecycleTimeout).Should(
				BeNumerically("<=", acceptLoops),
				"an accept loop goroutine outlived the daemon",
			)
			Expect(lifecycleDial(daemon.config.SocketPath())).To(HaveOccurred())
		})
	})

	Context("when the command line client reports a command result", func() {
		It("does not exit when the command succeeded", func() {
			returned := false

			func() {
				exitWithDaemonError(nil)

				returned = true
			}()

			Expect(returned).To(BeTrue())
		})

		DescribeTable(
			"prints the error with the is-it-running hint to stderr and exits with the error family's exit code",
			func(family errorfamily.Family) {
				want := lifecycleExitError(family)

				exitCode, stderr := lifecycleExitHelper(family)

				Expect(errorfamily.ExitCode(want)).NotTo(BeZero())
				Expect(exitCode).To(Equal(errorfamily.ExitCode(want)))
				Expect(stderr).To(ContainSubstring("Error: " + want.Error()))
				Expect(stderr).To(ContainSubstring("Is emeet-pixyd running?"))
			},
			Entry("for a rejection", errorfamily.Rejection),
			Entry("for a transient error", errorfamily.Transient),
		)
	})
})
