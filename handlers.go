//go:build linux

package main

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/pprof"
	"strconv"
	"time"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	"github.com/a-h/templ"
	"github.com/dustin/go-humanize"
	"github.com/larsartmann/go-datastar/static"
	errorfamily "github.com/larsartmann/go-error-family"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/starfederation/datastar-go/datastar"
)

const (
	maxStreamBufferSize = 10 * 1024 * 1024
	maxBodyBytes        = 1 << 10

	staticCacheMaxAge = 7 * 24 * time.Hour

	toastTrackingEnabled = "Tracking enabled"
	toastCameraIdle      = "Camera idle"
	toastPrivacyOn       = "Privacy mode on"
	toastCameraCentered  = "Camera centered"
	toastStateSynced     = "State synced"
	toastProbedDevices   = "Probed devices"
	toastAudioChanged    = "Audio mode changed"
	toastSpeedChanged    = "Motor speed updated"
	toastGestureToggled  = "Gesture toggled"
	toastAutoToggled     = "Auto mode toggled"
)

// toastType is the CSS class suffix for toast notifications.
type actionToastInfo struct {
	msg  string
	kind toastType
}

//nolint:gochecknoglobals
var actionToasts = map[string]actionToastInfo{
	cmdTrack:         {toastTrackingEnabled, toastTypeSuccess},
	cmdIdle:          {toastCameraIdle, toastTypeSuccess},
	cmdPrivacy:       {toastPrivacyOn, toastTypeSuccess},
	cmdCenter:        {toastCameraCentered, toastTypeSuccess},
	cmdSync:          {toastStateSynced, toastTypeSuccess},
	cmdProbe:         {toastProbedDevices, toastTypeSuccess},
	cmdToggleGesture: {toastGestureToggled, toastTypeInfo},
	cmdToggleAuto:    {toastAutoToggled, toastTypeInfo},
}

//go:embed static
var staticFS embed.FS

func formatLastSynced(t time.Time) string {
	if t.IsZero() {
		return ""
	}

	return humanize.Time(t)
}

type webServer struct {
	daemon *Daemon
}

// previewKey captures the device-stage fields the preview and online badge
// render from. SSE handlers patch the stage only when this key changes, so
// the MJPEG <img> is not morphed/reloaded on unrelated state updates.
type previewKey struct {
	online  bool
	device  string
	privacy bool
}

func previewKeyOfStatus(status webStatus) previewKey {
	return previewKey{
		online:  status.Online,
		device:  status.Device,
		privacy: status.Camera == pixy.StatePrivacy,
	}
}

func previewKeyOfSnapshot(snap statusSnapshot) previewKey {
	return previewKey{
		online:  snap.Online,
		device:  snap.Device,
		privacy: snap.Camera == pixy.DesiredPrivacy,
	}
}

func (s *webServer) previewKey() previewKey {
	return previewKeyOfSnapshot(s.daemon.snapshot())
}

// patchDeviceStage morphs the header badge and preview stage by element ID.
// Used when online/device/privacy changed, so the live view disappears the
// moment privacy activates instead of waiting for a page reload. It reports
// false when the SSE write failed so the caller can end the stream.
func patchDeviceStage(sse *datastar.ServerSentEventGenerator, status webStatus) bool {
	if err := sse.PatchElementTempl(deviceBadge(status)); err != nil {
		slog.Debug("device badge patch failed", "err", err)

		return false
	}

	if err := sse.PatchElementTempl(previewStage(status)); err != nil {
		slog.Debug("preview stage patch failed", "err", err)

		return false
	}

	return true
}

