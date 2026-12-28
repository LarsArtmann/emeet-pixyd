//go:build linux

package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	errorfamily "github.com/larsartmann/go-error-family"
	"github.com/larsartmann/go-error-family/errorfamilytest"
)

const (
	// retryWaitProbeHorizon keeps the polite direction of the loop test
	// inside the usual 250 ms probe window: a pending not-before this far
	// out must block every fetch within the window.
	retryWaitProbeHorizon = 10 * time.Second

	// retryWaitProbeShort sits inside the probe window so the loop reaches
	// the fetch once the not-before has passed.
	retryWaitProbeShort = probeWindowDelay / 2

	// cadenceProbeFirstDelay sits mid-probe-window so the first fetch lands
	// inside it; a loop still on the production 30s delay would fetch never.
	cadenceProbeFirstDelay = probeWindowDelay / 2

	// cadenceProbeInterval jitters to [135ms, 180ms], so exactly one
	// follow-up fetch fits into the 250 ms probe window.
	cadenceProbeInterval = 150 * time.Millisecond

	// cadenceProbeFarOut pushes a cadence wait beyond the probe window so a
	// test that wants an exact fetch count gets it.
	cadenceProbeFarOut = time.Hour

	// firstFetchResidue leaves a ~100 ms first wait after adopting the
	// persisted check, close enough for the probe window to reach it when
	// the not-before clamp is missing.
	firstFetchResidue = 100 * time.Millisecond

	// retryAfterClockSlack bounds the clock drift between the fetch's
	// time.Now and the assertion's under host load (the client timeout is
	// the worst case the fetch itself can add).
	retryAfterClockSlack = updateFetchTimeout

	// jitterBoundSlack absorbs duration rounding at the exact jitter
	// bounds; the factor itself is percent-scale.
	jitterBoundSlack = time.Millisecond

	// jitterDrawCount keeps the bounds test quick while covering the range.
	jitterDrawCount = 200
)

