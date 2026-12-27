//go:build linux

package main

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	errorfamily "github.com/larsartmann/go-error-family"
)

// The surfaces of the firmware verdict (TODO #383 part B): the additive
// /api/status `firmware` object, the SSE transition broadcast, the web panel
// notice line, and the CLI status/version lines. All tests inject the
// manifest through the part A seams (deps.firmwareManifest or
// firmwares.set) — no network use anywhere.

// giveFirmwareVerdict installs the shipped manifest fixture on a daemon that
// believes it is a PIXY 2K running 2.0.4, so every surface has a verdict to
// project.
func giveFirmwareVerdict(t *testing.T, d *Daemon) {
	t.Helper()

	d.model = pixy.Model2K
	d.firmwareWord = 0x2004

	manifest := decodeFirmwareManifestFixture(t, firmwareManifestFixtureJSON)
	d.firmwares.set(&manifest)
}

// manifestWithAPVersion rebuilds the fixture manifest with a different
// ap_version, so tests can vary the vendor's published newest version.
func manifestWithAPVersion(t *testing.T, version string) pixy.FirmwareManifest {
	t.Helper()

	return decodeFirmwareManifestFixture(
		t,
		strings.Replace(firmwareManifestFixtureJSON, `"ap_version": "2.0.5"`, fmt.Sprintf(`"ap_version": %q`, version), 1),
	)
}

func TestStatusAPI_FirmwareAbsentWithoutVerdict(t *testing.T) {
	t.Parallel()

	// Default daemon: EMEET_PIXYD_FIRMWARE_CHECK is off, so no manifest is
	// ever fetched and no verdict exists.
	daemon := newTestDaemon(t, pixy.DesiredPrivacy, testVideoDev, "")
	server := apiServer(t, daemon)

	response := callAPI(t, server, http.MethodGet, "/api/status", nil, "")
	if response.status != http.StatusOK {
		t.Fatalf("GET /api/status = %d, want 200", response.status)
	}

	if strings.Contains(response.text(), "firmware") {
		t.Errorf("status body carries a firmware member without a verdict: %s", response.text())
	}

	// A stored manifest without a device word (the camera never reported its
	// bcdDevice) still answers no verdict: the object must stay absent, not
	// null.
	daemon.model = pixy.Model2K
	daemon.firmwares.set(decodeManifestPointer(t))

	response = callAPI(t, server, http.MethodGet, "/api/status", nil, "")
	if strings.Contains(response.text(), "firmware") {
		t.Errorf("status body carries a firmware member with an unknown firmware word: %s", response.text())
	}
}

// decodeManifestPointer builds the fixture manifest as the checker stores it
// (a pointer), so tests can install an observation without a fetch.
func decodeManifestPointer(t *testing.T) *pixy.FirmwareManifest {
	t.Helper()

	manifest := decodeFirmwareManifestFixture(t, firmwareManifestFixtureJSON)

	return &manifest
}

func TestStatusAPI_FirmwarePresentAfterCheck(t *testing.T) {
	t.Parallel()

	fixture := newFirmwareCheckFixture(t)
	fixture.manifest = decodeFirmwareManifestFixture(t, firmwareManifestFixtureJSON)
	fixture.runCheck(context.Background())

	server := apiServer(t, fixture.Daemon)

	response := callAPI(t, server, http.MethodGet, "/api/status", nil, "")

	var status Status
	response.decode(t, &status)

	if status.Firmware == nil {
		t.Fatalf("status.firmware absent after a completed check, want the verdict")
	}

	if status.Firmware.Current != "2.0.4" {
		t.Errorf("firmware.current = %q, want 2.0.4", status.Firmware.Current)
	}

	if status.Firmware.Latest != "2.0.5" {
		t.Errorf("firmware.latest = %q, want 2.0.5", status.Firmware.Latest)
	}

	if !status.Firmware.UpdateAvailable {
		t.Error("firmware.updateAvailable = false, want true for 2.0.4 vs 2.0.5")
	}

	if status.Firmware.UpdateURL != "https://www.emeet.ai/device_software/EMEET_STUDIO/pixy_2k/yuntai_ap.bin" {
		t.Errorf("firmware.updateUrl = %q, want the vendor ap_url", status.Firmware.UpdateURL)
	}
}

