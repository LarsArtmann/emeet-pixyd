//go:build linux

package main

import (
	"context"
	"encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	errorfamily "github.com/larsartmann/go-error-family"
	"github.com/larsartmann/go-error-family/errorfamilytest"
)

// firmware2KManifestTestURL is the vendor manifest URL the checker fetches
// for the PIXY 2K (teardown 2026-12-22); the fetch tests retarget it to an
// httptest server through the firmwareHTTPClient seam.
const firmware2KManifestTestURL = "https://www.emeet.ai/device_software" +
	"/EMEET_STUDIO/pixy_2k/device_upgrade_pixy_2k.json"

// firmwareManifestFixtureJSON is the vendor's flat manifest shape (PIXY 2K,
// fetched 2026-12-22, digests made up: the real file carries uppercase hex
// MD5s and mixes snake_case keys with the camelCase outliers mcuConfig_url
// and isAllowAllVersionUpgradeOnly).
const firmwareManifestFixtureJSON = `{
	"ap_version": "2.0.5",
	"ap_url": "https://www.emeet.ai/device_software/EMEET_STUDIO/pixy_2k/yuntai_ap.bin",
	"ap_md5": "A1B2C3D4E5F60718293A4B5C6D7E8F90",
	"ap_version_not_allow_upgrade": [],
	"cp_version": "2.0.5",
	"cp_url": "https://www.emeet.ai/device_software/EMEET_STUDIO/pixy_2k/yuntai_cp.bin",
	"cp_md5": "0F1E2D3C4B5A69788796A5B4C3D2E1F0",
	"cp_version_not_allow_upgrade": [],
	"res_version": "2.0.5",
	"res_url": "https://www.emeet.ai/device_software/EMEET_STUDIO/pixy_2k/yuntai_res.bin",
	"res_md5": "11223344556677889900AABBCCDDEEFF",
	"res_version_not_allow_upgrade": [],
	"mcu_version": "2.0.7",
	"mcu_url": "https://www.emeet.ai/device_software/EMEET_STUDIO/pixy_2k/project.bin",
	"mcu_md5": "F00DCAFEBABEDEADF00DCAFEBABEDEAD",
	"mcu_version_not_allow_upgrade": [],
	"fic760x_version": "1.0.0",
	"fic760x_url": "https://www.emeet.ai/device_software/EMEET_STUDIO/pixy_2k/fic760x.bin",
	"fic760x_md5": "5A5A5A5A5A5A5A5A5A5A5A5A5A5A5A5A",
	"fic760x_version_not_allow_upgrade": [],
	"config_url": "https://www.emeet.ai/device_software/EMEET_STUDIO/pixy_2k/config.json",
	"config_md5": "6B6B6B6B6B6B6B6B6B6B6B6B6B6B6B6B",
	"mcuConfig_url": "https://www.emeet.ai/device_software/EMEET_STUDIO/pixy_2k/mcu_config.json",
	"mcuConfig_md5": "7C7C7C7C7C7C7C7C7C7C7C7C7C7C7C7C",
	"windows_app_version_not_allow_upgrade": [],
	"macOS_app_version_not_allow_upgrade": [],
	"isAllowAllVersionUpgradeOnly": true,
	"device_pid": "0x0118",
	"type": "Pixy 2k"
}`

// decodeFirmwareManifestFixture builds a manifest from JSON so no test needs
// a full struct literal.
func decodeFirmwareManifestFixture(t *testing.T, body string) pixy.FirmwareManifest {
	t.Helper()

	var manifest pixy.FirmwareManifest
	if err := json.Unmarshal([]byte(body), &manifest); err != nil {
		t.Fatalf("decode firmware manifest fixture: unexpected error: %v", err)
	}

	return manifest
}

// productionFirmwareCadence is the shipped timing, spelled out for tests
// that drive the delay plumbing directly.
func productionFirmwareCadence() firmwareCadence {
	return firmwareCadence{firstFetchDelay: firmwareCheckInitialDelay, checkInterval: firmwareCheckInterval}
}

