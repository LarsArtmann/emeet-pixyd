//go:build linux

// Package main implements the emeet-pixyd daemon for the EMEET PIXY webcam.
package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	"github.com/coreos/go-systemd/v22/daemon"
	errorfamily "github.com/larsartmann/go-error-family"
	"github.com/larsartmann/httputil"
)

// Build info, overridden via -ldflags.
//
//nolint:gochecknoglobals
var buildVersion = "dev"

type Daemon struct {
	mu        sync.RWMutex
	hidMu     sync.Mutex
	v4l2Mu    sync.Mutex
	state     pixy.State
	config    pixy.Config
	videoDev  string
	hidrawDev string
	model     pixy.Model
	// unsupportedHint explains an EMEET device the probe recognized but
	// cannot control (e.g. a fixed C960); empty when a PIXY-family device
	// was found. Set only under d.mu via applyProbeResultLocked.
	unsupportedHint string

	// firmwareWord is the found device's USB bcdDevice, the 16-bit
	// main-firmware version word (0 = unknown; see probe.go readBCDDevice
	// and pixy.FirmwareWordToVersion). Guarded by d.mu like the other
	// presence fields; an observed hardware fact — never persisted as
	// intent, never written to the camera.
	firmwareWord uint16

	// degradedReasons tracks daemon-level degradations (dead web listener,
	// accept-loop failure ceiling) surfaced by /api/health, /api/status and
	// the web panel. Guarded by d.mu; initialized lazily by markDegraded.
	degradedReasons map[DegradedReason]struct{}

	hidDev HIDDevice

	// hidrawOpenFn opens hidraw nodes for this daemon's HID transport.
	// Per-daemon since the old package-level `var hidrawOpen` seam was
	// written by parallel specs while production code read it (the
	// 2026-12-28 CI data race); tests inject fakes via withHIDRawOpener.
	hidrawOpenFn hidrawOpenFunc

	// buildVersion is this daemon's build identity, copied from the
	// ldflags-target package var at construction. Per-daemon since tests
	// wrote the var while parallel daemons and goroutines read it.
	buildVersion string

	// updateHTTPClient and firmwareHTTPClient are the daemon's own feed
	// clients: the former package-level clients were swapped by tests while
	// parallel checkers read them.
	updateHTTPClient *http.Client

	firmwareHTTPClient *http.Client

	// trapReassertDelay is how long after a camera write the privacy-trap
	// re-assert fires (default defaultTrapReassertDelay); the former
	// package-level var was written by parallel tests.
	trapReassertDelay time.Duration

	// ueventWarnLimiter rate-limits the v4l2 uevent-read warning; each
	// daemon owns its limiter (the former package var was swapped by a test).
	ueventWarnLimiter *warnLimiter

	// Debounce counters: number of consecutive polls observing a stable
	// in-use or idle state. Both clamp to config.DebounceCount so the
	// >= check below is the trigger boundary, not unbounded growth.
	debounceInUse int
	debounceIdle  int
	hidFailCount  int
	autoError     error
	lastSyncedAt  time.Time

	// trapArmedUntil timestamps the firmware privacy-trap race window after
	// a tilt arrival in the bottom zone (see privacy_trap.go). Guarded by
	// d.mu.
	trapArmedUntil time.Time

	// cameraReassertPending is true when a camera-mode write (device appear,
	// video stream, call start) failed and must be retried by autoManage. Guarded by d.mu; cleared by
	// a successful camera write (writeTracking).
	cameraReassertPending bool

	// trapReasserts tracks in-flight privacy-trap re-assert goroutines so
	// shutdown (and tests) can wait for their HID writes to finish.
	trapReasserts sync.WaitGroup

	// streamReasserts tracks in-flight camera-mode writes made because a
	// video stream went live (stream_mode.go, NNTin/emeet-pixyd#12), so shutdown and
	// tests can wait for their HID writes to finish.
	streamReasserts sync.WaitGroup

	// persistedIntent is true once the daemon has established authoritative
	// state on disk — either a valid file was loaded at startup or state was
	// saved during this session. It distinguishes "the user has expressed
	// intent" (persisted camera mode wins over hardware on device re-appear)
	// from "fresh install" (hardware is the source of truth). Deriving it
	// from any successful save (not a one-shot startup snapshot) is what
	// keeps a mid-session choice from being forgotten on the next replug.
	persistedIntent atomic.Bool

	lastFrame lastFrameCache

	ptzCache ptzCache

	// ptzMoveGen numbers the position commands (axis moves, center, preset
	// recall). A scheduled readback carries the number of the move it
	// belongs to and is dropped once a newer move superseded it, so a slow
	// reading can never overwrite the position of a later command.
	ptzMoveGen atomic.Uint64

	// updates holds the update checker's observation (a newer upstream
	// release or none), guarded by its own lock — see update.go.
	updates updateState

	// firmwares holds the firmware checker's last observation (the fetched
	// vendor manifest or none), guarded by its own leaf lock — see
	// firmware.go. Opt-in via EMEET_PIXYD_FIRMWARE_CHECK; the daemon never
	// flashes firmware.
	firmwares firmwareState

	// powerCache holds the last battery/charge reading (TODO #139) with a
	// TTL, so status/waybar surfaces cost at most one HID query per window.
	powerCache powerCache

	// hub is the shared MJPEG capture behind /api/stream and the snapshot
	// cache: one ffmpeg for every viewer (framehub.go). It is built on first
	// use, so daemons constructed directly in tests get one too.
	hub     *frameHub
	hubOnce sync.Once

	// broadcaster distributes state-change events to all connected SSE
	// clients via a thread-safe fan-out hub.
	broadcaster *Broadcaster

	deps Dependencies

	// mwStack is the validated HTTP middleware stack built once in NewDaemon
	// and applied to the web mux in newHTTPServer. It stays nil for daemons
	// constructed directly (tests); httpMiddlewareStack builds one lazily
	// then, where a validation failure is a programming error (the stack's
	// inputs are the fixed securityHeadersConfig), so it panics instead of
	// discarding the error.
	mwStack *httputil.MiddlewareStack
}

