//go:build linux

package main

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	errorfamily "github.com/larsartmann/go-error-family"
)

// The firmware checker asks the vendor's public per-model manifest whether a
// newer camera firmware exists and records the verdict so a later surface
// can show a small notice. It NEVER flashes: firmware updates stay with the
// vendor's EMEET STUDIO app (teardown 2026-12-22). Only the PIXY 2K has a
// public manifest; the PIXY 4K sits behind the app-only fw.emeet.ai API and
// Piko Dual has none, so those models are never fetched for. The checker is
// opt-in (default OFF) because an outbound call to the vendor is a privacy
// decision the user makes; all failures are debug-logged only.
const (
	// firmwareCheckInitialDelay puts the first check 45s after startup,
	// clear of the daemon-update check's first fetch at 30s so the two
	// outbound calls never share a second.
	firmwareCheckInitialDelay = 45 * time.Second
	firmwareCheckInterval     = 24 * time.Hour
	firmwareFetchTimeout      = 10 * time.Second

	// firmwareMaxBodyBytes caps the manifest body. The flat vendor object is
	// roughly 1 KiB, so anything larger is not the manifest we know.
	firmwareMaxBodyBytes = 64 * 1024
)

// firmwareManifestTarget is everything a model with a public manifest has:
// the vendor URL and the USB product ID the manifest's device_pid names.
type firmwareManifestTarget struct {
	url string
	pid pixy.USBProductID
}

// firmwareManifestTargets maps the one model with a public manifest today.
// Teardown evidence 2026-12-22 (docs/reviews/2026-12-22_pixy-firmware-teardown.html).
//
//nolint:gochecknoglobals // static vendor manifest table
var firmwareManifestTargets = map[pixy.Model]firmwareManifestTarget{
	pixy.Model2K: {
		url: "https://www.emeet.ai/device_software/EMEET_STUDIO/pixy_2k/device_upgrade_pixy_2k.json",
		pid: pixy.ProductID2K,
	},
}

// firmwareManifestURL returns the public firmware manifest of a model, ok
// false for models without one (PIXY 4K, Piko Dual today): those devices
// never produce a fetch.
func firmwareManifestURL(model pixy.Model) (string, bool) {
	target, ok := firmwareManifestTargets[model]

	return target.url, ok
}

// firmwareDevicePID is the USB product ID a model's firmware manifest
// applies to. The mapping is exact for the models with a manifest: only
// registered devices report pixy.Model2K (user extra PIDs carry the
// "PIXY (PID 0x…)" display model instead), so Model2K implies PID 0x0118.
func firmwareDevicePID(model pixy.Model) (pixy.USBProductID, bool) {
	target, ok := firmwareManifestTargets[model]

	return target.pid, ok
}

// newFirmwareHTTPClient builds a fresh manifest client for one daemon: the
// same timeout everywhere, no shared transport state between daemons or tests.
func newFirmwareHTTPClient() *http.Client {
	return &http.Client{Timeout: firmwareFetchTimeout}
}

// fetchFirmwareManifest GETs the vendor manifest and decodes it strictly:
// unknown keys are tolerated (the vendor adds fields freely), a body over
// firmwareMaxBodyBytes is rejected before decode, and a manifest without a
// parseable ap_version is an error so a malformed feed can never surface a
// verdict. Non-2xx answers are Transient — the checker retries next tick.
func fetchFirmwareManifest(ctx context.Context, client *http.Client, url string) (pixy.FirmwareManifest, error) {
	req, reqErr := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if reqErr != nil {
		return pixy.FirmwareManifest{}, errorfamily.WrapTransientf(
			reqErr,
			"firmware.build_request",
			"build request for %s",
			url,
		)
	}

	resp, getErr := client.Do(req)
	if getErr != nil {
		return pixy.FirmwareManifest{}, errorfamily.WrapTransientf(getErr, "firmware.fetch", "fetch %s", url)
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			slog.Debug("firmware manifest body close failed", "error", closeErr)
		}
	}()

	if resp.StatusCode != http.StatusOK {
		return pixy.FirmwareManifest{}, errorfamily.NewTransient(
			"firmware.http_status",
			fmt.Sprintf("GET %s answered %s", url, resp.Status),
		)
	}

	body, readErr := io.ReadAll(io.LimitReader(resp.Body, firmwareMaxBodyBytes+1))
	if readErr != nil {
		return pixy.FirmwareManifest{}, errorfamily.WrapTransientf(readErr, "firmware.read_body", "read %s body", url)
	}

	if len(body) > firmwareMaxBodyBytes {
		return pixy.FirmwareManifest{}, errorfamily.NewTransient(
			"firmware.manifest_too_large",
			fmt.Sprintf("firmware manifest %s carries %d bytes, want at most %d", url, len(body), firmwareMaxBodyBytes),
		)
	}

	var manifest pixy.FirmwareManifest
	if decodeErr := json.Unmarshal(body, &manifest); decodeErr != nil {
		return pixy.FirmwareManifest{}, errorfamily.WrapTransientf(decodeErr, "firmware.decode", "decode %s body", url)
	}

	if _, ok := manifest.LatestFirmware(); !ok {
		return pixy.FirmwareManifest{}, errorfamily.NewTransient(
			"firmware.manifest_incomplete",
			fmt.Sprintf("firmware manifest %s lacks a parseable ap_version (got %q)", url, manifest.APVersion),
		)
	}

	return manifest, nil
}