func (s *webServer) getWebStatus(ctx context.Context) webStatus {
	snap := s.daemon.snapshot()
	status := webStatus{
		Camera:          snap.Camera.CameraState(),
		Audio:           snap.Audio,
		Gesture:         snap.Gesture,
		InCall:          snap.InCall,
		Auto:            snap.Auto,
		Online:          snap.Online,
		Controllable:    snap.Controllable,
		Device:          snap.Device,
		Model:           string(snap.Model),
		Error:           snap.Error,
		LastSynced:      formatLastSynced(snap.LastSynced),
		LastSyncedAt:    snap.LastSynced,
		Version:         s.daemon.buildVersion,
		PresetNames:     snap.Presets,
		TrackMode:       snap.TrackMode,
		Speeds:          snap.Speeds,
		UnsupportedHint: snap.UnsupportedHint,
		Update:          snap.Update,
		Firmware:        snap.Firmware,

		CameraReassertPending: snap.CameraReassertPending,

		Degraded:        len(snap.DegradedReasons) > 0,
		DegradedReasons: snap.DegradedReasons,
	}

	if status.Online {
		status.PTZValues = pixy.HomePTZ()
	}

	// Battery reads take d.mu themselves (v2Read guards), so they happen
	// AFTER the outer lock is released — never nest the RLocks.
	if reading, ok := s.daemon.powerStatus(ctx); ok {
		status.Battery = reading.String()
		status.BatteryPercent = reading.Level
		status.BatteryCharging = reading.Charging
	}

	return status
}

func (s *webServer) getWebStatusWithPTZ(ctx context.Context) webStatus {
	status := s.getWebStatus(ctx)
	if !status.Online {
		return status
	}

	status.PTZValues = s.daemon.displayedPTZ(ctx, status.Device)

	return status
}

func (s *webServer) handleIndex(responseWriter http.ResponseWriter, request *http.Request) {
	status := s.getWebStatusWithPTZ(request.Context())
	templ.Handler(page(status)).ServeHTTP(responseWriter, request) //nolint:contextcheck
}

// handleStatusPanel renders the panel as plain HTML for testing and direct access.
// The DataStar UI receives panel updates via SSE patches from handleEvents and
// action handlers.
func (s *webServer) handleStatusPanel(responseWriter http.ResponseWriter, request *http.Request) {
	status := s.getWebStatusWithPTZ(request.Context())
	templ.Handler(statusPanel(status)).ServeHTTP(responseWriter, request) //nolint:contextcheck
}

func drainBroadcasts(ch <-chan struct{}) {
	for {
		select {
		case <-ch:
		default:
			return
		}
	}
}

// handleEvents is the persistent SSE connection. DataStar establishes this via
// data-init="@get('/ui/events', {openWhenHidden: true})". It sends the current
// panel, header badge, and preview stage on connect, then patches on every
// state-change broadcast.
func (s *webServer) handleEvents(responseWriter http.ResponseWriter, request *http.Request) {
	// The server has no global WriteTimeout (httpWriteTimeoutDisabled), so this
	// persistent stream needs no per-handler deadline reset. An abandoned client
	// still ends the handler via sse.Context().Done().
	sse := datastar.NewSSE(responseWriter, request)

	// Subscribe BEFORE reading the state for the initial patch: the broadcaster
	// is level-triggered, not replayed, so a change landing between that read
	// and the subscription would never reach this client. Notifications that
	// arrived up to here are drained because the patch below carries that
	// state; a burst of pending notifications coalesces into that one patch.
	// The drain must run BEFORE the state read: done after the patch it
	// swallowed a change that the patch does not carry yet.
	ch := s.daemon.broadcaster.Subscribe()
	defer s.daemon.broadcaster.Unsubscribe(ch)

	drainBroadcasts(ch)

	status := s.getWebStatusWithPTZ(request.Context())
	if err := sse.PatchElementTempl(statusPanel(status)); err != nil { //nolint:contextcheck
		return
	}

	// The page HTML was rendered earlier, so the header badge and preview
	// stage can be stale by the time this stream connects; correct them here
	// too. lastPreview records the key actually patched.
	if !patchDeviceStage(sse, status) { //nolint:contextcheck
		return
	}

	lastPreview := previewKeyOfStatus(status)

	for {
		select {
		case <-sse.Context().Done():
			return
		case _, ok := <-ch:
			if !ok {
				return
			}

			drainBroadcasts(ch)

			refreshed := s.getWebStatusWithPTZ(request.Context())
			if err := sse.PatchElementTempl(statusPanel(refreshed)); err != nil { //nolint:contextcheck
				return
			}

			if key := previewKeyOfStatus(refreshed); key != lastPreview {
				if !patchDeviceStage(sse, refreshed) { //nolint:contextcheck
					return
				}

				lastPreview = key
			}
		}
	}
}

