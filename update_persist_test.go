//go:build linux

package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
)

const (
	freshCheckAge    = time.Hour
	staleCheckAge    = 25 * time.Hour
	probeWindowDelay = 250 * time.Millisecond
	readOnlyDirPerm  = 0o500
	testBuildVersion = "v0.5.0"
)

func overrideBuildVersion(t *testing.T) {
	t.Helper()

	previous := buildVersion
	buildVersion = testBuildVersion

	t.Cleanup(func() { buildVersion = previous })
}

func assertUpdateCheckStateAbsent(t *testing.T, d *Daemon) {
	t.Helper()

	if _, err := os.Stat(d.updateCheckStatePath()); !os.IsNotExist(err) {
		t.Errorf("update-check state %s = %v, want the file untouched (absent)", d.updateCheckStatePath(), err)
	}
}

func TestUpdateCheckStartupDelay(t *testing.T) {
	t.Parallel()

	now := time.Now()

	for _, tc := range []struct {
		name      string
		lastCheck time.Time
		want      time.Duration
	}{
		{name: "fresh check defers to the rest of the interval", lastCheck: now.Add(-freshCheckAge), want: updateCheckInterval - freshCheckAge},
		{name: "stale check keeps the initial delay", lastCheck: now.Add(-staleCheckAge), want: updateCheckInitialDelay},
		{name: "exactly one interval old keeps the initial delay", lastCheck: now.Add(-updateCheckInterval), want: updateCheckInitialDelay},
		{name: "just completed waits the full interval", lastCheck: now, want: updateCheckInterval},
		{name: "future check is clamped to the full interval", lastCheck: now.Add(freshCheckAge), want: updateCheckInterval},
		{name: "zero time keeps the initial delay", lastCheck: time.Time{}, want: updateCheckInitialDelay},
	} {
		if got := updateCheckStartupDelay(tc.lastCheck, now); got != tc.want {
			t.Errorf("%s: updateCheckStartupDelay = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestUpdateCheckState_RoundTrip(t *testing.T) {
	t.Parallel()

	base := time.Now().Truncate(time.Second)

	writer := newTestDaemon(t, "privacy", "", "")
	writer.updates.set(&UpdateInfo{Version: "v0.6.0", URL: "https://example.com/rel"})
	writer.persistUpdateCheck(base)

	reader := newTestDaemon(t, "privacy", "", "")
	reader.config.StateDir = writer.config.StateDir

	delay := reader.adoptPersistedUpdateCheck(context.Background(), base.Add(2*freshCheckAge))

	if want := updateCheckInterval - 2*freshCheckAge; delay != want {
		t.Errorf("first-fetch delay = %v, want %v", delay, want)
	}

	got := reader.updates.get()
	if got == nil || got.Version != "v0.6.0" || got.URL != "https://example.com/rel" {
		t.Errorf("adopted verdict = %+v, want v0.6.0 + example URL", got)
	}

	record, err := reader.readUpdateCheckState()
	if err != nil {
		t.Fatalf("readUpdateCheckState: unexpected error: %v", err)
	}

	if record.SchemaVersion != updateCheckStateVersion {
		t.Errorf("schema version = %d, want %d", record.SchemaVersion, updateCheckStateVersion)
	}

	if !record.LastCheck.Equal(base.UTC()) {
		t.Errorf("last check = %v, want %v", record.LastCheck, base.UTC())
	}

	if record.Update == nil || record.Update.Version != "v0.6.0" || record.Update.URL != "https://example.com/rel" {
		t.Errorf("recorded verdict = %+v, want v0.6.0 + example URL", record.Update)
	}
}

func TestAdoptPersistedUpdateCheck_MissingFileFallsBack(t *testing.T) {
	t.Parallel()

	fixture := newUpdateCheckFixture(t, "v0.5.0")
	ctx := context.Background()

	if got := fixture.adoptPersistedUpdateCheck(ctx, time.Now()); got != updateCheckInitialDelay {
		t.Errorf("first-fetch delay = %v, want the plain initial delay without a persisted file", got)
	}

	if got := fixture.updates.get(); got != nil {
		t.Errorf("Update = %+v, want nil without a persisted file", got)
	}
}

func TestAdoptPersistedUpdateCheck_UnusableFileFallsBack(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		content string
	}{
		{name: "corrupt json", content: "not-json"},
		{name: "foreign schema version", content: `{"v":99,"lastCheck":"2026-01-01T00:00:00Z"}`},
		{name: "missing last check", content: `{"v":1}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			fixture := newUpdateCheckFixture(t, "v0.5.0")
			path := fixture.updateCheckStatePath()

			if err := os.WriteFile(path, []byte(tc.content), pixy.PermissionStateFile); err != nil {
				t.Fatalf("write update-check state: unexpected error: %v", err)
			}

			delay := fixture.adoptPersistedUpdateCheck(context.Background(), time.Now())

			if delay != updateCheckInitialDelay {
				t.Errorf("first-fetch delay = %v, want the plain initial delay for %s", delay, tc.name)
			}

			if got := fixture.snapshot().Update; got != nil {
				t.Errorf("Update = %+v, want nil for %s", got, tc.name)
			}
		})
	}
}

func TestPersistUpdateCheck_UnwritableStateDirDoesNotBreakTheCheck(t *testing.T) {
	t.Parallel()

	if os.Getuid() == 0 {
		t.Skip("root bypasses directory permissions")
	}

	fixture := newUpdateCheckFixture(t, "v0.5.0")

	readOnly := filepath.Join(t.TempDir(), "read-only")
	if err := os.MkdirAll(readOnly, readOnlyDirPerm); err != nil {
		t.Fatalf("create read-only dir: unexpected error: %v", err)
	}

	fixture.config.StateDir = readOnly
	fixture.release = githubRelease{TagName: "v0.6.0", HTMLURL: "https://example.com/rel"}

	fixture.runCheck()

	if fixture.releaseCalls != 1 {
		t.Errorf("release feed calls = %d, want 1 despite the unwritable state dir", fixture.releaseCalls)
	}

	update := fixture.snapshot().Update
	if update == nil || update.Version != "v0.6.0" {
		t.Errorf("Update = %+v, want the fetched verdict despite the unwritable state dir", update)
	}

	assertUpdateCheckStateAbsent(t, fixture.Daemon)
}

func TestUpdateCheckState_DevBuildAndDisabledCheckLeaveFileUntouched(t *testing.T) {
	t.Parallel()

	dev := newUpdateCheckFixture(t, "dev")
	dev.config.UpdateCheck = true

	ctx, cancel := context.WithTimeout(context.Background(), probeWindowDelay)
	defer cancel()

	dev.runUpdateChecker(ctx)

	if dev.releaseCalls != 0 {
		t.Errorf("release feed calls = %d, want 0 for a dev build", dev.releaseCalls)
	}

	assertUpdateCheckStateAbsent(t, dev.Daemon)

	disabled := newUpdateCheckFixture(t, "v0.5.0")
	disabled.config.UpdateCheck = false
	disabled.runUpdateChecker(context.Background())

	assertUpdateCheckStateAbsent(t, disabled.Daemon)
}

//nolint:paralleltest // overrides the package-level buildVersion
func TestRunUpdateChecker_RecentPersistedCheckDefersFirstFetch(t *testing.T) {
	fixture := newUpdateCheckFixture(t, "v0.5.0")
	overrideBuildVersion(t)

	fixture.updates.set(&UpdateInfo{Version: "v0.6.0", URL: "https://example.com/rel"})
	fixture.persistUpdateCheck(time.Now().Add(-freshCheckAge))

	ctx, cancel := context.WithTimeout(context.Background(), probeWindowDelay)
	defer cancel()

	fixture.runUpdateChecker(ctx)

	if fixture.releaseCalls != 0 {
		t.Errorf(
			"release feed calls = %d, want 0 while a fresh persisted check defers the first fetch",
			fixture.releaseCalls,
		)
	}

	update := fixture.snapshot().Update
	if update == nil || update.Version != "v0.6.0" {
		t.Errorf("Update = %+v, want the persisted v0.6.0 adopted at once", update)
	}
}

//nolint:paralleltest // overrides the package-level buildVersion
func TestRunUpdateChecker_StalePersistedCheckKeepsInitialDelay(t *testing.T) {
	fixture := newUpdateCheckFixture(t, "v0.5.0")
	overrideBuildVersion(t)

	fixture.updates.set(&UpdateInfo{Version: "v0.6.0", URL: "https://example.com/rel"})
	fixture.persistUpdateCheck(time.Now().Add(-staleCheckAge))

	delay := fixture.updateCheckFirstFetchDelay(context.Background())

	if delay != updateCheckInitialDelay {
		t.Errorf("first-fetch delay = %v, want the plain initial delay for a stale check", delay)
	}

	ctx, cancel := context.WithTimeout(context.Background(), probeWindowDelay)
	defer cancel()

	fixture.runUpdateChecker(ctx)

	if fixture.releaseCalls != 0 {
		t.Errorf("release feed calls = %d, want 0 within the probe window", fixture.releaseCalls)
	}

	update := fixture.snapshot().Update
	if update == nil || update.Version != "v0.6.0" {
		t.Errorf("Update = %+v, want the stale v0.6.0 still adopted", update)
	}
}