// fetchLatestFirmwareManifest resolves the model's public manifest URL and
// fetches it. A model without a public manifest answers a rejection WITHOUT
// any network use, so the caller cannot be tricked into probing vendor
// endpoints that do not exist.
func fetchLatestFirmwareManifest(
	ctx context.Context,
	client *http.Client,
	model pixy.Model,
) (pixy.FirmwareManifest, error) {
	url, ok := firmwareManifestURL(model)
	if !ok {
		return pixy.FirmwareManifest{}, errorfamily.NewRejection(
			"firmware.model_unsupported",
			fmt.Sprintf("no public firmware manifest exists for model %q", model),
		)
	}

	return fetchFirmwareManifest(ctx, client, url)
}

// firmwareVerdict is the firmware checker's result for the attached device:
// whether a newer AP firmware exists, both versions, and the vendor's
// download URL. Immutable once constructed.
type firmwareVerdict struct {
	UpdateAvailable bool
	Current         pixy.FirmwareVersion
	Latest          pixy.FirmwareVersion
	UpdateURL       string
}

// noFirmwareVerdict is the "not computable" return value for the ok=false
// paths (a var, not a composite literal, so it stays exhaustruct-clean).
//
//nolint:gochecknoglobals // named zero of a small verdict value type
var noFirmwareVerdict firmwareVerdict

// sameFirmwareVerdict reports whether two verdicts carry the same
// observation for every surface: availability, both versions, and the URL.
// SSE clients are notified only when this flips (never on an unchanged
// check), mirroring the update checker's transition rule.
func sameFirmwareVerdict(a, b firmwareVerdict) bool {
	return a.UpdateAvailable == b.UpdateAvailable &&
		a.Current == b.Current &&
		a.Latest == b.Latest &&
		a.UpdateURL == b.UpdateURL
}

// FirmwareInfo is the camera-firmware verdict as the API reports it: the
// additive /api/status `firmware` object, omitted entirely while no verdict
// exists (check off, model without a public manifest, or unknown firmware
// word). It plays the role UpdateInfo plays for the daemon-update check.
// The daemon never flashes; the URL points at the vendor's EMEET STUDIO
// download.
type FirmwareInfo struct {
	Current         string `json:"current"         doc:"Firmware version the camera reports (for example 2.0.4)."`
	Latest          string `json:"latest"          doc:"Newest camera firmware version the vendor manifest publishes (for example 2.0.5)."`
	UpdateAvailable bool   `json:"updateAvailable" doc:"True while the vendor manifest publishes a newer camera firmware than the camera runs."`
	UpdateURL       string `json:"updateUrl"       doc:"Firmware download URL from the vendor manifest; the update is applied with the EMEET STUDIO app, never by this daemon."`
}

// firmwareInfoFromVerdict projects a computed verdict into the API shape.
func firmwareInfoFromVerdict(v firmwareVerdict) *FirmwareInfo {
	return &FirmwareInfo{
		Current:         v.Current.String(),
		Latest:          v.Latest.String(),
		UpdateAvailable: v.UpdateAvailable,
		UpdateURL:       v.UpdateURL,
	}
}

// firmwareNoticeLine renders the one human-facing notice line shared by the
// web panel and the CLI; empty while no update is available (and while the
// check is off or no verdict exists, where info is nil).
func firmwareNoticeLine(info *FirmwareInfo) string {
	if info == nil || !info.UpdateAvailable {
		return ""
	}

	return fmt.Sprintf("Camera firmware %s; %s available, update with EMEET STUDIO", info.Current, info.Latest)
}

// appendFirmwareNoticeLine appends the firmware notice as a second CLI line
// while an update is available; otherwise the status output stays
// byte-identical (the same rule appendDegradedLines follows).
func (d *Daemon) appendFirmwareNoticeLine(status string) string {
	notice := firmwareNoticeLine(d.snapshot().Firmware)
	if notice == "" {
		return status
	}

	return status + "\n" + notice
}