// patchPanel renders the status panel as a DataStar SSE element patch.
func (s *webServer) patchPanel(sse *datastar.ServerSentEventGenerator, status webStatus) {
	if err := sse.PatchElementTempl(statusPanel(status)); err != nil {
		slog.Debug("status panel patch failed", "err", err)
	}

	sendToastScript(sse, &status)
}

// patchPanelWithStage is patchPanel plus the header badge and preview stage
// when a command changed any field they render from (online/device/privacy).
// The toast script goes last so clients toast after the DOM has morphed.
func (s *webServer) patchPanelWithStage(
	sse *datastar.ServerSentEventGenerator,
	status webStatus,
	before previewKey,
) {
	if err := sse.PatchElementTempl(statusPanel(status)); err != nil {
		slog.Debug("status panel patch failed", "err", err)
	}

	if previewKeyOfStatus(status) != before {
		_ = patchDeviceStage(sse, status)
	}

	sendToastScript(sse, &status)
}

// sendToastScript dispatches a toast via ExecuteScript so the client-side
// auto-dismiss logic handles fading. strconv.Quote produces a safe JS string literal.
func sendToastScript(sse *datastar.ServerSentEventGenerator, status *webStatus) {
	msg := status.Toast

	tt := status.ToastType
	if status.Error != "" {
		msg = status.Error
		tt = toastTypeError
	}

	if msg == "" {
		return
	}

	script := fmt.Sprintf("window.__showToast(%s, %s)", strconv.Quote(msg), strconv.Quote(string(tt)))
	if err := sse.ExecuteScript(script); err != nil {
		slog.Debug("toast script dispatch failed", "err", err)
	}
}

func (s *webServer) action(command string) http.HandlerFunc {
	return func(responseWriter http.ResponseWriter, request *http.Request) {
		request.Body = http.MaxBytesReader(responseWriter, request.Body, maxBodyBytes)
		before := s.previewKey()

		result := s.daemon.handleCommand(request.Context(), command)

		slog.Debug("web action", "cmd", command, "response", result.String())

		status := s.getWebStatusWithPTZ(request.Context())
		toast, toastType := actionToast(command)
		applyResultToStatus(result, &status, toast, toastType)

		sse := datastar.NewSSE(responseWriter, request)
		s.patchPanelWithStage(sse, status, before) //nolint:contextcheck // templ rendering handles context internally
	}
}

func actionToast(command string) (string, toastType) {
	info, ok := actionToasts[command]
	if !ok {
		return "", ""
	}

	return info.msg, info.kind
}

func applyResultToStatus(result CommandResult, status *webStatus, toast string, tt toastType) {
	if result.IsError() {
		status.Error = result.String()
	} else {
		status.Toast = toast
		status.ToastType = tt
	}
}

func (s *webServer) handleAudio(responseWriter http.ResponseWriter, request *http.Request) {
	request.Body = http.MaxBytesReader(responseWriter, request.Body, maxBodyBytes)
	mode := request.PathValue("mode")

	cmd := cmdAudio
	if mode != "" {
		cmd = cmdAudio + " " + mode
	}

	result := s.daemon.handleCommand(request.Context(), cmd)
	slog.Debug("web audio", "cmd", cmd, "response", result.String())

	status := s.getWebStatusWithPTZ(request.Context())

	toast := toastAudioChanged
	if !result.IsError() {
		toast = "Audio: " + string(status.Audio)
	}

	applyResultToStatus(result, &status, toast, toastTypeSuccess)

	sse := datastar.NewSSE(responseWriter, request)
	s.patchPanel(sse, status) //nolint:contextcheck // templ rendering handles context internally
}