const hidCircuitBreakerThreshold = 3

const (
	httpReadHeaderTimeout = 5 * time.Second
	httpReadTimeout       = 10 * time.Second
	// httpWriteTimeoutDisabled keeps http.Server.WriteTimeout at 0: the SSE and
	// MJPEG handlers hold a response open indefinitely, so a global write
	// deadline would cut every stream. Slow-client protection is the reverse
	// proxy's job (the daemon binds loopback only).
	httpWriteTimeoutDisabled time.Duration = 0
	httpIdleTimeout                        = 60 * time.Second
	httpMaxHeaderBytes                     = 1 << 20
	ueventChBufSize                        = 8
	shutdownTimeout                        = 5 * time.Second
)

func NewDaemon(cfg pixy.Config) (*Daemon, error) {
	err := cfg.Validate()
	if err != nil {
		return nil, errorfamily.Wrap(
			err,
			errorfamily.Classify(err),
			"daemon.validate_config",
			"validate config",
		)
	}

	d := &Daemon{
		config:             cfg,
		state:              pixy.DefaultState(),
		hidrawOpenFn:       os.OpenFile,
		buildVersion:       buildVersion,
		updateHTTPClient:   newUpdateHTTPClient(),
		firmwareHTTPClient: newFirmwareHTTPClient(),
		trapReassertDelay:  defaultTrapReassertDelay,
		ueventWarnLimiter:  newWarnLimiter(ueventWarnInterval),
		broadcaster:        NewBroadcaster(),
	}
	d.deps = Dependencies{
		commander:      realCommandRunner{},
		ueventListener: netlinkUeventListener{},
		probeDevices: func(extras []pixy.USBProductID) probeResult {
			return probeDevices(extras, d.ueventWarnLimiter)
		},
		isCameraInUse: isCameraInUse,
		findSource:    d.findPixySource,
		setSource:     d.setDefaultSource,
		notify:        d.notifyCmd,
		latestRelease: func(ctx context.Context) (githubRelease, error) {
			return fetchLatestReleaseFeed(ctx, d.updateHTTPClient)
		},
		compareRelease: func(ctx context.Context, tag, sha string) (githubCompare, error) {
			return fetchReleaseCompare(ctx, d.updateHTTPClient, tag, sha)
		},
		firmwareManifest: func(ctx context.Context, model pixy.Model) (pixy.FirmwareManifest, error) {
			return fetchLatestFirmwareManifest(ctx, d.firmwareHTTPClient, model)
		},
	}
	d.deps.setTracking = d.setTracking
	d.deps.setAudio = d.setAudio
	d.deps.setGesture = d.setGesture
	d.deps.centerCamera = d.centerCamera
	d.deps.v4l2Set = d.v4l2Set
	d.deps.parsePTZ = d.parsePTZValues
	d.deps.openStream = startFFmpegStreamSource
	d.deps.streamLive = d.reassertCameraModeForStream

	// Build the HTTP middleware stack at construction: a broken chain is a
	// programming error, so it must fail startup via this error path, before
	// any listener binds and before READY=1, not at first request.
	stack, stackErr := newHTTPMiddlewareStack(slog.Default())
	if stackErr != nil {
		return nil, errorfamily.Wrap(
			stackErr,
			errorfamily.Classify(stackErr),
			"daemon.middleware_stack",
			"build middleware stack",
		)
	}

	d.mwStack = stack

	// Persisted state wins on subsequent restarts; env-configured defaults apply
	// only on first run (no valid state file present). This way EMEET_PIXYD_AUTO
	// and EMEET_PIXYD_DEFAULT_AUDIO seed initial state, then the daemon takes over.
	d.persistedIntent.Store(d.loadState())

	if !d.persistedIntent.Load() {
		d.state.AutoMode = cfg.AutoMode
		d.state.Audio = cfg.DefaultAudio
	}

	// InCall is a runtime observation, not intent: a freshly started daemon
	// cannot be in a call before it begins watching /proc. Dropping any
	// persisted value prevents a stale "in call: yes" from surviving a
	// restart forever when auto-management is off (the monitor never runs).
	d.state.InCall = false

	registerMetrics()
	registerErrorFamilies()
	// NewDaemon runs before any goroutines exist, so we can call the
	// _Locked variant directly without taking d.mu.
	probe := d.deps.probeDevices(cfg.ExtraProductIDs)
	d.applyProbeResultLocked(probe)
	warnInaccessibleDevices(probe)
	d.checkExternalDeps()

	return d, nil
}

