//go:build linux

package main

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	errorfamily "github.com/larsartmann/go-error-family"
)

// The update checker asks GitHub for the newest release on a slow cadence
// and records it so every status surface can show a small "update available"
// notice (web panel footer, /api/status, CLI version, Waybar tooltip). Two
// version channels must both work:
//
//   - GoReleaser builds inject the release tag ("v0.6.0") — compared
//     numerically against the latest tag.
//   - Nix flake builds inject a git commit SHA (flake.nix uses
//     self.rev / self.dirtyRev) — compared via the GitHub compare API
//     (only a commit that is strictly BEHIND the release tag counts).
//
// Anything else ("dev" from a bare `go build`) cannot be compared and never
// notifies. All failures are debug-logged only: the check is best-effort
// observability and must never degrade the daemon.
const (
	updateFeedURL        = "https://api.github.com/repos/LarsArtmann/emeet-pixyd/releases/latest"
	updateCompareBaseURL = "https://api.github.com/repos/LarsArtmann/emeet-pixyd/compare"

	updateCheckInitialDelay = 30 * time.Second
	updateCheckInterval     = 24 * time.Hour
	updateFetchTimeout      = 10 * time.Second
	updateMaxBodyBytes      = 1 << 20

	// updateRateLimitDefaultBackoff replaces a missing or unparseable
	// Retry-After on a 403/429 answer: long enough to clear a GitHub
	// secondary rate limit, short enough not to skip a whole day.
	updateRateLimitDefaultBackoff = 6 * time.Hour

	// updateRetryAfterMaxWait caps an honoured Retry-After: a garbage
	// far-future header (or a multi-month secondary limit) must not silence
	// the checker for months, so any larger wait resolves to one week.
	updateRetryAfterMaxWait = 7 * 24 * time.Hour

	// updateJitterFractionLow and updateJitterFractionHigh bound the random
	// factor spread over every cadence wait (math/rand/v2 needs no seeding)
	// so a fleet of installs does not call GitHub in the same second.
	updateJitterFractionLow  = -0.10
	updateJitterFractionHigh = 0.20
)

// updateCadence is the update checker's timing: how long after startup the
// first fetch waits and how often it re-fetches afterwards. It rides the
// daemon's updateState so tests can inject short values; the zero value
// resolves to the production defaults, which is what NewDaemon's zero-valued
// updateState carries.
type updateCadence struct {
	firstFetchDelay time.Duration
	checkInterval   time.Duration
}

// resolve fills unset values with the shipped defaults so a cadence nobody
// injected keeps the production timing (30s first fetch, 24h interval).
func (c updateCadence) resolve() updateCadence {
	if c.firstFetchDelay <= 0 {
		c.firstFetchDelay = updateCheckInitialDelay
	}

	if c.checkInterval <= 0 {
		c.checkInterval = updateCheckInterval
	}

	return c
}

// updateCadence returns the checker's timing with the shipped defaults filled
// in for unset values.
func (d *Daemon) updateCadence() updateCadence {
	return d.updates.cadence.resolve()
}

// UpdateInfo describes a newer upstream release observed by the update
// checker: the release tag as published (e.g. "v0.6.0") and the human-facing
// release page URL. Immutable once constructed. JSON tags serve the
// additive /api/status `update` object (omitted entirely when nil).
type UpdateInfo struct {
	Version string `json:"version" doc:"Git tag of the newer release, for example v0.8.0."`
	URL     string `json:"url"     doc:"Release page of the newer release."`
}

// updateState holds the update checker's last verdict. Guarded by its own
// lock (never d.mu — availability changes on a slow network cadence fully
// independent of camera state, and snapshot() only reads it as a leaf lock).
type updateState struct {
	mu         sync.RWMutex
	update     *UpdateInfo
	lastCheck  time.Time
	retryAfter time.Time

	// cadence is the checker's timing (see updateCadence). Tests inject
	// short values before the checker loop starts; a production daemon
	// leaves it zero and reads the resolved defaults. Never written after
	// the loop starts, so reads need no lock.
	cadence updateCadence
}

// get returns the currently known update, nil when none is known.
func (u *updateState) get() *UpdateInfo {
	u.mu.RLock()
	defer u.mu.RUnlock()

	return u.update
}