// axisFromRequest parses the {axis} path segment and validates it as a PTZ
// axis, writing a 400 response and reporting false when it is missing or
// invalid. Shared by the web endpoints that route on an axis.
func axisFromRequest(responseWriter http.ResponseWriter, request *http.Request) (pixy.Axis, bool) {
	axis := pixy.Axis(request.PathValue("axis"))

	if string(axis) == "" || !ptzAxisValid(axis) {
		http.Error(responseWriter, "invalid axis", http.StatusBadRequest)

		return "", false
	}

	return axis, true
}

func (s *webServer) handlePTZ(responseWriter http.ResponseWriter, request *http.Request) {
	axis, valid := axisFromRequest(responseWriter, request)
	if !valid {
		return
	}

	val, ok := readAxisSignal(responseWriter, request, axis)
	if !ok {
		return
	}

	info := ptzAxes[axis]
	intVal := info.Range.Clamp(val)
	result := s.daemon.handleCommand(request.Context(), string(axis)+" "+strconv.Itoa(intVal))
	slog.Debug("web ptz", "axis", axis, "val", intVal, "response", result.String())

	sse := datastar.NewSSE(responseWriter, request)

	if result.IsError() {
		status := s.getWebStatusWithPTZ(request.Context())
		applyResultToStatus(result, &status, "", "")
		s.patchPanel(sse, status) //nolint:contextcheck // templ rendering handles context internally

		return
	}

	status := s.getWebStatusWithPTZ(request.Context())
	if err := sse.MarshalAndPatchSignals(status.PTZValues); err != nil {
		slog.Debug("PTZ signal patch failed", "err", err)
	}
}

// readAxisSignal reads the DataStar signals a slider posted and returns the
// value addressed to axis. The signal must be present and an integer: a
// missing, null or fractional value answers 400 and never reaches the
// camera, because a defaulted 0 would be a real move (zoom 0 clamps to the
// wide end).
func readAxisSignal(
	responseWriter http.ResponseWriter,
	request *http.Request,
	axis pixy.Axis,
) (int, bool) {
	var signals map[string]json.RawMessage

	if err := datastar.ReadSignals(request, &signals); err != nil {
		http.Error(responseWriter, "invalid signals", http.StatusBadRequest)

		return 0, false
	}

	raw, present := signals[string(axis)]
	if !present {
		http.Error(responseWriter, "missing "+string(axis)+" signal", http.StatusBadRequest)

		return 0, false
	}

	val, err := strconv.Atoi(string(raw))
	if err != nil {
		http.Error(responseWriter, "invalid "+string(axis)+" signal", http.StatusBadRequest)

		return 0, false
	}

	return val, true
}

// presetAction builds a handler for the preset commands that address a
// preset by name path segment: it validates the name (same rules as
// handlePresetSave, so every preset route has one validation surface),
// dispatches `preset <verb> <name>` through the command path, and patches
// the panel with the outcome.
func (s *webServer) presetAction(verb string) http.HandlerFunc {
	return func(responseWriter http.ResponseWriter, request *http.Request) {
		name := request.PathValue("name")
		if err := pixy.ValidatePresetName(name); err != nil {
			http.Error(responseWriter, err.Error(), errorfamily.HTTPStatus(err))

			return
		}

		s.patchPresetResult(responseWriter, request, cmdPreset+" "+verb+" "+name)
	}
}

// patchPresetResult is the shared tail of every preset web handler: run the
// command, refresh the panel status, and morph the panel with the outcome.
func (s *webServer) patchPresetResult(responseWriter http.ResponseWriter, request *http.Request, command string) {
	result := s.daemon.handleCommand(request.Context(), command)

	status := s.getWebStatusWithPTZ(request.Context())
	applyResultToStatus(result, &status, result.String(), toastTypeSuccess)

	sse := datastar.NewSSE(responseWriter, request)
	s.patchPanel(sse, status) //nolint:contextcheck // templ rendering handles context internally
}