// firmwareCheckFixture mirrors updateCheckFixture for the firmware checker:
// the manifest fetch is injected, and the daemon believes it is a PIXY 2K
// whose USB bcdDevice answered the hardware-verified 0x2004.
type firmwareCheckFixture struct {
	*Daemon

	manifest pixy.FirmwareManifest
	err      error

	fetchCalls int
}

func newFirmwareCheckFixture(t *testing.T) *firmwareCheckFixture {
	t.Helper()

	fixture := &firmwareCheckFixture{}
	fixture.Daemon = newTestDaemon(t, "privacy", testVideoDev, "")
	fixture.deps.firmwareManifest = func(_ context.Context, _ pixy.Model) (pixy.FirmwareManifest, error) {
		fixture.fetchCalls++

		return fixture.manifest, fixture.err
	}

	fixture.model = pixy.Model2K
	fixture.firmwareWord = 0x2004

	return fixture
}

func (f *firmwareCheckFixture) runCheck(ctx context.Context) {
	f.checkFirmware(ctx)
}

func TestFirmwareManifestURL_PerModel(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		model   pixy.Model
		wantURL string
		wantOK  bool
	}{
		// Only the PIXY 2K has a public manifest today (teardown 2026-12-22);
		// the PIXY 4K sits behind the app-only API, Piko Dual has none.
		{model: pixy.Model2K, wantURL: firmware2KManifestTestURL, wantOK: true},
		{model: pixy.ModelOriginal, wantOK: false},
		{model: pixy.ModelPikoDual, wantOK: false},
		{model: pixy.ModelC960, wantOK: false},
		{model: "", wantOK: false},
	} {
		got, ok := firmwareManifestURL(tc.model)
		if ok != tc.wantOK {
			t.Errorf("%q: ok = %v, want %v", tc.model, ok, tc.wantOK)

			continue
		}

		if got != tc.wantURL {
			t.Errorf("%q: url = %q, want %q", tc.model, got, tc.wantURL)
		}
	}
}

func TestFirmwareDevicePID_PerModel(t *testing.T) {
	t.Parallel()

	pid, ok := firmwareDevicePID(pixy.Model2K)
	if !ok || pid != pixy.ProductID2K {
		t.Errorf("firmwareDevicePID(PIXY 2K) = (%v, %v), want (0x0118, true)", pid, ok)
	}

	if _, ok := firmwareDevicePID(pixy.ModelOriginal); ok {
		t.Error("firmwareDevicePID(PIXY 4K) reports a target, want none")
	}
}

func TestFirmwareWordToVersion(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		word uint16
		want pixy.FirmwareVersion
	}{
		// The hardware-verified word (2026-12-22, PIXY 4K).
		{word: 0x2004, want: pixy.FirmwareVersion{Major: 2, Minor: 0, Patch: 4}},
		// A word shaped like the PIXY 2K product ID decodes without nonsense.
		{word: 0x0118, want: pixy.FirmwareVersion{Major: 0, Minor: 1, Patch: 0x18}},
		{word: 0x0000, want: pixy.FirmwareVersion{}},
		{word: 0xFFFF, want: pixy.FirmwareVersion{Major: 15, Minor: 15, Patch: 255}},
	} {
		if got := pixy.FirmwareWordToVersion(tc.word); got != tc.want {
			t.Errorf("FirmwareWordToVersion(0x%04x) = %v, want %v", tc.word, got, tc.want)
		}
	}
}