// set records a verdict (nil = no update) and reports whether the observation
// changed, so the caller can broadcast only on transitions.
func (u *updateState) set(update *UpdateInfo) bool {
	u.mu.Lock()
	defer u.mu.Unlock()

	changed := !sameUpdate(u.update, update)
	u.update = update

	return changed
}

func sameUpdate(a, b *UpdateInfo) bool {
	if a == nil || b == nil {
		return a == b
	}

	return a.Version == b.Version && a.URL == b.URL
}

func (u *updateState) markChecked(at time.Time) {
	u.mu.Lock()
	defer u.mu.Unlock()

	u.lastCheck = at
}

// adopt installs a persisted observation at startup: the last verdict, when
// it was checked, and the persisted rate-limit not-before (zero when the
// file carried none). A not-before only ever EXTENDS a pending wait, never
// shortens one, mirroring deferFetch.
func (u *updateState) adopt(update *UpdateInfo, lastCheck, retryAfter time.Time) {
	u.mu.Lock()
	defer u.mu.Unlock()

	u.update = update
	u.lastCheck = lastCheck

	if retryAfter.After(u.retryAfter) {
		u.retryAfter = retryAfter
	}
}

// deferFetch keeps the LATER of the pending and the given not-before: a
// second rate-limit answer with a shorter wait never shortens a longer
// pending one.
func (u *updateState) deferFetch(notBefore time.Time) {
	u.mu.Lock()
	defer u.mu.Unlock()

	if notBefore.After(u.retryAfter) {
		u.retryAfter = notBefore
	}
}

// retryNotBefore returns the earliest time a fetch is allowed again, zero
// when no rate-limit wait is pending.
func (u *updateState) retryNotBefore() time.Time {
	u.mu.RLock()
	defer u.mu.RUnlock()

	return u.retryAfter
}

// retryDelayFrom reports how much longer the checker must wait before its
// next fetch, zero once the not-before passed or none was recorded.
func (u *updateState) retryDelayFrom(now time.Time) time.Duration {
	return max(u.retryNotBefore().Sub(now), 0)
}

func (u *updateState) metricsSnapshot() (bool, float64) {
	u.mu.RLock()
	defer u.mu.RUnlock()

	available := u.update != nil
	if u.lastCheck.IsZero() {
		return available, 0
	}

	return available, float64(u.lastCheck.UnixNano()) / float64(time.Second)
}

// githubRelease is the subset of the GitHub releases/latest payload the
// checker consumes (snake_case is the upstream API contract).
type githubRelease struct {
	TagName string `json:"tag_name"` //nolint:tagliatelle
	HTMLURL string `json:"html_url"` //nolint:tagliatelle
}

// githubCompare is the subset of the GitHub compare payload the checker
// consumes: status is one of identical/behind/ahead/diverged (head vs base).
type githubCompare struct {
	Status   string `json:"status"`
	BehindBy int    `json:"behind_by"` //nolint:tagliatelle
}

// newUpdateHTTPClient builds a fresh feed client for one daemon: the same
// timeout everywhere, no shared transport state between daemons or tests.
func newUpdateHTTPClient() *http.Client {
	return &http.Client{Timeout: updateFetchTimeout}
}

// updateRateLimitedError is the transient status error of a 403/429 answer
// plus the not-before time that answer imposed: parsed from the Retry-After
// header (delta-seconds or HTTP-date) or the default backoff. The wrapper
// keeps family and code of the wrapped status error intact.
type updateRateLimitedError struct {
	err       error
	notBefore time.Time
}

func (e updateRateLimitedError) Error() string {
	return e.err.Error()
}

func (e updateRateLimitedError) Unwrap() error {
	return e.err
}

// newUpdateRateLimitedError builds the rate-limit error for an answer: the
// Retry-After value in either allowed form when present, the default
// backoff otherwise.
func newUpdateRateLimitedError(retryAfter string, cause error, now time.Time) updateRateLimitedError {
	notBefore, ok := parseRetryAfter(retryAfter, now)
	if !ok {
		notBefore = now.Add(updateRateLimitDefaultBackoff)
	}

	return updateRateLimitedError{err: cause, notBefore: notBefore}
}