func (s *webServer) handlePresetSave(responseWriter http.ResponseWriter, request *http.Request) {
	name := request.PathValue("name")

	err := pixy.ValidatePresetName(name)
	if err != nil {
		http.Error(responseWriter, err.Error(), errorfamily.HTTPStatus(err))

		return
	}

	s.patchPresetResult(responseWriter, request, cmdPreset+" "+presetSave+" "+name)
}

// handlePresetPull implements POST /ui/preset/pull — the web surface for
// sweeping hardware motor slots into software presets (TODO #141). The sweep
// is read-only on the hardware side (nothing moves), so unlike push it needs
// no browser confirm() gate.
func (s *webServer) handlePresetPull(responseWriter http.ResponseWriter, request *http.Request) {
	s.patchPresetResult(responseWriter, request, cmdPreset+" "+presetPull)
}

func (s *webServer) serveDatastarJS(responseWriter http.ResponseWriter, _ *http.Request) {
	responseWriter.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	responseWriter.Header().Set("Cache-Control", staticCacheControl(s.daemon.buildVersion))

	if _, writeErr := responseWriter.Write(static.Bytes()); writeErr != nil {
		slog.Debug("datastar.js write failed (client likely gone)", "error", writeErr)
	}
}

func newWebMux(server *webServer) *http.ServeMux {
	return buildWebRoutes(server).mux
}

// buildWebRoutes assembles the whole route table: the static files and pages,
// the web panel's own DataStar transport under /ui, the media endpoints, the
// JSON API with its OpenAPI document, and in debug mode pprof. Every route
// registered directly goes through the table, so a test can compare the table
// against the OpenAPI document.
func buildWebRoutes(server *webServer) *webRoutes {
	routes := &webRoutes{mux: http.NewServeMux()}

	routes.handleFunc("GET /static/datastar.js", server.serveDatastarJS)
	routes.handle(
		"GET /static/",
		cachingFS{handler: http.FileServer(http.FS(staticFS)), version: server.daemon.buildVersion},
	)
	routes.handleFunc("GET /{$}", server.handleIndex)
	routes.handleFunc("GET /panel", server.handleStatusPanel)
	routes.handleFunc("GET /ui/events", server.handleEvents)

	registerUIActions(routes, server)

	routes.handleFunc("GET /api/snapshot", server.handleSnapshot)
	routes.handleFunc("GET /api/stream", server.handleStream)
	routes.handle("GET /metrics", promhttp.Handler())

	registerAPI(routes, server)

	if server.daemon.config.Debug {
		registerDebugRoutes(routes)
	}

	return routes
}

// registerUIActions declares the web panel's own transport: DataStar action
// endpoints that answer SSE panel patches, not JSON. They are the UI's
// private interface; the public one is the JSON API under /api.
func registerUIActions(routes *webRoutes, server *webServer) {
	routes.handleFunc("POST /ui/track", server.action(cmdTrack))
	routes.handleFunc("POST /ui/"+cmdIdle, server.action(cmdIdle))
	routes.handleFunc("POST /ui/privacy", server.action(cmdPrivacy))
	routes.handleFunc("POST /ui/toggle-privacy", server.action(cmdTogglePrivacy))
	routes.handleFunc("POST /ui/audio/{mode}", server.handleAudio)
	routes.handleFunc("POST /ui/gesture", server.action(cmdToggleGesture))
	routes.handleFunc("POST /ui/auto", server.action(cmdToggleAuto))
	routes.handleFunc("POST /ui/center", server.action(cmdCenter))
	routes.handleFunc("POST /ui/sync", server.action(cmdSync))
	routes.handleFunc("POST /ui/probe", server.action(cmdProbe))
	routes.handleFunc("POST /ui/preset/save/{name}", server.handlePresetSave)
	routes.handleFunc("POST /ui/preset/load/{name}", server.presetAction(presetLoad))
	routes.handleFunc("POST /ui/preset/delete/{name}", server.presetAction(presetDelete))
	// push moves the physical camera — the UI gates it behind a browser confirm().
	routes.handleFunc("POST /ui/preset/push/{name}", server.presetAction(presetPush))
	routes.handleFunc("POST /ui/preset/pull", server.handlePresetPull)
	routes.handleFunc("POST /ui/ptz/{axis}", server.handlePTZ)
	routes.handleFunc("POST /ui/ptz/", func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "missing axis", http.StatusBadRequest)
	})
	routes.handleFunc("POST /ui/speed/{axis}", server.handleSpeed)
	routes.handleFunc("POST /ui/tracking/{variant}", server.handleTrackingVariant)
}