func TestFirmwareVerdictFor(t *testing.T) {
	t.Parallel()

	current := pixy.FirmwareWordToVersion(0x2004)
	manifest := decodeFirmwareManifestFixture(t, firmwareManifestFixtureJSON)

	t.Run("older current against a newer manifest is available", func(t *testing.T) {
		t.Parallel()

		verdict, ok := firmwareVerdictFor(true, current, pixy.ProductID2K, &manifest)
		if !ok {
			t.Fatal("verdict = not computable, want computable")
		}

		if !verdict.UpdateAvailable {
			t.Errorf("UpdateAvailable = false for 2.0.4 vs 2.0.5, want true")
		}

		if verdict.Current != current {
			t.Errorf("Current = %v, want %v", verdict.Current, current)
		}

		if verdict.Latest.String() != "2.0.5" {
			t.Errorf("Latest = %v, want 2.0.5", verdict.Latest)
		}

		if verdict.UpdateURL != manifest.APURL {
			t.Errorf("UpdateURL = %q, want the manifest ap_url %q", verdict.UpdateURL, manifest.APURL)
		}
	})

	t.Run("equal versions are not available", func(t *testing.T) {
		t.Parallel()

		equalManifest := decodeFirmwareManifestFixture(
			t,
			strings.Replace(firmwareManifestFixtureJSON, `"2.0.5"`, `"2.0.4"`, 1),
		)

		verdict, ok := firmwareVerdictFor(true, current, pixy.ProductID2K, &equalManifest)
		if !ok {
			t.Fatal("verdict = not computable, want computable")
		}

		if verdict.UpdateAvailable {
			t.Error("UpdateAvailable = true for 2.0.4 vs 2.0.4, want false")
		}
	})

	t.Run("a newer current is never a downgrade", func(t *testing.T) {
		t.Parallel()

		newer := pixy.FirmwareVersion{Major: 2, Minor: 0, Patch: 9}

		verdict, ok := firmwareVerdictFor(true, newer, pixy.ProductID2K, &manifest)
		if !ok {
			t.Fatal("verdict = not computable, want computable")
		}

		if verdict.UpdateAvailable {
			t.Error("UpdateAvailable = true for 2.0.9 vs manifest 2.0.5, want false (no downgrade)")
		}
	})

	t.Run("a manifest for another PID is not applicable", func(t *testing.T) {
		t.Parallel()

		if _, ok := firmwareVerdictFor(true, current, pixy.ProductIDOriginal, &manifest); ok {
			t.Error("verdict computable for the PIXY 4K against a 2K manifest, want not applicable")
		}
	})

	t.Run("no manifest or no word yields no verdict", func(t *testing.T) {
		t.Parallel()

		if _, ok := firmwareVerdictFor(true, current, pixy.ProductID2K, nil); ok {
			t.Error("verdict computable without a manifest, want none")
		}

		if _, ok := firmwareVerdictFor(false, pixy.FirmwareVersion{}, pixy.ProductID2K, &manifest); ok {
			t.Error("verdict computable without a firmware word, want none")
		}
	})
}

// overrideFirmwareHTTPClient points the fetcher at server: every request is
// retargeted to the test server's URL regardless of the original host. It
// reuses the retargetTransport of the update-check tests. Overriding a
// package var is process-global state, so none of these tests run parallel.
func overrideFirmwareHTTPClient(t *testing.T, server *httptest.Server) {
	t.Helper()

	serverURL, err := url.Parse(server.URL)
	if err != nil {
		t.Fatalf("parse server URL: %v", err)
	}

	transport := &retargetTransport{base: server.Client().Transport, target: serverURL}
	previous := firmwareHTTPClient
	firmwareHTTPClient = &http.Client{Transport: transport, Timeout: firmwareFetchTimeout}

	t.Cleanup(func() { firmwareHTTPClient = previous })
}

