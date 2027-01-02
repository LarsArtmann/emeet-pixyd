//go:build linux

package main

import (
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// dyingFFmpegScript starts and exits without writing a frame, so every start
// fails at once with stream.no_first_frame.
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

// TestHandleStream_SpawnCooldownBoundsAReconnectBurst pins the spawn bound of
// the shared capture: a burst of requests inside the cooldown window after a
// failed start waits for the window and shares ONE new encoder start, so the
// burst neither multiplies spawns nor fails in turn with a cooldown refusal.
func TestHandleStream_SpawnCooldownBoundsAReconnectBurst(t *testing.T) { //nolint:paralleltest // t.Setenv PATH
	withDyingFFmpeg(t)

	d, server := newStreamDaemon(t)

	resp := getStream(t, server.URL+"/api/stream")
	defer resp.Body.Close()

	assertStatusCode(t, resp, http.StatusServiceUnavailable)

	if body := getBody(t, resp); !strings.Contains(body, "stream.no_first_frame") {
		t.Errorf("first stream answer body = %q, want the no_first_frame code", body)
	}

	if spawns := d.frameHub().Spawns(); spawns != 1 {
		t.Fatalf("spawns after the first request = %d, want 1", spawns)
	}

	const burst = 4

	bodies := make(chan string, burst)
	start := time.Now()

	var waitGroup sync.WaitGroup

	for range burst {
		waitGroup.Go(func() {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()

			request, reqErr := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/api/stream", http.NoBody)
			if reqErr != nil {
				bodies <- reqErr.Error()

				return
			}

			answer, doErr := server.Client().Do(request)
			if doErr != nil {
				bodies <- doErr.Error()

				return
			}

			defer answer.Body.Close()

			body, readErr := io.ReadAll(answer.Body)
			if readErr != nil {
				bodies <- readErr.Error()

				return
			}

			bodies <- string(body)
		})
	}

	waitGroup.Wait()
	close(bodies)

	for body := range bodies {
		if strings.Contains(body, "stream.retry_cooldown") {
			t.Errorf("a burst request failed with the cooldown: %q", body)
		}

		if !strings.Contains(body, "stream.no_first_frame") {
			t.Errorf("burst answer body = %q, want the shared start's no_first_frame", body)
		}
	}

	if spawns := d.frameHub().Spawns(); spawns > 2 {
		t.Errorf("spawns after a burst of %d = %d, want at most one more", burst, spawns)
	}

	if elapsed := time.Since(start); elapsed > streamCooldownWindow+ffmpegFirstFrameTimeout+2*time.Second {
		t.Errorf("the burst took %v", elapsed)
	}
}