// checkExternalDeps verifies the optional helper binaries at startup and
// feeds every miss into the degraded set (#194): a missing binary disables a
// real capability (streaming, PTZ, source switching, notifications) and the
// health surface must say so — not just the startup log. The check runs once
// per process start; reasons clear only on restart with the binary present.
func (d *Daemon) checkExternalDeps() {
	for _, dep := range []struct {
		binary string
		impact string
	}{
		{ffmpegBin, "MJPEG streaming unavailable"},
		{v4l2ctl, "PTZ control unavailable"},
		{wpctl, "PipeWire source switching unavailable"},
		{notifySend, "desktop notifications unavailable"},
	} {
		_, err := d.deps.commander.LookPath(dep.binary)
		if err != nil {
			d.markDegraded(ExternalDepReason(dep.binary))
			slog.Warn("optional dependency not found", "binary", dep.binary, "impact", dep.impact)
		}
	}
}

func sdNotify(state string) {
	sent, err := daemon.SdNotify(false, state)
	if err != nil {
		slog.Warn("sd_notify failed", "error", err)
	} else if !sent {
		slog.Debug("sd_notify not sent (no NOTIFY_SOCKET)")
	}
}

// httpMiddlewareStack returns the daemon's validated middleware stack,
// building one lazily for daemons constructed outside NewDaemon (tests).
// newHTTPMiddlewareStack already validates, and the stack's inputs (the fixed
// securityHeadersConfig) are compile-time constants, so a build error here is
// a programming error that cannot be returned: it panics, never discarded.
func (d *Daemon) httpMiddlewareStack() *httputil.MiddlewareStack {
	if d.mwStack != nil {
		return d.mwStack
	}

	stack, err := newHTTPMiddlewareStack(slog.Default())
	if err != nil {
		panic(err) //nolint:erraudit // deliberate, see doc comment: a programming error, cannot be returned
	}

	return stack
}

