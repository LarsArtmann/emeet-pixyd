//go:build linux

package main

import (
	"context"
	"log/slog"
	"sync"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/prometheus"
	"go.opentelemetry.io/otel/metric"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
)

type daemonMetrics struct {
	inCall                metric.Float64Gauge
	autoMode              metric.Float64Gauge
	cameraState           metric.Float64Gauge
	online                metric.Float64Gauge
	breakerState          metric.Float64Gauge
	cameraReassertPending metric.Float64Gauge
	updateAvailable       metric.Float64Gauge
	updateLastCheck       metric.Float64Gauge
	firmwareAvailable     metric.Float64Gauge
	firmwareLastCheck     metric.Float64Gauge
	commands              metric.Int64Counter
	uevents               metric.Int64Counter
	probes                metric.Int64Counter
	hidFailures           metric.Int64Counter
	autoErrors            metric.Int64Counter
	acceptFailures        metric.Int64Counter
	streamDuration        metric.Float64Histogram
	framesTotal           metric.Int64Counter

	updateMu               sync.Mutex
	lastUpdateAvailable    float64
	lastUpdateCheckSeconds float64

	firmwareMu               sync.Mutex
	lastFirmwareAvailable    float64
	lastFirmwareCheckSeconds float64
}

var (
	metricsInstance   *daemonMetrics //nolint:gochecknoglobals // lazy init via sync.Once
	metricsRegistered sync.Once      //nolint:gochecknoglobals // lazy init, runs once per process
	// testPromExporter is set during registerMetrics() so tests can collect
	// metric snapshots without adding production-only state to daemonMetrics.
	testPromExporter *prometheus.Exporter //nolint:gochecknoglobals // test-only
)

func registerMetrics() {
	metricsRegistered.Do(func() {
		provider, err := prometheus.New(
			prometheus.WithoutScopeInfo(),
			prometheus.WithoutTargetInfo(),
		)
		if err != nil {
			slog.Error("failed to create OTel Prometheus exporter", "error", err)

			return
		}

		mp := sdkmetric.NewMeterProvider(sdkmetric.WithReader(provider))
		meter := mp.Meter("emeet-pixyd")
		testPromExporter = provider

		metricsInstance = &daemonMetrics{
			inCall: mustFloat64Gauge(
				meter,
				"emeet_pixyd_in_call",
				"Whether the camera is currently in a call (1=yes, 0=no)",
			),
			autoMode: mustFloat64Gauge(
				meter,
				"emeet_pixyd_auto_mode",
				"Whether auto-management mode is enabled (1=yes, 0=no)",
			),
			cameraState: mustFloat64Gauge(
				meter,
				"emeet_pixyd_camera_state",
				"Desired camera state as a gauge per state label (1=active)",
			),
			online: mustFloat64Gauge(
				meter,
				"emeet_pixyd_online",
				"Whether a video device is currently present (1=online, 0=offline)",
			),
			breakerState: mustFloat64Gauge(
				meter,
				"emeet_pixyd_breaker_state",
				"HID circuit breaker state (1=tripped, 0=closed)",
			),
			cameraReassertPending: mustFloat64Gauge(
				meter,
				"emeet_pixyd_camera_reassert_pending",
				"Whether a device-appear camera write is still being retried (1=pending, 0=none)",
			),
			updateAvailable: mustFloat64Gauge(
				meter,
				"emeet_pixyd_update_available",
				"Whether a newer upstream release is known (1=available, 0=none)",
			),
			updateLastCheck: mustFloat64Gauge(
				meter,
				"emeet_pixyd_update_last_check_timestamp_seconds",
				"Unix seconds of the last completed update check (0=never checked)",
			),
			commands: mustInt64Counter(meter, "emeet_pixyd_commands_total", "Total number of commands processed"),
			uevents: mustInt64Counter(
				meter,
				"emeet_pixyd_uevents_total",
				"Total number of relevant uevents received",
			),
			probes: mustInt64Counter(meter, "emeet_pixyd_probes_total", "Total number of device probes"),
			hidFailures: mustInt64Counter(
				meter,
				"emeet_pixyd_hid_failures_total",
				"Total number of HID send failures",
			),
			autoErrors: mustInt64Counter(
				meter,
				"emeet_pixyd_auto_errors_total",
				"Total number of failed auto-manage operations (track, audio, source, privacy)",
			),
			acceptFailures: mustInt64Counter(
				meter,
				"emeet_pixyd_socket_accept_failures_total",
				"Total number of CLI socket accept failures (10 consecutive mark the daemon degraded)",
			),
			streamDuration: mustFloat64Histogram(
				meter,
				"emeet_pixyd_stream_duration_seconds",
				"Duration of MJPEG stream sessions in seconds",
				"s",
			),
			framesTotal: mustInt64Counter(
				meter,
				"emeet_pixyd_frames_total",
				"Total number of JPEG frames served via MJPEG stream",
			),

			updateMu:               sync.Mutex{},
			lastUpdateAvailable:    0,
			lastUpdateCheckSeconds: 0,
		}
		registerFirmwareGauges(meter, metricsInstance)
	})
}