// newRateLimitServer answers every request with the given status and an
// optional Retry-After header (an empty string means the header is absent).
func newRateLimitServer(t *testing.T, status int, retryAfter string) *httptest.Server {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if retryAfter != "" {
			w.Header().Set("Retry-After", retryAfter)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{"message":"rate limited"}`))
	}))
	t.Cleanup(server.Close)

	return server
}

// assertNotBeforeNear accepts a not-before within the clock slack of want.
func assertNotBeforeNear(t *testing.T, got, want time.Time) {
	t.Helper()

	if diff := got.Sub(want); diff < -retryAfterClockSlack || diff > retryAfterClockSlack {
		t.Errorf("not-before = %v, want near %v (slack %v)", got, want, retryAfterClockSlack)
	}
}

func TestUpdateRetryAfterParsing(t *testing.T) {
	t.Parallel()

	now := time.Now()

	for _, tc := range []struct {
		name  string
		value string
		want  time.Time
		ok    bool
	}{
		{name: "delta seconds", value: "3600", want: now.Add(time.Hour), ok: true},
		{
			name:  "far-future delta caps at the maximum (30 days)",
			value: "2592000",
			want:  now.Add(updateRetryAfterMaxWait),
			ok:    true,
		},
		{name: "zero delta imposes no wait", value: "0", want: now, ok: true},
		{name: "negative delta is unparseable", value: "-5", ok: false},
		{name: "absent is unparseable", value: "", ok: false},
		{name: "garbage is unparseable", value: "pretty soon", ok: false},
		{
			name:  "http date",
			value: now.Add(2 * time.Hour).UTC().Truncate(time.Second).Format(http.TimeFormat),
			want:  now.Add(2 * time.Hour).UTC().Truncate(time.Second),
			ok:    true,
		},
		{
			name:  "past http date parses and imposes no wait",
			value: "Mon, 02 Jan 2006 15:04:05 GMT",
			want:  time.Date(2006, time.January, 2, 15, 4, 5, 0, time.UTC),
			ok:    true,
		},
	} {
		got, ok := parseRetryAfter(tc.value, now)
		if ok != tc.ok {
			t.Errorf("%s: parseRetryAfter(%q) ok = %v, want %v", tc.name, tc.value, ok, tc.ok)

			continue
		}

		if ok && !got.Equal(tc.want) {
			t.Errorf("%s: parseRetryAfter(%q) = %v, want %v", tc.name, tc.value, got, tc.want)
		}
	}
}

//nolint:paralleltest // overrides the package-level updateHTTPClient
func TestUpdateRetryAfter_DeltaSecondsHonored(t *testing.T) {
	server := newRateLimitServer(t, http.StatusTooManyRequests, "7200")
	overrideUpdateHTTPClient(t, server)

	fetchStart := time.Now()

	_, err := fetchLatestReleaseFeed(context.Background())
	if err == nil {
		t.Fatal("fetchLatestReleaseFeed: expected error for 429, got nil")
	}

	limited, ok := errors.AsType[updateRateLimitedError](err)
	if !ok {
		t.Fatalf("error = %v, want it to carry the Retry-After not-before", err)
	}

	errorfamilytest.AssertFamily(t, err, errorfamily.Transient)
	errorfamilytest.AssertCode(t, err, "update.http_status")

	want := fetchStart.Add(2 * time.Hour)

	assertNotBeforeNear(t, limited.notBefore, want)
}

//nolint:paralleltest // overrides the package-level updateHTTPClient
func TestUpdateRetryAfter_HTTPDateHonored(t *testing.T) {
	when := time.Now().Add(2 * time.Hour).UTC().Truncate(time.Second)
	server := newRateLimitServer(t, http.StatusForbidden, when.Format(http.TimeFormat))
	overrideUpdateHTTPClient(t, server)

	_, err := fetchLatestReleaseFeed(context.Background())
	if err == nil {
		t.Fatal("fetchLatestReleaseFeed: expected error for 403, got nil")
	}

	limited, ok := errors.AsType[updateRateLimitedError](err)
	if !ok {
		t.Fatalf("error = %v, want it to carry the Retry-After not-before", err)
	}

	if diff := limited.notBefore.Sub(when); diff < -retryAfterClockSlack || diff > retryAfterClockSlack {
		t.Errorf("not-before = %v, want the HTTP-date %v", limited.notBefore, when)
	}
}

//nolint:paralleltest // overrides the package-level updateHTTPClient
func TestUpdateRetryAfter_MissingHeaderFallsBackToDefault(t *testing.T) {
	for _, status := range []int{http.StatusForbidden, http.StatusTooManyRequests} {
		server := newRateLimitServer(t, status, "")
		overrideUpdateHTTPClient(t, server)

		fetchStart := time.Now()

		_, err := fetchLatestReleaseFeed(context.Background())
		if err == nil {
			t.Fatalf("fetchLatestReleaseFeed status %d: expected error, got nil", status)
		}

		limited, ok := errors.AsType[updateRateLimitedError](err)
		if !ok {
			t.Fatalf("status %d: error = %v, want the default-backoff not-before", status, err)
		}

		want := fetchStart.Add(updateRateLimitDefaultBackoff)

		assertNotBeforeNear(t, limited.notBefore, want)
	}
}

func TestUpdateRetryAfter_SecondShorterWaitNeverShortensPending(t *testing.T) {
	t.Parallel()

	fixture := newUpdateCheckFixture(t, "v0.5.0")
	fixture.updates.set(&UpdateInfo{Version: "v0.5.9", URL: "known"})

	rateLimited := errorfamily.NewTransient("update.http_status", "GET answered 429")

	long := newUpdateRateLimitedError("7200", rateLimited, time.Now())
	fixture.err = long
	fixture.runCheck()

	short := newUpdateRateLimitedError("60", rateLimited, time.Now())
	fixture.err = short
	fixture.runCheck()

	delay := fixture.updates.retryDelayFrom(time.Now())
	if delay <= time.Hour {
		t.Errorf("pending retry delay = %v, want the longer ~2h wait kept over the shorter ~1min one", delay)
	}

	update := fixture.snapshot().Update
	if update == nil || update.Version != "v0.5.9" {
		t.Errorf("Update = %+v, want the last known verdict kept while the wait is pending", update)
	}
}

func TestUpdateJitter_StaysInsideConstantBounds(t *testing.T) {
	t.Parallel()

	for _, base := range []time.Duration{updateCheckInitialDelay, time.Minute, updateCheckInterval} {
		low := base + time.Duration(float64(base)*updateJitterFractionLow)
		high := base + time.Duration(float64(base)*updateJitterFractionHigh)

		for range jitterDrawCount {
			got := jitterUpdateWait(base)

			if got < low-jitterBoundSlack || got > high+jitterBoundSlack {
				t.Fatalf("jitterUpdateWait(%v) = %v, want inside [%v, %v]", base, got, low, high)
			}
		}
	}
}

func TestUpdateLoopWait(t *testing.T) {
	t.Parallel()

	t.Run("pending not-before replaces the cadence wait", func(t *testing.T) {
		t.Parallel()

		fixture := newUpdateCheckFixture(t, "v0.5.0")
		fixture.updates.deferFetch(time.Now().Add(retryWaitProbeHorizon))

		got := fixture.updateLoopWait(updateCheckInitialDelay, time.Now())

		if got <= retryWaitProbeHorizon-time.Second || got > retryWaitProbeHorizon {
			t.Errorf("updateLoopWait = %v, want the pending not-before (~%v)", got, retryWaitProbeHorizon)
		}
	})

	t.Run("expired not-before falls back to the jittered cadence", func(t *testing.T) {
		t.Parallel()

		fixture := newUpdateCheckFixture(t, "v0.5.0")
		fixture.updates.deferFetch(time.Now().Add(-time.Minute))

		got := fixture.updateLoopWait(updateCheckInitialDelay, time.Now())

		low := updateCheckInitialDelay + time.Duration(float64(updateCheckInitialDelay)*updateJitterFractionLow)
		high := updateCheckInitialDelay + time.Duration(float64(updateCheckInitialDelay)*updateJitterFractionHigh)

		if got < low-jitterBoundSlack || got > high+jitterBoundSlack {
			t.Errorf("updateLoopWait = %v, want the jittered initial delay inside [%v, %v]", got, low, high)
		}
	})
}

//nolint:paralleltest // overrides the package-level updateHTTPClient and buildVersion
func TestRunUpdateChecker_DoesNotFetchBeforeRetryAfter(t *testing.T) {
	var requests atomic.Int64

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"tag_name":"v0.6.0","html_url":"https://example.com/v0.6.0"}`))
	}))
	t.Cleanup(server.Close)

	overrideUpdateHTTPClient(t, server)

	daemon := newTestDaemon(t, "privacy", testVideoDev, "")
	overrideBuildVersion(t)

	daemon.config.UpdateCheck = true

	// The verdict is set BEFORE persisting so the adoption at loop start
	// re-adopts it instead of the zero record, and the pending not-before
	// must then push the ~100 ms first wait beyond the probe window.
	daemon.updates.set(&UpdateInfo{Version: "v0.6.0", URL: "known"})
	daemon.persistUpdateCheck(time.Now().Add(-(updateCheckInterval - firstFetchResidue)))
	daemon.updates.deferFetch(time.Now().Add(retryWaitProbeHorizon))

	ctx, cancel := context.WithTimeout(context.Background(), probeWindowDelay)
	defer cancel()

	daemon.runUpdateChecker(ctx)

	if requests.Load() != 0 {
		t.Errorf("feed requests = %d, want 0 while the Retry-After not-before is pending", requests.Load())
	}

	if got := daemon.snapshot().Update; got == nil || got.Version != "v0.6.0" {
		t.Errorf("Update = %+v, want the last known verdict kept while waiting", got)
	}
}