func TestStatusAPI_FirmwarePresentWithoutUpdate(t *testing.T) {
	t.Parallel()

	// The camera already runs the manifest version: the verdict EXISTS (both
	// versions known), so the object stays present with updateAvailable
	// false — presence marks "a verdict exists", the flag marks the notice.
	daemon := newTestDaemon(t, pixy.DesiredPrivacy, testVideoDev, "")
	giveFirmwareVerdict(t, daemon)
	daemon.firmwareWord = 0x2005

	server := apiServer(t, daemon)

	response := callAPI(t, server, http.MethodGet, "/api/status", nil, "")

	var status Status
	response.decode(t, &status)

	if status.Firmware == nil {
		t.Fatalf("status.firmware absent although both versions are known, want the verdict object")
	}

	if status.Firmware.UpdateAvailable {
		t.Errorf("firmware.updateAvailable = true for 2.0.5 vs 2.0.5, want false")
	}
}

func TestCheckFirmware_BroadcastsOnlyOnVerdictTransition(t *testing.T) {
	t.Parallel()

	// firmwareBroadcastFixture wraps the check fixture with a subscriber that
	// survives across checks so broadcasts can be counted per check (the
	// update_broadcast_test.go pattern).
	type firmwareBroadcastFixture struct {
		*firmwareCheckFixture

		notifications <-chan struct{}
	}

	base := newFirmwareCheckFixture(t)
	base.manifest = decodeFirmwareManifestFixture(t, firmwareManifestFixtureJSON)

	fixture := &firmwareBroadcastFixture{
		firmwareCheckFixture: base,
		notifications:        base.broadcaster.Subscribe(),
	}

	t.Cleanup(func() { base.broadcaster.Unsubscribe(fixture.notifications) })

	runCheckAndCount := func() int {
		fixture.runCheck(context.Background())

		count := 0

	drain:
		for {
			select {
			case <-fixture.notifications:
				count++
			default:
				break drain
			}
		}

		return count
	}

	// First verdict: the notice morphs in, exactly one broadcast.
	if got := runCheckAndCount(); got != 1 {
		t.Fatalf("first verdict broadcasts = %d, want exactly 1", got)
	}

	// The same manifest again: unchanged verdict, no broadcast.
	if got := runCheckAndCount(); got != 0 {
		t.Fatalf("re-check with the same verdict broadcasts = %d, want 0", got)
	}

	// A newer manifest version changes the verdict: exactly one broadcast.
	fixture.manifest = decodeFirmwareManifestFixture(t, strings.Replace(firmwareManifestFixtureJSON, `"ap_version": "2.0.5"`, `"ap_version": "2.0.6"`, 1))
	if got := runCheckAndCount(); got != 1 {
		t.Fatalf("verdict change broadcasts = %d, want exactly 1", got)
	}

	// The vendor pulls the newer version again (ap_version drops to the
	// camera's current 2.0.4): the notice clears, one broadcast. The clear
	// must be driven by the fetch (the device word is fixed here); a device
	// word change rides the probe's own device-state broadcast instead.
	fixture.manifest = decodeFirmwareManifestFixture(t, strings.Replace(firmwareManifestFixtureJSON, `"ap_version": "2.0.5"`, `"ap_version": "2.0.4"`, 1))
	if got := runCheckAndCount(); got != 1 {
		t.Fatalf("clear transition broadcasts = %d, want exactly 1", got)
	}

	// A failed check keeps the last verdict: no broadcast.
	fixture.err = errorfamily.NewTransient("firmware.test", "vendor manifest unreachable")
	if got := runCheckAndCount(); got != 0 {
		t.Fatalf("failed check broadcasts = %d, want 0", got)
	}

	if _, computed := fixture.firmwareVerdict(); !computed {
		t.Error("verdict vanished after a failed check, want the last known one kept")
	}
}