// registerFirmwareGauges registers the firmware checker's gauge pair and
// zeroes its tick cache, split out of registerMetrics to keep that function
// under the length gate. Mirrors the update gauge pair.
func registerFirmwareGauges(meter metric.Meter, into *daemonMetrics) {
	into.firmwareAvailable = mustFloat64Gauge(
		meter,
		"emeet_pixyd_firmware_available",
		"Whether a newer camera firmware is known (1=available, 0=none)",
	)
	into.firmwareLastCheck = mustFloat64Gauge(
		meter,
		"emeet_pixyd_firmware_last_check_timestamp_seconds",
		"Unix seconds of the last completed firmware check (0=never checked)",
	)

	into.firmwareMu = sync.Mutex{}
	into.lastFirmwareAvailable = 0
	into.lastFirmwareCheckSeconds = 0
}

//nolint:ireturn
func mustFloat64Gauge(meter metric.Meter, name, desc string) metric.Float64Gauge {
	g, err := meter.Float64Gauge(name, metric.WithDescription(desc))
	if err != nil {
		slog.Error("failed to create gauge", "name", name, "error", err)
	}

	return g
}

//nolint:ireturn
func mustInt64Counter(meter metric.Meter, name, desc string) metric.Int64Counter {
	c, err := meter.Int64Counter(name, metric.WithDescription(desc))
	if err != nil {
		slog.Error("failed to create counter", "name", name, "error", err)
	}

	return c
}

//nolint:ireturn
func mustFloat64Histogram(meter metric.Meter, name, desc, unit string) metric.Float64Histogram {
	h, err := meter.Float64Histogram(name, metric.WithDescription(desc), metric.WithUnit(unit))
	if err != nil {
		slog.Error("failed to create histogram", "name", name, "error", err)
	}

	return h
}

func recordHIDFailure(ctx context.Context) {
	if metricsInstance == nil {
		return
	}

	metricsInstance.hidFailures.Add(ctx, 1)
}

// recordBreakerState mirrors the HID circuit breaker onto its gauge so the
// tripped/closed state is scrapeable without inferring from failure counts.
func recordBreakerState(tripped bool) {
	if metricsInstance == nil {
		return
	}

	value := 0.0
	if tripped {
		value = 1
	}

	metricsInstance.breakerState.Record(context.Background(), value)
}

// recordCameraReassertPending mirrors the device-appear camera re-assert
// retry flag onto its gauge so a stuck retry window is scrapeable instead of
// only visible in status and the journal. Recorded both when the flag is set
// (reconcileOnDeviceAppear) and when a successful writeTracking clears it, so
// the gauge cannot stick at 1 after the retry succeeds.
func recordCameraReassertPending(pending bool) {
	if metricsInstance == nil {
		return
	}

	value := 0.0
	if pending {
		value = 1
	}

	metricsInstance.cameraReassertPending.Record(context.Background(), value)
}

func recordUpdateMetrics(ctx context.Context, available bool, lastCheckSeconds float64) {
	if metricsInstance == nil {
		return
	}

	value := 0.0
	if available {
		value = 1
	}

	metricsInstance.updateMu.Lock()
	metricsInstance.lastUpdateAvailable = value
	metricsInstance.lastUpdateCheckSeconds = lastCheckSeconds
	metricsInstance.updateMu.Unlock()

	metricsInstance.updateAvailable.Record(ctx, value)
	metricsInstance.updateLastCheck.Record(ctx, lastCheckSeconds)
}

// recordFirmwareMetrics mirrors the firmware checker's verdict onto its
// gauges (same contract as recordUpdateMetrics: recorded at every completed
// check, re-recorded per metrics tick).
func recordFirmwareMetrics(ctx context.Context, available bool, lastCheckSeconds float64) {
	if metricsInstance == nil {
		return
	}

	value := 0.0
	if available {
		value = 1
	}

	metricsInstance.firmwareMu.Lock()
	metricsInstance.lastFirmwareAvailable = value
	metricsInstance.lastFirmwareCheckSeconds = lastCheckSeconds
	metricsInstance.firmwareMu.Unlock()

	metricsInstance.firmwareAvailable.Record(ctx, value)
	metricsInstance.firmwareLastCheck.Record(ctx, lastCheckSeconds)
}

