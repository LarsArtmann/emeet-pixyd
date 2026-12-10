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
)

// lifecycleRunning is a daemon whose real Run method executes in a goroutine.
type lifecycleRunning struct {
	daemon *Daemon
	// done receives Run's result exactly once.
	done chan error
	// returned is set the moment Run came back, before its result is sent.
	returned atomic.Bool
	// stopped is closed once Run's result was collected into runErr.
	stopped chan struct{}
	runErr  error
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

// lifecycleNewDaemon builds a camera-less daemon for the real Run method with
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

// lifecycleLaunch starts the daemon's real Run method in a goroutine and
// registers the cleanup that stops the daemon should the spec end early.
//
// Safety rule: Ginkgo registers its own SIGTERM handler and aborts the whole
// suite on the first one, so a SIGTERM for the daemon would never be seen by
// the daemon alone. Unhooking SIGTERM here leaves Run as the only receiver
// once it registers its handlers (SIGINT stays with Ginkgo, Ginkgo's SIGTERM
// handling is not restored); no signal may be sent before the control socket
// is bound.
func lifecycleLaunch(daemon *Daemon) *lifecycleRunning {
	GinkgoHelper()

	running := &lifecycleRunning{
		daemon:  daemon,
		done:    make(chan error, lifecycleDoneBuffer),
		stopped: make(chan struct{}),
	}

	DeferCleanup(func() { _ = lifecycleStop(running) })

	signal.Reset(syscall.SIGTERM)

	go func() {
		runErr := daemon.Run()

		running.returned.Store(true)

		running.done <- runErr
	}()

	return running
}

// lifecycleStart launches the daemon and waits until its control socket is
// bound. The socket is bound strictly after signal.Notify registered the
// handlers, so once the socket file exists every signal sent to the test
// process is caught and can never kill the test binary.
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

// lifecycleSignal sends a signal to the test process for the running daemon's
// event loop. It requires the control socket to be bound: signal.Notify
// registered the handlers strictly before the socket was bound, which is what
// guarantees the signal is caught instead of killing the test binary.
func lifecycleSignal(running *lifecycleRunning, sig syscall.Signal) {
	GinkgoHelper()

	Expect(running.daemon.config.SocketPath()).To(
		BeAnExistingFile(),
		"a signal may only be sent once the control socket is bound",
	)

	killErr := syscall.Kill(syscall.Getpid(), sig)
	Expect(killErr).NotTo(HaveOccurred())
}

// lifecycleAwait waits until Run has returned and reports its result. Calling
// it again afterwards replays the collected result.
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

	// Run never unregisters its handlers, so the defunct channel is unhooked
	// again: otherwise it would keep swallowing every later SIGTERM silently.
	signal.Reset(syscall.SIGTERM)

	return runErr
}

// lifecycleStop asks the daemon to shut down the way systemd does, with
// SIGTERM, and reports Run's result. A daemon whose Run already returned is
// left alone, so the registered cleanup is harmless after a regular stop.
func lifecycleStop(running *lifecycleRunning) error {
	GinkgoHelper()

	select {
	case <-running.stopped:
		return running.runErr
	default:
	}

	// Safety rule: a signal is only sent while the control socket exists. The
	// socket is bound strictly after signal.Notify registered the handlers, so
	// the signal reaches the daemon instead of killing the test binary.
	if lifecycleSocketBound(running.daemon) {
		lifecycleSignal(running, syscall.SIGTERM)
	}

	return lifecycleAwait(running)
}

// lifecycleExpectRunning asserts that the daemon's Run has not returned yet.
func lifecycleExpectRunning(running *lifecycleRunning) {
	GinkgoHelper()

	Expect(running.returned.Load()).To(
		BeFalse(),
		"Run returned while the daemon was expected to keep running",
	)
}

// lifecycleStatus polls the control socket until the daemon answers the status
// command, the way the CLI does, and returns the reply.
func lifecycleStatus(daemon *Daemon) string {
	GinkgoHelper()

	ctx := GinkgoT().Context()

	var reply string

	Eventually(func() error {
		answer, sendErr := pixy.SendCommand(ctx, daemon.config.SocketPath(), cmdStatus)
		reply = answer

		return sendErr
	}, lifecycleTimeout).Should(Succeed())

	return reply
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

	var exitErr *exec.ExitError

	Expect(errors.As(runErr, &exitErr)).To(BeTrue(), "the exit helper must exit by itself, got: %v", runErr)

	return exitErr.ExitCode(), stderr.String()
}

// TestExitHelper is the child-process body of the exit-code specs: when the
// environment variable names an error family it exits through
// exitWithDaemonError and never returns; without the variable it returns at
// once, so the regular suite run never notices it.
//
//nolint:paralleltest,unparam // child-process helper for the exit-code spec, it must not run in parallel
func TestExitHelper(t *testing.T) {
	family := os.Getenv(lifecycleExitHelperEnv)
	if family == "" {
		return
	}

	exitWithDaemonError(lifecycleExitError(errorfamily.ParseFamily(family)))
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
			daemon, _ := lifecycleNewDaemon()
			running := lifecycleStart(daemon)

			Expect(daemon.config.StateFile()).NotTo(BeAnExistingFile())

			lifecycleSignal(running, syscall.SIGHUP)

			Eventually(daemon.config.StateFile, lifecycleTimeout).Should(BeAnExistingFile())
			Expect(lifecycleStatus(daemon)).To(HavePrefix("camera=offline "))
			lifecycleExpectRunning(running)

			Expect(lifecycleStop(running)).NotTo(HaveOccurred())
		})
	})

	Context("when it receives SIGTERM", func() {
		It("returns nil and takes the control socket and the web port down", func() {
			daemon, _ := lifecycleNewDaemon()
			daemon.config.WebAddr = lifecycleFreeAddr()
			running := lifecycleStart(daemon)
			lifecycleExpectWeb(daemon.config.WebAddr, "/api/status")

			Expect(lifecycleStop(running)).NotTo(HaveOccurred())

			Expect(daemon.config.SocketPath()).NotTo(BeAnExistingFile())
			Expect(lifecycleWebRefuses(daemon.config.WebAddr)).To(BeTrue())
		})

		It("writes its state file", func() {
			daemon, _ := lifecycleNewDaemon()
			running := lifecycleStart(daemon)

			Expect(daemon.config.StateFile()).NotTo(BeAnExistingFile())

			Expect(lifecycleStop(running)).NotTo(HaveOccurred())

			Expect(daemon.config.StateFile()).To(BeAnExistingFile())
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