// parseRetryAfter reads a Retry-After value in one of its two allowed
// forms: delta-seconds or an HTTP-date. ok is false when the value is
// absent or unparseable; a past date parses and simply imposes no wait; a
// wait beyond updateRetryAfterMaxWait caps at it.
func parseRetryAfter(value string, now time.Time) (time.Time, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}, false
	}

	if seconds, err := strconv.Atoi(value); err == nil {
		if seconds < 0 {
			return time.Time{}, false
		}

		return cappedRetryNotBefore(now.Add(time.Duration(seconds)*time.Second), now), true
	}

	if when, err := http.ParseTime(value); err == nil {
		return cappedRetryNotBefore(when, now), true
	}

	return time.Time{}, false
}

// cappedRetryNotBefore clamps a not-before to updateRetryAfterMaxWait past
// now, so a garbage far-future header cannot silence the checker for months.
func cappedRetryNotBefore(notBefore, now time.Time) time.Time {
	if maxWait := now.Add(updateRetryAfterMaxWait); notBefore.After(maxWait) {
		return maxWait
	}

	return notBefore
}

// fetchJSON GETs a GitHub API endpoint and decodes its JSON body into
// target. Non-2xx answers (rate limits, missing releases) are Transient —
// the checker just retries on its next cadence tick.
func fetchJSON(ctx context.Context, client *http.Client, url string, target any) error {
	req, reqErr := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if reqErr != nil {
		return errorfamily.WrapTransientf(reqErr, "update.build_request", "build request for %s", url)
	}

	req.Header.Set("Accept", "application/vnd.github+json")

	resp, getErr := client.Do(req)
	if getErr != nil {
		return errorfamily.WrapTransientf(getErr, "update.fetch", "fetch %s", url)
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			slog.Debug("update feed body close failed", "error", closeErr)
		}
	}()

	if resp.StatusCode != http.StatusOK {
		err := errorfamily.NewTransient("update.http_status",
			fmt.Sprintf("GET %s answered %s", url, resp.Status))

		if resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusTooManyRequests {
			return newUpdateRateLimitedError(resp.Header.Get("Retry-After"), err, time.Now())
		}

		return err
	}

	body, readErr := io.ReadAll(io.LimitReader(resp.Body, updateMaxBodyBytes))
	if readErr != nil {
		return errorfamily.WrapTransientf(readErr, "update.read_body", "read %s body", url)
	}

	if decodeErr := json.Unmarshal(body, target); decodeErr != nil {
		return errorfamily.WrapTransientf(decodeErr, "update.decode", "decode %s body", url)
	}

	return nil
}

// fetchLatestReleaseFeed reads the newest published release. A release
// without a tag or page URL is treated as an error so a malformed feed can
// never surface an unusable notice.
func fetchLatestReleaseFeed(ctx context.Context, client *http.Client) (githubRelease, error) {
	return releaseFromFeed(ctx, client, updateFeedURL)
}

func releaseFromFeed(ctx context.Context, client *http.Client, feedURL string) (githubRelease, error) {
	var release githubRelease
	if err := fetchJSON(ctx, client, feedURL, &release); err != nil {
		return githubRelease{}, err
	}

	if release.TagName == "" || release.HTMLURL == "" {
		return githubRelease{}, errorfamily.NewTransient("update.feed_incomplete",
			fmt.Sprintf("release feed %s lacks tag_name or html_url (tag %q)", feedURL, release.TagName))
	}

	return release, nil
}

// fetchReleaseCompare asks whether headSHA sits strictly behind baseTag on
// the default branch history (the flake-build channel: buildVersion is a
// commit SHA, not a tag).
func fetchReleaseCompare(ctx context.Context, client *http.Client, baseTag, headSHA string) (githubCompare, error) {
	return compareFromAPI(ctx, client, updateCompareBaseURL, baseTag, headSHA)
}

func compareFromAPI(ctx context.Context, client *http.Client, baseURL, baseTag, headSHA string) (githubCompare, error) {
	var result githubCompare

	url := fmt.Sprintf("%s/%s...%s", baseURL, baseTag, headSHA)
	if err := fetchJSON(ctx, client, url, &result); err != nil {
		return githubCompare{}, err
	}

	return result, nil
}

