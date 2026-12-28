package main

import (
	"regexp"
	"strconv"
	"strings"
	"testing"
)

const (
	landingLayoutPath     = "website/src/layouts/LandingLayout.astro"
	demoChaptersPath      = "website/public/demo-chapters.vtt"
	demoCaptionsPath      = "website/public/demo-captions.vtt"
	schemaDurationPattern = `"duration": "PT([0-9]+)S"`
)

// TestWebsiteDemo_TracksMatchTheSchemaDuration pins the three places that
// state how long the landing page's demo video is: the VideoObject JSON-LD
// duration in the landing layout, the end of the last chapter and the end of
// the last caption must agree. A re-render replaces the mp4 first; this is
// what makes a forgotten schema field or track file fail.
func TestWebsiteDemo_TracksMatchTheSchemaDuration(t *testing.T) {
	t.Parallel()

	match := regexp.MustCompile(schemaDurationPattern).
		FindStringSubmatch(readRegistryFile(t, landingLayoutPath))
	if match == nil {
		t.Fatalf(
			"%s no longer carries a VideoObject duration of the form %s: update this pin",
			landingLayoutPath,
			schemaDurationPattern,
		)
	}

	seconds, err := strconv.Atoi(match[1])
	if err != nil {
		t.Fatalf("schema duration %q is not a whole number of seconds: %v", match[1], err)
	}

	for _, track := range []struct{ name, path string }{
		{"chapters", demoChaptersPath},
		{"captions", demoCaptionsPath},
	} {
		last := lastCueEndSeconds(t, track.name, readRegistryFile(t, track.path))

		if last != seconds {
			t.Fatalf(
				"the demo video's %s file %s ends at %ds, the VideoObject duration in %s says %ds: re-render both from the same board",
				track.name,
				track.path,
				last,
				landingLayoutPath,
				seconds,
			)
		}
	}
}

// lastCueEndSeconds returns the end time of a WebVTT file's last cue in whole
// seconds. A timing line is `HH:MM:SS.mmm --> HH:MM:SS.mmm` (the short
// `MM:SS.mmm` form is legal too).
func lastCueEndSeconds(t *testing.T, name, vtt string) int {
	t.Helper()

	last := 0
	found := false

	for line := range strings.SplitSeq(vtt, "\n") {
		_, end, ok := strings.Cut(line, " --> ")
		if !ok {
			continue
		}

		last = vttSeconds(t, name, strings.TrimSpace(end))
		found = true
	}

	if !found {
		t.Fatalf("the demo video's %s file has no cue timing line", name)
	}

	return last
}

func vttSeconds(t *testing.T, name, stamp string) int {
	t.Helper()

	parts := strings.Split(stamp, ":")
	if len(parts) < 2 || len(parts) > 3 {
		t.Fatalf(
			"the demo video's %s file carries a timestamp %q that is neither MM:SS.mmm nor HH:MM:SS.mmm",
			name,
			stamp,
		)
	}

	total := 0

	for _, part := range parts[:len(parts)-1] {
		value, err := strconv.Atoi(part)
		if err != nil {
			t.Fatalf("the demo video's %s file carries a non-numeric timestamp %q", name, stamp)
		}

		total = total*60 + value
	}

	whole, _, _ := strings.Cut(parts[len(parts)-1], ".")

	seconds, err := strconv.Atoi(whole)
	if err != nil {
		t.Fatalf("the demo video's %s file carries a non-numeric timestamp %q", name, stamp)
	}

	return total + seconds
}