func (d *Daemon) newHTTPServer() *http.Server {
	webSrv := &webServer{daemon: d}
	mux := newWebMux(webSrv)

	return &http.Server{
		Addr:              d.config.WebAddr,
		Handler:           d.httpMiddlewareStack().Build(mux),
		ReadHeaderTimeout: httpReadHeaderTimeout,
		ReadTimeout:       httpReadTimeout,
		WriteTimeout:      httpWriteTimeoutDisabled,
		IdleTimeout:       httpIdleTimeout,
		MaxHeaderBytes:    httpMaxHeaderBytes,
	}
}

// Run starts the daemon and blocks until SIGINT or SIGTERM arrives, then returns
// nil. A control socket that cannot be bound fails startup with its error.
// Run only wires the process signals; run holds the daemon itself and is what
// tests drive with a signal channel of their own.
func (d *Daemon) Run() error {
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	// Every return path releases the forwarding, the bind failure in run included.
	defer signal.Stop(sigs)

	return d.run(sigs)
}

// run serves until the event loop returns and releases everything it acquired
// on the way out.
func (d *Daemon) run(sigs <-chan os.Signal) error {
	createErr := os.MkdirAll(d.config.StateDir, pixy.PermissionStateDir)
	if createErr != nil {
		slog.Error("failed to create state dir", "error", createErr)
	}

	// Bind the CLI socket synchronously: a startup bind failure is fatal
	// (#191a) — READY=1 with a dead command surface hides the failure from
	// every health layer. systemd Restart=on-failure picks the daemon back up.
	listener, listenErr := d.newUnixListener()
	if listenErr != nil {
		slog.Error("unix socket listen failed; refusing to run degraded", "error", listenErr)
		sdNotify("STOPPING=1")

		return listenErr
	}

	// Closing the listener fails the Accept acceptUnixLoop is blocked in, so the
	// loop returns instead of leaking its goroutine and file descriptor. The
	// loop's own deferred Close then hits a closed listener and stays quiet.
	// This defer is registered before the cancel one on purpose: defers run in
	// reverse, so the context is already done when Accept fails and the loop
	// leaves through its context check without logging an accept error.
	defer func() {
		closeErr := listener.Close()
		if closeErr != nil && !errors.Is(closeErr, net.ErrClosed) {
			slog.Warn("control socket listener close failed", "error", closeErr)
		}
	}()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go d.acceptUnixLoop(ctx, listener)

	httpSrv := d.startHTTPServer()

	slog.Info("EMEET PIXY daemon started")
	sdNotify("READY=1")
	d.mu.Lock()
	slog.Info(
		"initial state",
		"camera",
		d.state.Camera,
		"audio",
		d.state.Audio,
		"auto",
		d.state.AutoMode,
	)
	d.mu.Unlock()

	// The camera may have been power-cycled while the daemon was down (or
	// boots with the daemon): reconcile belief and hardware without blocking
	// startup. hidMu serializes this against commands and autoManage.
	if d.videoDevice() != "" {
		go func() {
			d.hidMu.Lock()
			defer d.hidMu.Unlock()

			slog.Info("device present at startup, reconciling state with hardware")
			d.reconcileOnDeviceAppear(ctx)
		}()
	}

	go d.runUpdateChecker(ctx)
	go d.runFirmwareChecker(ctx)

	d.eventLoop(ctx, cancel, sigs, httpSrv)

	return nil
}

// broadcastStateChanged notifies all active SSE clients that they should
// refresh the UI. Uses a thread-safe fan-out hub for race-safe, non-blocking
// fan-out — slow clients drop events without stalling the daemon.
func (d *Daemon) broadcastStateChanged() {
	d.broadcaster.Broadcast()
}