// firmwareVerdictFor computes the verdict from the device word and a
// manifest. ok is false unless BOTH inputs are known AND the manifest
// applies to the device's PID — a manifest for another model never yields a
// verdict. The verdict is strictly newer-wins: a current version NEWER than
// the manifest is "not available", never a downgrade hint.
func firmwareVerdictFor(
	wordKnown bool,
	current pixy.FirmwareVersion,
	pid pixy.USBProductID,
	manifest *pixy.FirmwareManifest,
) (firmwareVerdict, bool) {
	if manifest == nil || !wordKnown {
		return noFirmwareVerdict, false
	}

	if !manifest.AppliesTo(pid) {
		return noFirmwareVerdict, false
	}

	latest, ok := manifest.LatestFirmware()
	if !ok {
		return noFirmwareVerdict, false
	}

	return firmwareVerdict{
		UpdateAvailable: current.Compare(latest) < 0,
		Current:         current,
		Latest:          latest,
		UpdateURL:       manifest.APURL,
	}, true
}

// firmwareCadence is the firmware checker's timing (see updateCadence for
// the pattern). The zero value resolves to the shipped defaults.
type firmwareCadence struct {
	firstFetchDelay time.Duration
	checkInterval   time.Duration
}

func (c firmwareCadence) resolve() firmwareCadence {
	if c.firstFetchDelay <= 0 {
		c.firstFetchDelay = firmwareCheckInitialDelay
	}

	if c.checkInterval <= 0 {
		c.checkInterval = firmwareCheckInterval
	}

	return c
}

// firmwareCadence returns the checker's timing with the shipped defaults
// filled in for unset values.
func (d *Daemon) firmwareCadence() firmwareCadence {
	return d.firmwares.cadence.resolve()
}

// firmwareState holds the firmware checker's last observation. Guarded by
// its own lock (never d.mu — availability changes on a slow network cadence
// fully independent of camera state; snapshot reads read it as a leaf lock
// the way updateState is read, never the reverse).
type firmwareState struct {
	mu        sync.RWMutex
	manifest  *pixy.FirmwareManifest
	checkedAt time.Time
	lastErr   error

	// cadence is the checker's timing. Tests inject short values before the
	// checker loop starts; a production daemon leaves it zero and reads the
	// resolved defaults. Never written after the loop starts, so reads need
	// no lock.
	cadence firmwareCadence
}

// get returns the currently known manifest, nil when none is known.
func (f *firmwareState) get() *pixy.FirmwareManifest {
	f.mu.RLock()
	defer f.mu.RUnlock()

	return f.manifest
}

// lastChecked returns the time of the last completed check, zero for never.
func (f *firmwareState) lastChecked() time.Time {
	f.mu.RLock()
	defer f.mu.RUnlock()

	return f.checkedAt
}

// lastError returns the failure of the last completed check, nil after a
// successful one.
func (f *firmwareState) lastError() error {
	f.mu.RLock()
	defer f.mu.RUnlock()

	return f.lastErr
}

// set records a fetched manifest as the observation of record.
func (f *firmwareState) set(manifest *pixy.FirmwareManifest) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.manifest = manifest
	f.lastErr = nil
}

// fail records a completed check that could not fetch, KEEPING the last
// known manifest so a transient vendor outage cannot blank the verdict.
func (f *firmwareState) fail(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.lastErr = err
}

// markChecked stamps the check time on both the success and failure path.
func (f *firmwareState) markChecked(at time.Time) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.checkedAt = at
}

// adopt installs a persisted observation at startup.
func (f *firmwareState) adopt(manifest *pixy.FirmwareManifest, checkedAt time.Time) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.manifest = manifest
	f.checkedAt = checkedAt
}

// firmwareObservation reads the verdict's device-side inputs under d.mu
// (acquire → copy → release): the probed model and the firmware word
// (zero/unknown until a probe saw the device's USB bcdDevice).
func (d *Daemon) firmwareObservation() (pixy.Model, bool, pixy.FirmwareVersion) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	return d.model, d.firmwareWord != 0, pixy.FirmwareWordToVersion(d.firmwareWord)
}

// firmwareVerdictLocked is firmwareVerdict for callers already holding d.mu
// (the status snapshot): it reads the device observation and the known
// manifest as leaf locks under d.mu, the same way snapshot reads d.updates.
// Never the reverse: firmwareVerdict (no suffix) must not be called while
// holding d.mu.
func (d *Daemon) firmwareVerdictLocked() (firmwareVerdict, bool) {
	pid, pidOK := firmwareDevicePID(d.model)
	if !pidOK {
		return noFirmwareVerdict, false
	}

	return firmwareVerdictFor(d.firmwareWord != 0, pixy.FirmwareWordToVersion(d.firmwareWord), pid, d.firmwares.get())
}

