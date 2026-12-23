//go:build linux

package main

import (
	"testing"

	errorfamily "github.com/larsartmann/go-error-family"
)

// broadcastObservingFixture wraps an updateCheckFixture with a subscriber that
// survives across checks so broadcasts can be counted per check.
type broadcastObservingFixture struct {
	*updateCheckFixture

	notifications <-chan struct{}
}

func newBroadcastObservingFixture(t *testing.T, current string) *broadcastObservingFixture {
	t.Helper()

	fixture := &broadcastObservingFixture{updateCheckFixture: newUpdateCheckFixture(t, current)}
	fixture.notifications = fixture.broadcaster.Subscribe()

	t.Cleanup(func() { fixture.broadcaster.Unsubscribe(fixture.notifications) })

	return fixture
}

func (f *broadcastObservingFixture) runCheckAndCount() int {
	f.runCheck()

	count := 0

drain:
	for {
		select {
		case <-f.notifications:
			count++
		default:
			break drain
		}
	}

	return count
}

func TestCheckForUpdate_BroadcastsOnlyOnVerdictTransition(t *testing.T) {
	t.Parallel()

	fixture := newBroadcastObservingFixture(t, "v0.5.0")
	fixture.release = githubRelease{TagName: "v0.6.0", HTMLURL: "https://example.com/v0.6.0"}

	if got := fixture.runCheckAndCount(); got != 1 {
		t.Fatalf("first verdict broadcasts = %d, want exactly 1", got)
	}

	if got := fixture.runCheckAndCount(); got != 0 {
		t.Fatalf("re-check with the same verdict broadcasts = %d, want 0", got)
	}

	fixture.release = githubRelease{TagName: "v0.7.0", HTMLURL: "https://example.com/v0.7.0"}

	if got := fixture.runCheckAndCount(); got != 1 {
		t.Fatalf("verdict change broadcasts = %d, want exactly 1", got)
	}

	fixture.err = errorfamily.NewTransient("update.fetch", "network down")

	if got := fixture.runCheckAndCount(); got != 0 {
		t.Fatalf("failed check broadcasts = %d, want 0", got)
	}

	update := fixture.snapshot().Update
	if update == nil || update.Version != "v0.7.0" {
		t.Errorf("Update after failed check = %+v, want the last known v0.7.0 kept", update)
	}
}

func TestCheckForUpdate_BroadcastsClearTransition(t *testing.T) {
	t.Parallel()

	fixture := newBroadcastObservingFixture(t, "v0.6.0")
	fixture.release = githubRelease{TagName: "v0.6.0", HTMLURL: "https://example.com/v0.6.0"}
	fixture.updates.set(&UpdateInfo{Version: "v0.5.9", URL: "stale"})

	if got := fixture.runCheckAndCount(); got != 1 {
		t.Fatalf("verdict clearing to no-update broadcasts = %d, want exactly 1", got)
	}

	if got := fixture.runCheckAndCount(); got != 0 {
		t.Fatalf("re-check with the same no-update verdict broadcasts = %d, want 0", got)
	}
}