// registerDebugRoutes exposes pprof, debug mode only.
func registerDebugRoutes(routes *webRoutes) {
	routes.handleFunc("GET /debug/pprof/", pprof.Index)
	routes.handleFunc("GET /debug/pprof/cmdline", pprof.Cmdline)
	routes.handleFunc("GET /debug/pprof/profile", pprof.Profile)
	routes.handleFunc("GET /debug/pprof/symbol", pprof.Symbol)
	routes.handleFunc("GET /debug/pprof/trace", pprof.Trace)
}

// speedSignals mirrors the client-side speed slider signals
// ($speedPan/$speedTilt/$speedZoom) sent by DataStar in the POST body.
type speedSignals struct {
	SpeedPan  float64 `json:"speedPan"`
	SpeedTilt float64 `json:"speedTilt"`
	SpeedZoom float64 `json:"speedZoom"`
}

func (s speedSignals) get(axis pixy.Axis) float64 {
	switch axis {
	case pixy.AxisPan:
		return s.SpeedPan
	case pixy.AxisTilt:
		return s.SpeedTilt
	case pixy.AxisZoom:
		return s.SpeedZoom
	default:
		return 0
	}
}

// handleSpeed implements POST /ui/speed/{axis} — the web surface for the
// HID motor-speed command. Values arrive as DataStar signals and are
// dispatched through the same `speed` command path as the CLI, so validation
// and device behavior have a single definition.
func (s *webServer) handleSpeed(responseWriter http.ResponseWriter, request *http.Request) {
	axis, valid := axisFromRequest(responseWriter, request)
	if !valid {
		return
	}

	var signals speedSignals
	if err := datastar.ReadSignals(request, &signals); err != nil {
		http.Error(responseWriter, "invalid signals", http.StatusBadRequest)

		return
	}

	speed := signals.get(axis)
	speedCmd := cmdSpeed + " " + string(axis) + " " + strconv.FormatFloat(speed, 'f', -1, 64)
	result := s.daemon.handleCommand(request.Context(), speedCmd)

	slog.Debug("web speed", "axis", axis, "speed", speed, "response", result.String())

	status := s.getWebStatusWithPTZ(request.Context())

	applyResultToStatus(result, &status, toastSpeedChanged, toastTypeSuccess)

	sse := datastar.NewSSE(responseWriter, request)
	s.patchPanel(sse, status) //nolint:contextcheck // templ rendering handles context internally
}

// handleTrackingVariant implements POST /ui/tracking/{variant} — the web
// picker for the tracking variant, routed through the same command path as
// the CLI.
func (s *webServer) handleTrackingVariant(responseWriter http.ResponseWriter, request *http.Request) {
	variant := request.PathValue("variant")

	result := s.daemon.handleCommand(request.Context(), cmdTracking+" "+variant)

	slog.Debug("web tracking variant", "variant", variant, "response", result.String())

	status := s.getWebStatusWithPTZ(request.Context())

	toast, tt := actionToast(cmdTracking)
	applyResultToStatus(result, &status, toast, tt)

	sse := datastar.NewSSE(responseWriter, request)
	s.patchPanel(sse, status) //nolint:contextcheck // templ rendering handles context internally
}