// isNewerRelease compares two release tags numerically (major.minor.patch).
// It reports whether latest is strictly newer than current; versions that do
// not parse (including "dev") never notify. Equal cores rank the pre-release
// form as older than the final (0.6.0-rc1 < 0.6.0); two pre-releases of the
// same core are treated as equal (no notice — noise beats precision here).
func isNewerRelease(current, latest string) bool {
	curCore, curPre, curOK := parseReleaseTag(current)

	latCore, latPre, latOK := parseReleaseTag(latest)
	if !curOK || !latOK {
		return false
	}

	switch compareVersionCores(curCore, latCore) {
	case -1:
		return true
	case 1:
		return false
	default:
		// Equal cores: the pre-release form is older than the final, so the
		// latest is newer only when current carries a pre-suffix and the
		// latest does not.
		return curPre != "" && latPre == ""
	}
}

// compareVersionCores compares two 3-component numeric cores: -1 (a older),
// 0 (equal), 1 (a newer). Cores are pre-padded by parseReleaseTag.
func compareVersionCores(a, b [3]int) int {
	for i := range a {
		switch {
		case a[i] < b[i]:
			return -1
		case a[i] > b[i]:
			return 1
		}
	}

	return 0
}

// parseReleaseTag splits a tag into its numeric core (padded to 3
// components) and pre-release suffix; ok is false for anything that does not
// start major[.minor[.patch]] numerically ("dev", commit SHAs, garbage).
func parseReleaseTag(tag string) ([3]int, string, bool) {
	version := strings.TrimPrefix(strings.TrimPrefix(tag, "v"), "V")

	if corePart, pre, found := strings.Cut(version, "-"); found {
		core, ok := parseCore(corePart)
		if !ok {
			return [3]int{}, "", false
		}

		return core, pre, true
	}

	core, ok := parseCore(version)
	if !ok {
		return [3]int{}, "", false
	}

	return core, "", true
}

// versionCoreComponents is the major.minor.patch width the tag parser
// accepts (shorter cores zero-pad).
const versionCoreComponents = 3

func parseCore(version string) ([3]int, bool) {
	var core [3]int

	parts := strings.Split(version, ".")
	if len(parts) > versionCoreComponents {
		return core, false
	}

	for i, part := range parts {
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 {
			return core, false
		}

		core[i] = n
	}

	return core, true
}

// commitSHA extracts a git commit SHA from a buildVersion: the full 40-hex
// form (flake self.rev), optionally "-dirty"-suffixed (self.dirtyRev), or a
// 7-hex short SHA. ok is false for release tags and unparseable versions.
func commitSHA(buildVersion string) (string, bool) {
	sha := strings.TrimSuffix(buildVersion, "-dirty")
	if len(sha) != 40 && len(sha) != 7 {
		return "", false
	}

	for _, ch := range sha {
		if !isHexDigit(ch) {
			return "", false
		}
	}

	return sha, true
}

func isHexDigit(ch rune) bool {
	return ch >= '0' && ch <= '9' || ch >= 'a' && ch <= 'f' || ch >= 'A' && ch <= 'F'
}

func (d *Daemon) recordCompletedUpdateCheck(ctx context.Context) {
	now := time.Now()
	d.updates.markChecked(now)

	available, lastCheck := d.updates.metricsSnapshot()
	recordUpdateMetrics(ctx, available, lastCheck)

	d.persistUpdateCheck(now)
}

// noteRetryAfter records the not-before a rate-limit failure carried so the
// checker loop waits until then instead of firing on its daily tick.
func (d *Daemon) noteRetryAfter(err error) {
	limited, ok := errors.AsType[updateRateLimitedError](err)
	if !ok {
		return
	}

	d.updates.deferFetch(limited.notBefore)
	slog.Debug("update feed imposed a retry wait", "not_before", limited.notBefore)
}

// jitterUpdateWait spreads a cadence wait by a random factor inside the
// configured fraction bounds; math/rand/v2 seeds itself.
func jitterUpdateWait(wait time.Duration) time.Duration {
	spread := updateJitterFractionHigh - updateJitterFractionLow
	factor := updateJitterFractionLow + rand.Float64()*spread //nolint:gosec // percent-scale jitter, no secrets

	return wait + time.Duration(float64(wait)*factor)
}