//nolint:paralleltest // overrides the package-level buildVersion
func TestRunUpdateChecker_FetchesOnceRetryAfterElapses(t *testing.T) {
	fixture := newUpdateCheckFixture(t, "v0.5.0")
	overrideBuildVersion(t)

	fixture.config.UpdateCheck = true

	// A one-millisecond injected first delay makes the proof sharp: without
	// the pending not-before the loop would fetch at once, well before the
	// not-before.
	fixture.updates.cadence = updateCadence{
		firstFetchDelay: time.Millisecond,
		checkInterval:   cadenceProbeFarOut,
	}

	var fetchedAt atomic.Int64

	fixture.deps.latestRelease = func(context.Context) (githubRelease, error) {
		fixture.releaseCalls++

		fetchedAt.Store(time.Now().UnixNano())

		return fixture.release, fixture.err
	}

	notBefore := time.Now().Add(retryWaitProbeShort)
	fixture.updates.deferFetch(notBefore)

	ctx, cancel := context.WithTimeout(context.Background(), probeWindowDelay)
	defer cancel()

	fixture.runUpdateChecker(ctx)

	if fixture.releaseCalls != 1 {
		t.Fatalf("release feed calls = %d, want exactly 1 once the not-before elapsed", fixture.releaseCalls)
	}

	if time.Unix(0, fetchedAt.Load()).Before(notBefore) {
		t.Errorf("fetched at %v, want no fetch before the not-before %v", time.Unix(0, fetchedAt.Load()), notBefore)
	}
}