//nolint:paralleltest // overrides the package-level firmwareHTTPClient
func TestFetchFirmwareManifest_VendorShape(t *testing.T) {
	server := newJSONServer(t, http.StatusOK, firmwareManifestFixtureJSON)
	overrideFirmwareHTTPClient(t, server)

	manifest, err := fetchFirmwareManifest(context.Background(), firmware2KManifestTestURL)
	if err != nil {
		t.Fatalf("fetchFirmwareManifest: unexpected error: %v", err)
	}

	if manifest.APVersion != "2.0.5" || manifest.APMD5 != "A1B2C3D4E5F60718293A4B5C6D7E8F90" {
		t.Errorf("manifest ap fields = (%q, %q), want 2.0.5 + the uppercase digest", manifest.APVersion, manifest.APMD5)
	}

	if manifest.DevicePID != "0x0118" || manifest.Type != "Pixy 2k" {
		t.Errorf("manifest identity = (%q, %q), want 0x0118 + Pixy 2k", manifest.DevicePID, manifest.Type)
	}
}

//nolint:paralleltest // overrides the package-level firmwareHTTPClient
func TestFetchFirmwareManifest_UnknownKeysTolerated(t *testing.T) {
	body := strings.Replace(
		firmwareManifestFixtureJSON,
		`"device_pid": "0x0118",`,
		`"device_pid": "0x0118", "future_vendor_key": {"nested": [1, 2]},`,
		1,
	)

	server := newJSONServer(t, http.StatusOK, body)
	overrideFirmwareHTTPClient(t, server)

	manifest, err := fetchFirmwareManifest(context.Background(), firmware2KManifestTestURL)
	if err != nil {
		t.Fatalf("fetchFirmwareManifest: unexpected error for an unknown key: %v", err)
	}

	if manifest.APVersion != "2.0.5" {
		t.Errorf("APVersion = %q, want 2.0.5 despite the unknown key", manifest.APVersion)
	}
}

//nolint:paralleltest // overrides the package-level firmwareHTTPClient
func TestFetchFirmwareManifest_MissingVersionRejected(t *testing.T) {
	server := newJSONServer(
		t,
		http.StatusOK,
		`{"ap_url": "https://www.emeet.ai/yuntai_ap.bin", "device_pid": "0x0118"}`,
	)
	overrideFirmwareHTTPClient(t, server)

	_, err := fetchFirmwareManifest(context.Background(), firmware2KManifestTestURL)
	if err == nil {
		t.Fatal("fetchFirmwareManifest: expected an error for a missing ap_version, got nil")
	}

	errorfamilytest.AssertFamily(t, err, errorfamily.Transient)
	errorfamilytest.AssertCode(t, err, "firmware.manifest_incomplete")
}

//nolint:paralleltest // overrides the package-level firmwareHTTPClient
func TestFetchFirmwareManifest_OversizeRejected(t *testing.T) {
	oversize := strings.Repeat("a", firmwareMaxBodyBytes+1)

	server := newJSONServer(t, http.StatusOK, oversize)
	overrideFirmwareHTTPClient(t, server)

	_, err := fetchFirmwareManifest(context.Background(), firmware2KManifestTestURL)
	if err == nil {
		t.Fatal("fetchFirmwareManifest: expected an error for an oversize body, got nil")
	}

	errorfamilytest.AssertCode(t, err, "firmware.manifest_too_large")
}

//nolint:paralleltest // overrides the package-level firmwareHTTPClient
func TestFetchFirmwareManifest_HTTP404Transient(t *testing.T) {
	server := newJSONServer(t, http.StatusNotFound, `{"message":"not found"}`)
	overrideFirmwareHTTPClient(t, server)

	_, err := fetchFirmwareManifest(context.Background(), firmware2KManifestTestURL)
	if err == nil {
		t.Fatal("fetchFirmwareManifest: expected an error for a 404, got nil")
	}

	errorfamilytest.AssertFamily(t, err, errorfamily.Transient)
	errorfamilytest.AssertCode(t, err, "firmware.http_status")
}

func TestFetchLatestFirmwareManifest_UnsupportedModelAnswersWithoutNetwork(t *testing.T) {
	t.Parallel()

	// No server, no client override: the rejection must come from the model
	// table alone, before any request is built.
	_, err := fetchLatestFirmwareManifest(context.Background(), pixy.ModelOriginal)
	if err == nil {
		t.Fatal("fetchLatestFirmwareManifest: expected a rejection without a public manifest, got nil")
	}

	errorfamilytest.AssertFamily(t, err, errorfamily.Rejection)
	errorfamilytest.AssertCode(t, err, "firmware.model_unsupported")
}

