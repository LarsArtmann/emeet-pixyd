//go:build linux

package main

import (
	"context"
	"embed"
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
		Version:         buildVersion,
		PresetNames:     snap.Presets,
		TrackMode:       snap.TrackMode,
		Speeds:          snap.Speeds,
		UnsupportedHint: snap.UnsupportedHint,
		Update:          snap.Update,

		Degraded:        len(snap.DegradedReasons) > 0,
		DegradedReasons: snap.DegradedReasons,
	}

	if status.Online {
		status.PTZValues = pixy.PTZValues{Pan: 0, Tilt: 0, Zoom: pixy.ZoomDefault}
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

	dev := status.Device

	if values, valid := s.daemon.ptzCache.Get(); valid {
		status.Pan = values.Pan
		status.Tilt = values.Tilt
		status.Zoom = values.Zoom

		return status
	}

	ptz := s.daemon.deps.parsePTZ(ctx, dev)
	s.daemon.ptzCache.Set(ptz, ptzCacheTTL)

	status.Pan = ptz.Pan
	status.Tilt = ptz.Tilt
	status.Zoom = ptz.Zoom

	return status
}

func (s *webServer) handleIndex(responseWriter http.ResponseWriter, request *http.Request) {
	status := s.getWebStatusWithPTZ(request.Context())
	templ.Handler(page(status)).ServeHTTP(responseWriter, request) //nolint:contextcheck
}

func (s *webServer) handleHealth(responseWriter http.ResponseWriter, _ *http.Request) {
	snap := s.daemon.snapshot()

	status := http.StatusOK
	if !snap.Online {
		status = http.StatusServiceUnavailable
	}

	if err := writeJSON(responseWriter, status, healthResponse{
		Status:   boolStr(snap.Online, "ok", "offline"),
		Camera:   snap.Camera.CameraState(),
		Version:  buildVersion,
		Degraded: len(snap.DegradedReasons) > 0,
		Reasons:  snap.DegradedReasons,
	}); err != nil {
		slog.Debug("health response write failed", "err", err)
	}
}

type healthResponse struct {
	Status   string           `json:"status"`
	Camera   pixy.CameraState `json:"camera"`
	Version  string           `json:"version"`
	Degraded bool             `json:"degraded"`
	Reasons  []string         `json:"reasons,omitempty"`
}

// statusResponse is the JSON contract served at GET /api/status for
// status-bar and desktop-shell widgets (Quickshell / DankMaterialShell, or any
// HTTP client). The field names are a stable public interface chosen by widget
// authors — rename with care. Unlike /api/health it always answers 200 while
// the daemon runs, even with the camera unplugged, so a widget can tell
// "daemon down" (connection refused) apart from "camera offline" (`online`
// false) without parsing error bodies.
type statusResponse struct {
	Camera       pixy.CameraState `json:"camera"`
	Device       string           `json:"device"`
	Model        string           `json:"model"`
	Online       bool             `json:"online"`
	Controllable bool             `json:"controllable"`
	InCall       bool             `json:"inCall"`
	Auto         pixy.AutoMode    `json:"auto"`
	Audio        pixy.AudioMode   `json:"audio"`
	Gesture      bool             `json:"gesture"`
	Battery      string           `json:"battery,omitzero"`
	// BatteryPercent and BatteryCharging are additive (2026-11-07): the
	// machine-readable split of the legacy display string, so bar widgets can
	// style charging state without parsing. Both omit at their zero value —
	// absent means the device answered no battery query.
	BatteryPercent  int      `json:"batteryPercent,omitzero"`
	BatteryCharging bool     `json:"batteryCharging,omitzero"`
	Version         string   `json:"version"`
	Degraded        bool     `json:"degraded"`
	Reasons         []string `json:"reasons,omitempty"`
	// UnsupportedHint is additive and absent when nothing is recognized on
	// the bus — widget consumers keep working unchanged (ADR 2026-09-28).
	UnsupportedHint string `json:"unsupportedHint,omitempty"`
	// Update is additive and absent while the daemon runs the newest
	// release (or before the first check): the observed newer release
	// (version + release-page URL) for widgets that want a badge.
	Update *availableUpdate `json:"update,omitempty"`
}

// handleStatusJSON serves the widget-facing status contract. It reuses
// getWebStatus so the payload carries the same state (and the TTL-cached
// battery reading) the web panel and Waybar already show.
func (s *webServer) handleStatusJSON(responseWriter http.ResponseWriter, request *http.Request) {
	status := s.getWebStatus(request.Context())

	resp := statusResponse{
		Camera:          status.Camera,
		Device:          status.Device,
		Model:           status.Model,
		Online:          status.Online,
		Controllable:    status.Controllable,
		InCall:          status.InCall,
		Auto:            status.Auto,
		Audio:           status.Audio,
		Gesture:         status.Gesture,
		Battery:         status.Battery,
		BatteryPercent:  status.BatteryPercent,
		BatteryCharging: status.BatteryCharging,
		Version:         status.Version,
		Degraded:        status.Degraded,
		Reasons:         status.DegradedReasons,
		UnsupportedHint: status.UnsupportedHint,
		Update:          status.Update,
	}

	if err := writeJSON(responseWriter, http.StatusOK, resp); err != nil {
		slog.Debug("status response write failed", "err", err)
	}
}

// handleStatusPanel renders the panel as plain HTML for testing and direct access.
// The DataStar UI receives panel updates via SSE patches from handleEvents and
// action handlers.
func (s *webServer) handleStatusPanel(responseWriter http.ResponseWriter, request *http.Request) {
	status := s.getWebStatusWithPTZ(request.Context())
	templ.Handler(statusPanel(status)).ServeHTTP(responseWriter, request) //nolint:contextcheck
}