//nolint:paralleltest // overrides the package-level buildVersion
func TestRunUpdateChecker_FirstFetchAfterInjectedDelay(t *testing.T) {
	fixture := newUpdateCheckFixture(t, "v0.5.0")
	overrideBuildVersion(t)

	fixture.config.UpdateCheck = true
	fixture.updates.cadence = updateCadence{
		firstFetchDelay: cadenceProbeFirstDelay,
		checkInterval:   cadenceProbeFarOut,
	}

	var fetchedAt atomic.Int64

	fixture.deps.latestRelease = func(context.Context) (githubRelease, error) {
		fixture.releaseCalls++

		fetchedAt.Store(time.Now().UnixNano())

		return fixture.release, fixture.err
	}

	started := time.Now()

	ctx, cancel := context.WithTimeout(context.Background(), probeWindowDelay)
	defer cancel()

	fixture.runUpdateChecker(ctx)

	if fixture.releaseCalls != 1 {
		t.Fatalf("release feed calls = %d, want exactly 1 inside the probe window", fixture.releaseCalls)
	}

	// The first wait is jittered like every cadence wait, so the earliest
	// legal fetch sits at the low jitter bound of the injected delay.
	lowBound := cadenceProbeFirstDelay + time.Duration(float64(cadenceProbeFirstDelay)*updateJitterFractionLow)
	notBefore := started.Add(lowBound - jitterBoundSlack)

	if time.Unix(0, fetchedAt.Load()).Before(notBefore) {
		t.Errorf("fetched at %v, want no fetch before the injected delay %v", time.Unix(0, fetchedAt.Load()), notBefore)
	}
}

//nolint:paralleltest // overrides the package-level buildVersion
func TestRunUpdateChecker_SecondFetchAfterInjectedInterval(t *testing.T) {
	fixture := newUpdateCheckFixture(t, "v0.5.0")
	overrideBuildVersion(t)

	fixture.config.UpdateCheck = true
	fixture.updates.cadence = updateCadence{
		firstFetchDelay: time.Millisecond,
		checkInterval:   cadenceProbeInterval,
	}

	var fetchTimes []time.Time

	fixture.deps.latestRelease = func(context.Context) (githubRelease, error) {
		fixture.releaseCalls++

		fetchTimes = append(fetchTimes, time.Now())

		return fixture.release, fixture.err
	}

	ctx, cancel := context.WithTimeout(context.Background(), probeWindowDelay)
	defer cancel()

	fixture.runUpdateChecker(ctx)

	if len(fetchTimes) != 2 {
		t.Fatalf("fetches = %d at %v, want exactly 2 inside the probe window", len(fetchTimes), fetchTimes)
	}

	// The cadence wait is jittered like every wait, so the second fetch is
	// legal only from the low jitter bound onwards.
	lowBound := cadenceProbeInterval + time.Duration(float64(cadenceProbeInterval)*updateJitterFractionLow)
	minimumGap := lowBound - jitterBoundSlack

	if gap := fetchTimes[1].Sub(fetchTimes[0]); gap < minimumGap {
		t.Errorf("second fetch %v after the first, want at least the injected interval %v", gap, minimumGap)
	}
}