func (d *Daemon) startHTTPServer() *http.Server {
	if d.config.WebAddr == "" {
		return nil
	}

	httpSrv := d.newHTTPServer()

	go func() {
		slog.Info("web UI starting", "addr", d.config.WebAddr)

		listenErr := httpSrv.ListenAndServe()
		switch {
		case listenErr == nil, errors.Is(listenErr, http.ErrServerClosed):
		default:
			slog.Error("web server error", "error", listenErr)
			d.markDegraded(degradedWebServer)
		}
	}()

	return httpSrv
}

func (d *Daemon) handleShutdown(cancel context.CancelFunc, httpSrv *http.Server) {
	sdNotify("STOPPING=1")
	slog.Info("shutting down")

	// Drain in-flight privacy-trap re-asserts BEFORE the final state save
	// (#192): re-assert goroutines are deliberately context-uncancellable
	// (WithoutCancel) so a pending mode write always completes, and they
	// take d.mu briefly — waiting here (with no lock held) both prevents
	// exiting mid-HID-write and lets the save see a settled belief.
	d.trapReasserts.Wait()

	// End every MJPEG stream and reap the shared encoder, so the web server
	// shutdown below is not held open by long-lived viewers.
	d.frameHub().Close()

	// A capture that went live just before Close may have started a
	// camera-mode write; let it finish (bounded by
	// streamModeReassertTimeout) before the final save, then drain any
	// privacy-trap re-assert that write scheduled.
	d.streamReasserts.Wait()
	d.trapReasserts.Wait()

	d.mu.Lock()
	d.saveStateOrLog("failed to save state on shutdown")
	d.mu.Unlock()
	cancel()

	if removeErr := os.Remove(
		d.config.SocketPath(),
	); removeErr != nil &&
		!errors.Is(removeErr, fs.ErrNotExist) {
		slog.Debug("stale socket removal on shutdown failed", "err", removeErr)
	}

	if httpSrv != nil {
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), shutdownTimeout)
		if shutdownErr := httpSrv.Shutdown(shutdownCtx); shutdownErr != nil {
			slog.Warn("web server shutdown failed", "err", shutdownErr)
		}

		shutdownCancel()
	}
}

func (d *Daemon) eventLoop(
	ctx context.Context,
	cancel context.CancelFunc,
	sigs <-chan os.Signal,
	httpSrv *http.Server,
) {
	ticker := time.NewTicker(d.config.PollInterval)
	defer ticker.Stop()

	ueventCh := make(chan struct{}, ueventChBufSize)
	go d.deps.ueventListener.Listen(ctx, ueventCh)

	for {
		select {
		case sig := <-sigs:
			if sig == syscall.SIGHUP {
				slog.Info("received SIGHUP, saving state")
				d.mu.Lock()
				d.saveStateOrLog("failed to save state on SIGHUP")
				d.mu.Unlock()

				continue
			}

			d.handleShutdown(cancel, httpSrv) //nolint:contextcheck // shutdown cancels the parent context

			return
		case <-ueventCh:
			slog.Info("device event detected, re-probing")
			// Lock order is v4l2Mu -> hidMu everywhere the two nest: PTZ move
			// paths hold v4l2Mu and briefly take hidMu to re-assert configured
			// motor speeds before the move. Keep this the only nested site in
			// the same order to make a lock-order inversion impossible.
			d.v4l2Mu.Lock()
			d.hidMu.Lock()
			d.mu.Lock()
			oldVideo := d.videoDev
			oldHidraw := d.hidrawDev
			probe := d.deps.probeDevices(d.config.ExtraProductIDs)
			d.applyProbeResultLocked(probe)
			newVideo := d.videoDev
			newHidraw := d.hidrawDev
			d.mu.Unlock()
			d.broadcastStateChanged()

			if (oldVideo == "" || oldHidraw == "") && newVideo != "" && newHidraw != "" {
				slog.Info("device appeared, reconciling state")

				// The node may exist but be inaccessible (broken udev):
				// surface the fix hint when the device appears, not only at
				// daemon startup. Rate-limited against replug storms.
				warnInaccessibleDevicesLimited(probe, deviceAccessWarnLimiter)

				d.reconcileOnDeviceAppear(ctx)
			}
			d.hidMu.Unlock()
			d.v4l2Mu.Unlock()
		case <-ticker.C:
			d.autoManage(ctx)
			// The ONLY watchdog ping: systemd's WatchdogSec (30s in
			// modules/nixos.nix) must stay well above PollInterval
			// (default 2s) or the unit gets killed between pings — see
			// the lockstep comment on WatchdogSec there.
			sdNotify("WATCHDOG=1")
		}
	}
}