func TestProbeVideo4linux_CarriesFirmwareWord(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	createFakeVideo4linux(t, root, []fakeVideoDev{
		{name: testVideoDev0, product: pixyUeventProduct, index: "0"},
	})
	writeFakeFile(t, filepath.Join(root, testVideoDev0, "bcdDevice"), "2004")

	result, _, _, word := probeVideo4linux(root, nil)

	if want := "/dev/" + testVideoDev0; result != want {
		t.Fatalf("device = %s, want %s", result, want)
	}

	if word != 0x2004 {
		t.Errorf("firmware word = 0x%04x, want 0x2004", word)
	}

	if version := pixy.FirmwareWordToVersion(word); version.String() != "2.0.4" {
		t.Errorf("decoded version = %v, want 2.0.4", version)
	}
}

func TestProbeVideo4linux_FirmwareWordUnknownWithoutBCDDevice(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	createFakeVideo4linux(t, root, []fakeVideoDev{
		{name: testVideoDev0, product: pixyUeventProduct, index: "0"},
	})

	if _, _, _, word := probeVideo4linux(root, nil); word != 0 {
		t.Errorf("firmware word = 0x%04x, want 0 without a bcdDevice file", word)
	}
}

func TestProbeVideo4linux_FirmwareWordIgnoresGarbageAndBeyondCap(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	createFakeVideo4linux(t, root, []fakeVideoDev{
		{name: testVideoDev0, product: pixyUeventProduct, index: "0"},
	})
	writeFakeFile(t, filepath.Join(root, testVideoDev0, "bcdDevice"), "zzzz")

	if _, _, _, word := probeVideo4linux(root, nil); word != 0 {
		t.Errorf("firmware word = 0x%04x, want 0 for an unparseable bcdDevice", word)
	}

	// A bcdDevice beyond the walk cap belongs to an ancestor device (a hub);
	// the probe must never adopt it as this camera's version.
	deep := filepath.Join(root, "extra", "level")
	if err := os.MkdirAll(deep, 0o755); err != nil {
		t.Fatalf("mkdir deep tree: %v", err)
	}

	if _, _, _, word := probeVideo4linux(deep, nil); word != 0 {
		t.Errorf("firmware word = 0x%04x, want 0 for a nonexistent sysfs path", word)
	}
}

func TestProbeHidraw_CarriesFirmwareWord(t *testing.T) {
	t.Parallel()

	hidrawName := "hidraw7"
	root := t.TempDir()
	createFakeHidraw(t, root, []fakeHidrawDev{
		{
			name:    hidrawName,
			hidID:   "0003:0000328F:00000118",
			hidName: "EMEET EMEET PIXY 2K", //nolint:dupword // literal hardware-reported HID_NAME
		},
	})
	// Two levels above the hidraw node's device dir sits the USB device.
	writeFakeFile(t, filepath.Join(root, "bcdDevice"), "2004\n")

	result, model, word := probeHidraw(root, nil)

	if want := "/dev/" + hidrawName; result != want {
		t.Fatalf("device = %s, want %s", result, want)
	}

	if model != pixy.Model2K {
		t.Errorf("model = %q, want %q", model, pixy.Model2K)
	}

	if word != 0x2004 {
		t.Errorf("firmware word = 0x%04x, want 0x2004", word)
	}
}