// handleEvents is the persistent SSE connection. DataStar establishes this via
// data-init="@get('/api/events', {openWhenHidden: true})". It sends the current
// panel on connect, then patches on every state-change broadcast.
func (s *webServer) handleEvents(responseWriter http.ResponseWriter, request *http.Request) {
	// The server has no global WriteTimeout (httpWriteTimeoutDisabled), so this
	// persistent stream needs no per-handler deadline reset. An abandoned client
	// still ends the handler via sse.Context().Done().
	sse := datastar.NewSSE(responseWriter, request)

	// Subscribe BEFORE reading the state for the initial patch: the broadcaster
	// is level-triggered, not replayed, so a change landing between that read
	// and the subscription would never reach this client. Notifications that
	// arrived up to here are drained because the patch below carries that
	// state; every later one stays queued and gets its own patch. The drain
	// must run BEFORE the state read: done after the patch it swallowed a
	// change that the patch does not carry yet.
	ch := s.daemon.broadcaster.Subscribe()
	defer s.daemon.broadcaster.Unsubscribe(ch)

	select {
	case <-ch:
	default:
	}

	status := s.getWebStatusWithPTZ(request.Context())
	if err := sse.PatchElementTempl(statusPanel(status)); err != nil { //nolint:contextcheck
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

	var signals pixy.PTZValues
	if err := datastar.ReadSignals(request, &signals); err != nil {
		http.Error(responseWriter, "invalid signals", http.StatusBadRequest)

		return
	}

	val, _ := signals.Get(axis)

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

// handlePresetPull implements POST /api/preset/pull — the web surface for
// sweeping hardware motor slots into software presets (TODO #141). The sweep
// is read-only on the hardware side (nothing moves), so unlike push it needs
// no browser confirm() gate.
func (s *webServer) handlePresetPull(responseWriter http.ResponseWriter, request *http.Request) {
	s.patchPresetResult(responseWriter, request, cmdPreset+" "+presetPull)
}

func serveDatastarJS(responseWriter http.ResponseWriter, _ *http.Request) {
	responseWriter.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	responseWriter.Header().Set("Cache-Control", staticCacheControl(buildVersion))

	if _, writeErr := responseWriter.Write(static.Bytes()); writeErr != nil {
		slog.Debug("datastar.js write failed (client likely gone)", "error", writeErr)
	}
}

func newWebMux(server *webServer) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /static/datastar.js", serveDatastarJS)
	mux.Handle("GET /static/", cachingFS{handler: http.FileServer(http.FS(staticFS))})
	mux.HandleFunc("GET /{$}", server.handleIndex)
	mux.HandleFunc("GET /panel", server.handleStatusPanel)
	mux.HandleFunc("GET /api/events", server.handleEvents)
	mux.HandleFunc("GET /api/health", server.handleHealth)
	mux.HandleFunc("GET /api/status", server.handleStatusJSON)
	mux.HandleFunc("POST /api/track", server.action(cmdTrack))
	mux.HandleFunc("POST /api/"+cmdIdle, server.action(cmdIdle))
	mux.HandleFunc("POST /api/privacy", server.action(cmdPrivacy))
	mux.HandleFunc("POST /api/toggle-privacy", server.action(cmdTogglePrivacy))
	mux.HandleFunc("POST /api/audio/{mode}", server.handleAudio)
	mux.HandleFunc("POST /api/gesture", server.action(cmdToggleGesture))
	mux.HandleFunc("POST /api/auto", server.action(cmdToggleAuto))
	mux.HandleFunc("POST /api/center", server.action(cmdCenter))
	mux.HandleFunc("POST /api/sync", server.action(cmdSync))
	mux.HandleFunc("POST /api/probe", server.action(cmdProbe))
	mux.HandleFunc("POST /api/preset/save/{name}", server.handlePresetSave)
	mux.HandleFunc("POST /api/preset/load/{name}", server.presetAction(presetLoad))
	mux.HandleFunc("POST /api/preset/delete/{name}", server.presetAction(presetDelete))
	// push moves the physical camera — the UI gates it behind a browser confirm().
	mux.HandleFunc("POST /api/preset/push/{name}", server.presetAction(presetPush))
	mux.HandleFunc("POST /api/preset/pull", server.handlePresetPull)
	mux.HandleFunc("POST /api/ptz/{axis}", server.handlePTZ)
	mux.HandleFunc("POST /api/speed/{axis}", server.handleSpeed)
	mux.HandleFunc("POST /api/tracking/{variant}", server.handleTrackingVariant)
	mux.HandleFunc("POST /api/ptz/", func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "missing axis", http.StatusBadRequest)
	})
	mux.HandleFunc("GET /api/snapshot", server.handleSnapshot)
	mux.HandleFunc("GET /api/stream", server.handleStream)
	mux.Handle("GET /metrics", promhttp.Handler())

	if server.daemon.config.Debug {
		mux.HandleFunc("GET /debug/pprof/", pprof.Index)
		mux.HandleFunc("GET /debug/pprof/cmdline", pprof.Cmdline)
		mux.HandleFunc("GET /debug/pprof/profile", pprof.Profile)
		mux.HandleFunc("GET /debug/pprof/symbol", pprof.Symbol)
		mux.HandleFunc("GET /debug/pprof/trace", pprof.Trace)
	}

	return mux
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

// handleSpeed implements POST /api/speed/{axis} — the web surface for the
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

// handleTrackingVariant implements POST /api/tracking/{variant} — the web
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