func exitWithDaemonError(err error) {
	if err != nil {
		_, dieErr := fmt.Fprintf(os.Stderr, "Error: %v\nIs emeet-pixyd running?\n", err)
		_ = dieErr

		os.Exit(errorfamily.ExitCode(err))
	}
}

// helpText is printed for --help. "preset" repeats as a command prefix.
//
//nolint:dupword // command help text naturally repeats the command prefix
const helpText = `Usage: emeet-pixyd [command]

Run without arguments to start the daemon.
Run with a command to send it to a running daemon via Unix socket.

Commands:
  status            Show current camera status
  waybar            Output waybar-compatible JSON
  version           Print version
  sync              Re-assert camera mode, sync audio/gesture from hardware
  probe             Re-probe for PIXY
  device            Show device paths
  track             Enable tracking mode
  idle              Set idle mode
  privacy           Enable privacy mode
  toggle-privacy    Toggle privacy on/off
  center            Center camera (pan/tilt/zoom reset)
  audio [mode]      Cycle or set audio mode (nc, live, org/original)
  gesture-on        Enable gesture control
  gesture-off       Disable gesture control
  toggle-gesture    Toggle gesture control
  auto              Show current auto mode
  auto-on           Enable auto mode (full)
  auto-off          Disable auto mode
  toggle-auto       Toggle auto mode
  pan <degrees>     Set pan position (absolute; rel+/- for relative)
  tilt <degrees>    Set tilt position (absolute; rel+/- for relative)
  zoom <value>      Set zoom level (absolute; rel+/- for relative)
  speed <axis> <v>  Set motor speed over HID (axis: pan, tilt, zoom)
  battery           Show battery/charge if the device supports it
  tracking <mode>   Set tracking variant (face, halfbody, fullbody)
  preset push <name>    Mirror a saved preset into a hardware motor slot
  preset pull           Sweep hardware slots into hw-N presets (--dry-run reports only)
  preset save <name>    Save current PTZ position as named preset
  preset load <name>    Recall a saved preset
  preset delete <name>  Delete a saved preset
  preset list           List all saved presets`

func handleFlag(version string) bool {
	if len(os.Args) < 2 {
		return false
	}

	switch os.Args[1] {
	case "--version", "-v":
		_, printErr := fmt.Fprintln(os.Stdout, "emeet-pixyd", version)
		if printErr != nil {
			slog.Debug("failed to print version", "error", printErr)
		}

		return true
	case "--help", "-h":
		if _, printErr := fmt.Fprintln(os.Stdout, helpText); printErr != nil {
			slog.Debug("help print failed", "err", printErr)
		}

		return true
	default:
		return false
	}
}

func main() {
	cfg := pixy.ConfigFromEnv()

	if cfg.Debug {
		slog.SetLogLoggerLevel(slog.LevelDebug)
	}

	if handleFlag(buildVersion) {
		return
	}

	if len(os.Args) > 1 {
		os.Exit(runClientCommand(cfg, os.Args[1:], os.Stdout))
	}

	d, err := NewDaemon(cfg)
	if err != nil {
		errorfamily.LogError(err, slog.Default())
		os.Exit(errorfamily.ExitCode(err))
	}

	if runErr := d.Run(); runErr != nil {
		errorfamily.LogError(runErr, slog.Default())
		os.Exit(errorfamily.ExitCode(runErr))
	}
}