// firmwareVerdict computes the checker's verdict from the live device
// observation and the known manifest. ok is false when either input is
// missing or the manifest does not apply to the device. Callers must NOT
// hold d.mu (it takes a read lock itself).
func (d *Daemon) firmwareVerdict() (firmwareVerdict, bool) {
	model, wordKnown, current := d.firmwareObservation()

	pid, pidOK := firmwareDevicePID(model)
	if !pidOK {
		return noFirmwareVerdict, false
	}

	return firmwareVerdictFor(wordKnown, current, pid, d.firmwares.get())
}

// firmwareMetricsSnapshot returns the gauge pair of the last completed
// check: whether an update was known, and the check's Unix seconds
// (0 = never checked).
func (d *Daemon) firmwareMetricsSnapshot() (bool, float64) {
	checkedAt := d.firmwares.lastChecked()
	if checkedAt.IsZero() {
		return false, 0
	}

	verdict, computed := d.firmwareVerdict()

	return computed && verdict.UpdateAvailable, float64(checkedAt.UnixNano()) / float64(time.Second)
}

// checkFirmware runs one vendor manifest check and records the verdict. A
// missing firmware word or a model without a public manifest returns before
// any fetch, so no request leaves the machine for a device the checker
// cannot reason about; a transient failure keeps the last known manifest
// (no flapping).
func (d *Daemon) checkFirmware(ctx context.Context) {
	model, wordKnown, _ := d.firmwareObservation()

	if _, manifestKnown := firmwareManifestURL(model); !manifestKnown || !wordKnown {
		slog.Debug("skipping firmware check", "model", model, "firmware_word_known", wordKnown)

		return
	}

	manifest, err := d.deps.firmwareManifest(ctx, model)
	if err != nil {
		d.firmwares.fail(err)
		d.recordCompletedFirmwareCheck(ctx)

		return
	}

	// The pre-fetch verdict is what the broadcast compares against: a set
	// manifest only counts as a transition when the computed verdict differs
	// from what every surface already showed.
	before, beforeOK := d.firmwareVerdict()

	d.firmwares.set(&manifest)
	d.recordCompletedFirmwareCheck(ctx)

	verdict, computed := d.firmwareVerdict()

	// Broadcast only on a verdict transition, never on an unchanged check
	// (the same rule the update checker follows): the SSE panel morphs the
	// notice in and out live. A fetch that stores a manifest which does not
	// apply to the device flips nothing (no verdict before, none after) and
	// must not broadcast.
	transition := beforeOK != computed || (computed && !sameFirmwareVerdict(before, verdict))
	if transition {
		d.broadcastStateChanged()
	}

	switch {
	case !computed:
		slog.Debug("firmware manifest does not apply to this device", "model", model)
	case verdict.UpdateAvailable:
		slog.Info(
			"camera firmware update available",
			"current", verdict.Current.String(),
			"latest", verdict.Latest.String(),
			"url", verdict.UpdateURL,
		)
	default:
		slog.Debug("camera firmware is current", "current", verdict.Current.String(), "latest", verdict.Latest.String())
	}
}

// recordCompletedFirmwareCheck stamps the check, records the metric pair and
// persists the observation, on the success and the failure path alike. A
// failed check is debug-logged here (the single completion log site) while
// the last known manifest stands.
func (d *Daemon) recordCompletedFirmwareCheck(ctx context.Context) {
	now := time.Now()
	d.firmwares.markChecked(now)

	if lastErr := d.firmwares.lastError(); lastErr != nil {
		slog.Debug("firmware check failed; keeping the last known manifest", "error", lastErr)
	}

	available, lastCheck := d.firmwareMetricsSnapshot()
	recordFirmwareMetrics(ctx, available, lastCheck)

	d.persistFirmwareCheck(now)
}

// runFirmwareChecker polls the vendor firmware manifest until ctx is done:
// first 45s after startup (clear of the daemon-update check's first fetch),
// then once per day. Every wait is jittered with the same helper the update
// checker uses, so a fleet of installs does not call the vendor in the same
// second. A persisted verdict (firmware-check.json in the state dir) is
// adopted at startup and defers the first fetch like the update checker's.
// Default OFF: EMEET_PIXYD_FIRMWARE_CHECK=on is the user's explicit privacy
// decision to contact the vendor (one body-less GET per day, PIXY 2K only).
func (d *Daemon) runFirmwareChecker(ctx context.Context) {
	if !d.config.FirmwareCheck {
		slog.Debug("firmware check disabled (EMEET_PIXYD_FIRMWARE_CHECK)")

		return
	}

	cadence := d.firmwareCadence()

	select {
	case <-ctx.Done():
		return
	case <-time.After(jitterUpdateWait(d.firmwareCheckFirstFetchDelay(ctx, cadence))):
	}

	for {
		d.checkFirmware(ctx)

		select {
		case <-ctx.Done():
			return
		case <-time.After(jitterUpdateWait(cadence.checkInterval)):
		}
	}
}