func TestWebPanel_FirmwareNoticeRendersWhileAvailable(t *testing.T) {
	t.Parallel()

	daemon := newTestDaemon(t, pixy.DesiredTracking, testVideoDev, testHIDDev)
	giveFirmwareVerdict(t, daemon)
	server := newTestWebServer(t, daemon)

	// /panel serves the statusPanel fragment whose root IS #status-panel, so
	// anything in the body renders inside the morph target (morph-safe by
	// construction; the SSE transition broadcast re-morphs it live).
	body := getPanelBody(t, server)

	assertContainsAll(t, body, []string{
		"status-panel",
		"Camera firmware 2.0.4; 2.0.5 available, update with EMEET STUDIO",
		`href="https://www.emeet.ai/device_software/EMEET_STUDIO/pixy_2k/yuntai_ap.bin"`,
		"update-available",
	})
}

func TestWebPanel_FirmwareNoticeAbsentWithoutVerdict(t *testing.T) {
	t.Parallel()

	// No verdict (check off by default): the panel says nothing about
	// firmware.
	daemon := newTestDaemon(t, pixy.DesiredTracking, testVideoDev, testHIDDev)
	server := newTestWebServer(t, daemon)

	body := getPanelBody(t, server)

	if strings.Contains(body, "Camera firmware") {
		t.Error("panel renders a firmware notice without a verdict")
	}

	// A verdict whose update is not available stays silent too.
	giveFirmwareVerdict(t, daemon)
	daemon.firmwareWord = 0x2005

	body = getPanelBody(t, server)
	if strings.Contains(body, "Camera firmware") {
		t.Error("panel renders a firmware notice while no update is available")
	}
}

func TestCLIStatus_PrintsFirmwareNoticeLine(t *testing.T) {
	t.Parallel()

	without := newTestDaemon(t, pixy.DesiredPrivacy, testVideoDev, "")
	result := without.handleCommand(t.Context(), cmdStatus)
	if result.Err != nil {
		t.Fatalf("status command error: %v", result.Err)
	}

	if strings.Contains(result.Message, "Camera firmware") {
		t.Errorf("status printed a firmware notice without a verdict: %q", result.Message)
	}

	with := newTestDaemon(t, pixy.DesiredPrivacy, testVideoDev, "")
	giveFirmwareVerdict(t, with)

	result = with.handleCommand(t.Context(), cmdStatus)
	if result.Err != nil {
		t.Fatalf("status command error: %v", result.Err)
	}

	if !strings.Contains(result.Message, "\nCamera firmware 2.0.4; 2.0.5 available, update with EMEET STUDIO") {
		t.Errorf("status missing the firmware notice line: %q", result.Message)
	}
}

func TestCLIVersion_PrintsFirmwareHint(t *testing.T) {
	t.Parallel()

	without := newTestDaemon(t, pixy.DesiredPrivacy, testVideoDev, "")
	result := without.handleQueryCommand(t.Context(), []string{cmdVersion})
	if result.Err != nil {
		t.Fatalf("version command error: %v", result.Err)
	}

	if strings.Contains(result.Message, "Camera firmware") {
		t.Errorf("version printed a firmware hint without a verdict: %q", result.Message)
	}

	with := newTestDaemon(t, pixy.DesiredPrivacy, testVideoDev, "")
	giveFirmwareVerdict(t, with)

	result = with.handleQueryCommand(t.Context(), []string{cmdVersion})
	if result.Err != nil {
		t.Fatalf("version command error: %v", result.Err)
	}

	want := "emeet-pixyd " + buildVersion +
		" (Camera firmware 2.0.4; 2.0.5 available, update with EMEET STUDIO)"
	if result.Message != want {
		t.Errorf("version = %q, want %q", result.Message, want)
	}
}