func TestApplyProbeResultLocked_CarriesFirmwareWord(t *testing.T) {
	t.Parallel()

	d := newTestDaemon(t, "privacy", testVideoDev, testHIDDev)

	d.mu.Lock()
	d.applyProbeResultLocked(probeResult{
		VideoDev:     testVideoDev,
		HidrawDev:    testHIDDev,
		Model:        pixy.Model2K,
		FirmwareWord: 0x2004,
	})
	d.mu.Unlock()

	d.mu.RLock()
	word := d.firmwareWord
	d.mu.RUnlock()

	if word != 0x2004 {
		t.Errorf("d.firmwareWord = 0x%04x, want 0x2004 applied from the probe", word)
	}

	// A probe miss clears the observation with the rest of the presence
	// fields: a vanished device has no word.
	d.mu.Lock()
	d.applyProbeResultLocked(probeResult{})
	d.mu.Unlock()

	d.mu.RLock()
	word = d.firmwareWord
	d.mu.RUnlock()

	if word != 0 {
		t.Errorf("d.firmwareWord = 0x%04x after a probe miss, want 0", word)
	}
}

func TestFirmwareCheckStartupDelay(t *testing.T) {
	t.Parallel()

	now := time.Now()
	production := productionFirmwareCadence()

	freshCheckAge := time.Hour

	for _, tc := range []struct {
		name      string
		cadence   firmwareCadence
		lastCheck time.Time
		want      time.Duration
	}{
		{
			name:      "fresh check defers to the rest of the interval",
			cadence:   production,
			lastCheck: now.Add(-freshCheckAge),
			want:      firmwareCheckInterval - freshCheckAge,
		},
		{
			name:      "stale check keeps the initial delay",
			cadence:   production,
			lastCheck: now.Add(-25 * time.Hour),
			want:      firmwareCheckInitialDelay,
		},
		{name: "just completed waits the full interval", cadence: production, lastCheck: now, want: firmwareCheckInterval},
		{
			name:      "zero time keeps the initial delay",
			cadence:   production,
			lastCheck: time.Time{},
			want:      firmwareCheckInitialDelay,
		},
	} {
		if got := firmwareCheckStartupDelay(tc.lastCheck, now, tc.cadence); got != tc.want {
			t.Errorf("%s: firmwareCheckStartupDelay = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestFirmwareCheckState_RoundTrip(t *testing.T) {
	t.Parallel()

	manifest := decodeFirmwareManifestFixture(t, firmwareManifestFixtureJSON)
	base := time.Now().Truncate(time.Second)

	writer := newFirmwareCheckFixture(t)
	writer.firmwares.set(&manifest)
	writer.persistFirmwareCheck(base)

	record, err := writer.readFirmwareCheckState()
	if err != nil {
		t.Fatalf("readFirmwareCheckState: unexpected error: %v", err)
	}

	if record.SchemaVersion != firmwareCheckStateVersion {
		t.Errorf("schema version = %d, want %d", record.SchemaVersion, firmwareCheckStateVersion)
	}

	if !record.CheckedAt.Equal(base.UTC()) {
		t.Errorf("checked at = %v, want %v", record.CheckedAt, base.UTC())
	}

	if record.Manifest == nil || record.Manifest.APVersion != "2.0.5" {
		t.Errorf("recorded manifest = %+v, want the 2.0.5 manifest", record.Manifest)
	}

	reader := newFirmwareCheckFixture(t)
	reader.config.StateDir = writer.config.StateDir

	delay := reader.adoptPersistedFirmwareCheck(
		context.Background(),
		base.Add(2*time.Hour),
		productionFirmwareCadence(),
	)
	if want := firmwareCheckInterval - 2*time.Hour; delay != want {
		t.Errorf("first-fetch delay = %v, want %v", delay, want)
	}

	adopted := reader.firmwares.get()
	if adopted == nil || adopted.APVersion != "2.0.5" {
		t.Fatalf("adopted manifest = %+v, want the persisted 2.0.5 manifest", adopted)
	}

	// The adopted manifest recomputes the verdict against the live device
	// word: the reader believes 0x2004 (2.0.4), so an update is available.
	verdict, ok := reader.firmwareVerdict()
	if !ok {
		t.Fatal("adopted verdict = not computable, want computable")
	}

	if !verdict.UpdateAvailable || verdict.Latest.String() != "2.0.5" || verdict.UpdateURL != manifest.APURL {
		t.Errorf("adopted verdict = %+v, want available 2.0.5 with the ap_url", verdict)
	}
}

func TestAdoptPersistedFirmwareCheck_MissingFileFallsBack(t *testing.T) {
	t.Parallel()

	fixture := newFirmwareCheckFixture(t)

	got := fixture.adoptPersistedFirmwareCheck(context.Background(), time.Now(), productionFirmwareCadence())
	if got != firmwareCheckInitialDelay {
		t.Errorf("first-fetch delay = %v, want the plain initial delay without a persisted file", got)
	}

	if fixture.firmwares.get() != nil {
		t.Errorf("manifest = %+v, want nil without a persisted file", fixture.firmwares.get())
	}
}

func TestAdoptPersistedFirmwareCheck_UnusableFileIgnored(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		content string
	}{
		{name: "corrupt json", content: "not-json"},
		{name: "foreign schema version", content: `{"v":99,"checkedAt":"2026-01-01T00:00:00Z"}`},
		{name: "missing check time", content: `{"v":1}`},
		{name: "wrong shape entirely", content: `{"lastCheck":"2026-01-01T00:00:00Z","update":{"version":"v0.6.0"}}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			fixture := newFirmwareCheckFixture(t)

			if err := os.WriteFile(
				fixture.firmwareCheckStatePath(),
				[]byte(tc.content),
				pixy.PermissionStateFile,
			); err != nil {
				t.Fatalf("write firmware-check state: unexpected error: %v", err)
			}

			delay := fixture.adoptPersistedFirmwareCheck(context.Background(), time.Now(), productionFirmwareCadence())
			if delay != firmwareCheckInitialDelay {
				t.Errorf("first-fetch delay = %v, want the plain initial delay for %s", delay, tc.name)
			}

			if fixture.firmwares.get() != nil {
				t.Errorf("manifest = %+v, want nil for %s", fixture.firmwares.get(), tc.name)
			}
		})
	}
}

func TestRunFirmwareChecker_DisabledNeverRunsOrWrites(t *testing.T) {
	t.Parallel()

	disabled := newFirmwareCheckFixture(t)
	disabled.config.FirmwareCheck = false
	disabled.manifest = decodeFirmwareManifestFixture(t, firmwareManifestFixtureJSON)

	disabled.runFirmwareChecker(context.Background())

	if disabled.fetchCalls != 0 {
		t.Errorf("manifest fetches = %d, want 0 while disabled", disabled.fetchCalls)
	}

	assertFirmwareCheckStateAbsent(t, disabled.Daemon)
}

func assertFirmwareCheckStateAbsent(t *testing.T, d *Daemon) {
	t.Helper()

	if _, err := os.Stat(d.firmwareCheckStatePath()); !os.IsNotExist(err) {
		t.Errorf("firmware-check state %s = %v, want the file untouched (absent)", d.firmwareCheckStatePath(), err)
	}
}

func TestRunFirmwareChecker_MissingWordOrUnsupportedModelSkipsFetch(t *testing.T) {
	t.Parallel()

	t.Run("no firmware word", func(t *testing.T) {
		t.Parallel()

		fixture := newFirmwareCheckFixture(t)
		fixture.firmwareWord = 0

		fixture.runCheck(context.Background())

		if fixture.fetchCalls != 0 {
			t.Errorf("manifest fetches = %d, want 0 without a firmware word", fixture.fetchCalls)
		}

		assertFirmwareCheckStateAbsent(t, fixture.Daemon)
	})

	t.Run("model without a public manifest", func(t *testing.T) {
		t.Parallel()

		fixture := newFirmwareCheckFixture(t)
		fixture.model = pixy.ModelOriginal
		fixture.firmwareWord = 0x2004

		fixture.runCheck(context.Background())

		if fixture.fetchCalls != 0 {
			t.Errorf("manifest fetches = %d, want 0 for the PIXY 4K (no public manifest)", fixture.fetchCalls)
		}

		assertFirmwareCheckStateAbsent(t, fixture.Daemon)
	})
}

//nolint:paralleltest // overrides the injected cadence before the loop starts
func TestRunFirmwareChecker_FetchesOnceAfterInjectedDelay(t *testing.T) {
	fixture := newFirmwareCheckFixture(t)
	fixture.config.FirmwareCheck = true
	fixture.manifest = decodeFirmwareManifestFixture(t, firmwareManifestFixtureJSON)

	fixture.firmwares.cadence = firmwareCadence{
		firstFetchDelay: cadenceProbeFirstDelay,
		checkInterval:   cadenceProbeFarOut,
	}

	var fetchedAt atomic.Int64

	fixture.deps.firmwareManifest = func(context.Context, pixy.Model) (pixy.FirmwareManifest, error) {
		fixture.fetchCalls++

		fetchedAt.Store(time.Now().UnixNano())

		return fixture.manifest, fixture.err
	}

	started := time.Now()

	ctx, cancel := context.WithTimeout(context.Background(), probeWindowDelay)
	defer cancel()

	fixture.runFirmwareChecker(ctx)

	if fixture.fetchCalls != 1 {
		t.Fatalf("manifest fetches = %d, want exactly 1 inside the probe window", fixture.fetchCalls)
	}

	// The first wait is jittered like every cadence wait, so the earliest
	// legal fetch sits at the low jitter bound of the injected delay.
	lowBound := cadenceProbeFirstDelay + time.Duration(float64(cadenceProbeFirstDelay)*updateJitterFractionLow)
	notBefore := started.Add(lowBound - jitterBoundSlack)

	if time.Unix(0, fetchedAt.Load()).Before(notBefore) {
		t.Errorf("fetched at %v, want no fetch before the injected delay %v", time.Unix(0, fetchedAt.Load()), notBefore)
	}

	verdict, ok := fixture.firmwareVerdict()
	if !ok || !verdict.UpdateAvailable {
		t.Errorf("verdict = (%+v, %v), want available after the check", verdict, ok)
	}

	if _, err := os.Stat(fixture.firmwareCheckStatePath()); err != nil {
		t.Errorf("firmware-check state = %v, want the verdict persisted after a completed check", err)
	}
}

//nolint:paralleltest // global metrics registry
func TestFirmwareMetrics_CheckOutcomeDrivesGauges(t *testing.T) {
	registerMetrics()

	recordFirmwareMetrics(context.Background(), false, 0)
	requireGaugeValue(t, "emeet_pixyd_firmware_available", 0)
	requireGaugeValue(t, "emeet_pixyd_firmware_last_check_timestamp_seconds", 0)

	fixture := newFirmwareCheckFixture(t)
	fixture.manifest = decodeFirmwareManifestFixture(t, firmwareManifestFixtureJSON)

	fixture.runCheck(context.Background())

	requireGaugeValue(t, "emeet_pixyd_firmware_available", 1)

	found := gaugeValue(t, "emeet_pixyd_firmware_last_check_timestamp_seconds")
	if found <= 0 {
		t.Errorf("firmware_last_check_timestamp_seconds = %v, want a timestamp after a completed check", found)
	}

	// Equal versions clear the availability gauge while the timestamp keeps
	// advancing.
	currentManifest := decodeFirmwareManifestFixture(
		t,
		strings.Replace(firmwareManifestFixtureJSON, `"2.0.5"`, `"2.0.4"`, 1),
	)
	fixture.manifest = currentManifest

	fixture.runCheck(context.Background())

	requireGaugeValue(t, "emeet_pixyd_firmware_available", 0)

	cleared := gaugeValue(t, "emeet_pixyd_firmware_last_check_timestamp_seconds")
	if cleared <= found {
		t.Errorf(
			"firmware_last_check_timestamp_seconds = %v, want it to advance past %v on the cleared verdict",
			cleared,
			found,
		)
	}
}