// updateLoopWait chooses the checker's next wait: the server-imposed
// not-before while one is pending (never sooner than the server allows),
// otherwise the jittered cadence wait.
func (d *Daemon) updateLoopWait(base time.Duration, now time.Time) time.Duration {
	if retry := d.updates.retryDelayFrom(now); retry > 0 {
		return retry
	}

	return jitterUpdateWait(base)
}

// checkForUpdate runs one upstream release check against the injected feed
// functions and records the verdict. current is the running buildVersion. A
// version that cannot be compared ("dev") returns before any network use;
// a transient failure keeps the last known observation (no flapping);
// verdict changes broadcast to SSE clients so open panels morph the notice
// in live.
func (d *Daemon) checkForUpdate(ctx context.Context, current string) {
	if _, byCommit := commitSHA(current); !byCommit {
		if _, _, byTag := parseReleaseTag(current); !byTag {
			slog.Debug("skipping update check for uncomparable version", "version", current)

			return
		}
	}

	release, err := d.deps.latestRelease(ctx)
	if err != nil {
		slog.Debug("update check failed", "error", err, "current", current)

		d.noteRetryAfter(err)
		d.recordCompletedUpdateCheck(ctx)

		return
	}

	newer, err := d.newerThanCurrent(ctx, current, release)
	if err != nil {
		d.noteRetryAfter(err)
		d.recordCompletedUpdateCheck(ctx)

		return // already debug-logged; keep the last known observation
	}

	update := (*UpdateInfo)(nil)
	if newer {
		update = &UpdateInfo{Version: release.TagName, URL: release.HTMLURL}
		slog.Info("update available", "current", current, "latest", release.TagName, "url", release.HTMLURL)
	} else {
		slog.Debug("running the newest release", "current", current, "latest", release.TagName)
	}

	if d.updates.set(update) {
		d.broadcastStateChanged()
	}

	d.recordCompletedUpdateCheck(ctx)
}

// commitBehindRelease resolves the flake-build channel: the running build
// is a commit SHA, so it is newer than the release only when the commit
// sits strictly BEHIND the release tag in history.
func (d *Daemon) commitBehindRelease(ctx context.Context, release githubRelease, sha string) (bool, error) {
	compare, err := d.deps.compareRelease(ctx, release.TagName, sha)
	if err != nil {
		slog.Debug("commit compare failed", "error", err, "tag", release.TagName, "sha", sha)

		return false, err
	}

	return compare.Status == "behind" && compare.BehindBy > 0, nil
}

// newerThanCurrent resolves both version channels against a fetched release:
// the commit channel via the GitHub compare API, the tag channel numerically.
func (d *Daemon) newerThanCurrent(ctx context.Context, current string, release githubRelease) (bool, error) {
	if sha, byCommit := commitSHA(current); byCommit {
		return d.commitBehindRelease(ctx, release, sha)
	}

	return isNewerRelease(current, release.TagName), nil
}

// runUpdateChecker polls the upstream release feed until ctx is done: first
// after the cadence's first-fetch delay (30s by default, letting startup
// settle behind READY=1), then once per the cadence's check interval, or
// later when a recent persisted verdict (update-check.json in the state
// dir) pushes the first fetch back until the interval has elapsed since
// that check, so a crash-looping daemon no longer re-hits GitHub on every
// restart. Every cadence wait is jittered so a fleet of installs does not
// call GitHub in the same second, and while a Retry-After wait from a
// 403/429 answer is pending (the default backoff when the header is
// missing) the next fetch waits until that not-before instead of firing on
// the tick; the daemon keeps the last known verdict and records nothing
// meanwhile. Disabled by EMEET_PIXYD_UPDATE_CHECK=off.
func (d *Daemon) runUpdateChecker(ctx context.Context) {
	if !d.config.UpdateCheck {
		slog.Debug("update check disabled (EMEET_PIXYD_UPDATE_CHECK)")

		return
	}

	cadence := d.updateCadence()

	select {
	case <-ctx.Done():
		return
	case <-time.After(d.updateLoopWait(d.updateCheckFirstFetchDelay(ctx, cadence), time.Now())):
	}

	for {
		d.checkForUpdate(ctx, d.buildVersion)

		select {
		case <-ctx.Done():
			return
		case <-time.After(d.updateLoopWait(cadence.checkInterval, time.Now())):
		}
	}
}
