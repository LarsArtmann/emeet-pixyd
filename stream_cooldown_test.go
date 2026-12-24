//go:build linux

package main

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// dyingFFmpegScript starts and exits without writing a frame, so the spawn
// cooldown gate stamps its anchor while the stream semaphore frees at once.
const dyingFFmpegScript = `#!/bin/sh
exit 0
`

// withDyingFFmpeg puts an immediately-exiting ffmpeg first on PATH.
func withDyingFFmpeg(t *testing.T) {
	t.Helper()

	binDir := t.TempDir()
	scriptPath := filepath.Join(binDir, ffmpegBin)

	writeErr := os.WriteFile(scriptPath, []byte(dyingFFmpegScript), 0o700)
	if writeErr != nil {
		t.Fatalf("write dying ffmpeg: %v", writeErr)
	}

	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// stampStreamSpawn sets the cooldown anchor to age ago, so a test controls
// the gate without waiting out the real window.
func stampStreamSpawn(d *Daemon, age time.Duration) {
	d.streamSpawnMu.Lock()
	defer d.streamSpawnMu.Unlock()

	d.lastStreamSpawn = time.Now().Add(-age)
}

func TestHandleStream_RetryCooldownBoundsSpawnBurst(t *testing.T) { //nolint:paralleltest // t.Setenv PATH
	withDyingFFmpeg(t)

	d, server := newStreamDaemon(t)

	// The first request passes the zero-value anchor and spawns, then dies
	// with the no-first-frame answer.
	resp := getStream(t, server.URL+"/api/stream")
	defer resp.Body.Close()

	assertStatusCode(t, resp, http.StatusServiceUnavailable)

	if body := getBody(t, resp); !strings.Contains(body, "stream.no_first_frame") {
		t.Errorf("first stream answer body = %q, want the no_first_frame code", body)
	}

	// A request inside the cooldown window is refused without another spawn.
	stampStreamSpawn(d, 0)

	refused := getStream(t, server.URL+"/api/stream")
	defer refused.Body.Close()

	assertStatusCode(t, refused, http.StatusServiceUnavailable)

	if body := getBody(t, refused); !strings.Contains(body, "stream.retry_cooldown") {
		t.Errorf("cooled-down stream answer body = %q, want the retry_cooldown code", body)
	}

	// Once the window has passed, the gate opens and a spawn is attempted again.
	stampStreamSpawn(d, 2*streamCooldownWindow)

	retried := getStream(t, server.URL+"/api/stream")
	defer retried.Body.Close()

	assertStatusCode(t, retried, http.StatusServiceUnavailable)

	if body := getBody(t, retried); !strings.Contains(body, "stream.no_first_frame") {
		t.Errorf("post-cooldown stream answer body = %q, want a fresh spawn attempt (no_first_frame)", body)
	}
}