func tickFirmwareMetrics() {
	if metricsInstance == nil {
		return
	}

	metricsInstance.firmwareMu.Lock()
	available := metricsInstance.lastFirmwareAvailable != 0
	lastCheck := metricsInstance.lastFirmwareCheckSeconds
	metricsInstance.firmwareMu.Unlock()

	recordFirmwareMetrics(context.Background(), available, lastCheck)
}

func tickUpdateMetrics() {
	if metricsInstance == nil {
		return
	}

	metricsInstance.updateMu.Lock()
	available := metricsInstance.lastUpdateAvailable != 0
	lastCheck := metricsInstance.lastUpdateCheckSeconds
	metricsInstance.updateMu.Unlock()

	recordUpdateMetrics(context.Background(), available, lastCheck)
}

// recordAutoError counts one failed auto-manage operation by its op label.
func recordAutoError(ctx context.Context, operation string) {
	if metricsInstance == nil {
		return
	}

	metricsInstance.autoErrors.Add(
		ctx, 1,
		metric.WithAttributes(attribute.String("op", operation)),
	)
}

func recordSocketAcceptFailure(ctx context.Context) {
	if metricsInstance == nil {
		return
	}

	metricsInstance.acceptFailures.Add(ctx, 1)
}

func recordProbe() {
	if metricsInstance == nil {
		return
	}

	metricsInstance.probes.Add(context.Background(), 1)
}

func recordStreamDuration(ctx context.Context, seconds float64) {
	if metricsInstance == nil {
		return
	}

	metricsInstance.streamDuration.Record(ctx, seconds, metric.WithAttributes(attribute.String("source", "mjpeg")))
}

func recordFrame(ctx context.Context) {
	if metricsInstance == nil {
		return
	}

	metricsInstance.framesTotal.Add(ctx, 1)
}

func recordUevent(action, subsystem string) {
	if metricsInstance == nil {
		return
	}

	metricsInstance.uevents.Add(
		context.Background(), 1,
		metric.WithAttributes(
			attribute.String("action", action),
			attribute.String("subsystem", subsystem),
		),
	)
}

// updateMetrics records the current state gauges. online is the runtime
// connectivity snapshot: it feeds the dedicated online gauge, while
// camera_state reports the persisted desired mode (which is never offline).
// breakerTripped derives the breaker gauge from the authoritative strike
// count (hidFailCount >= threshold); the trip path also records immediately
// so a scrape right after the third failure never sees the closed state.
func updateMetrics(state pixy.State, online bool, breakerTripped bool) {
	if metricsInstance == nil {
		return
	}

	ctx := context.Background()
	if state.InCall {
		metricsInstance.inCall.Record(ctx, 1)
	} else {
		metricsInstance.inCall.Record(ctx, 0)
	}

	if state.AutoMode.IsOff() {
		metricsInstance.autoMode.Record(ctx, 0)
	} else {
		metricsInstance.autoMode.Record(ctx, 1)
	}

	if online {
		metricsInstance.online.Record(ctx, 1)
	} else {
		metricsInstance.online.Record(ctx, 0)
	}

	if breakerTripped {
		metricsInstance.breakerState.Record(ctx, 1)
	} else {
		metricsInstance.breakerState.Record(ctx, 0)
	}

	for _, s := range []pixy.CameraState{pixy.StatePrivacy, pixy.StateTracking, pixy.StateIdle} {
		stateAttr := metric.WithAttributes(attribute.String("state", string(s)))
		if state.Camera.CameraState() == s {
			metricsInstance.cameraState.Record(ctx, 1, stateAttr)
		} else {
			metricsInstance.cameraState.Record(ctx, 0, stateAttr)
		}
	}

	tickUpdateMetrics()
	tickFirmwareMetrics()
}

func recordCommandMetric(ctx context.Context, cmd string, result CommandResult) {
	if metricsInstance == nil {
		return
	}

	resultStr := "success"
	if result.IsError() {
		resultStr = "error"
	}

	metricsInstance.commands.Add(
		ctx, 1,
		metric.WithAttributes(
			attribute.String("command", cmd),
			attribute.String("result", resultStr),
		),
	)
}
