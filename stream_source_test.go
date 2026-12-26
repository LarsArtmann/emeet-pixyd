//go:build linux

package main

import (
	"bufio"
	"context"
	"io"
	"time"
)

// testFrameInterval is how often the in-process stream source emits a frame:
// fast enough that a fresh frame always sits inside the snapshot freshness
// window, slow enough to stay invisible under -race.
const testFrameInterval = 25 * time.Millisecond

// testJPEGFrame is the repo's minimal test JPEG fixture: the exact bytes the
// former fake-ffmpeg stand-in printed (SOI, APP0 stub, EOI). The frame pump
// only needs the marker pairs, so a single fixture frame loops fine.
var testJPEGFrame = []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x03, 0x18, 0x50, 0x2F, 0xFF, 0xD9}

// newLoopingMJPEGSource is the in-process stand-in for the ffmpeg byte stream
// behind the openStream seam: it replays frames back to back into a pipe at
// testFrameInterval and honours ctx cancellation and a reader that hangs up.
// The returned stop func closes the pipe and joins the replay goroutine, so a
// test ends with no writer left behind; it never reaps a process.
func newLoopingMJPEGSource(ctx context.Context, frames [][]byte) (*bufio.Reader, func()) {
	pipeReader, pipeWriter := io.Pipe()
	replayDone := make(chan struct{})

	go func() {
		defer close(replayDone)
		defer func() { _ = pipeWriter.Close() }()

		ticker := time.NewTicker(testFrameInterval)
		defer ticker.Stop()

		for {
			for _, frame := range frames {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
				}

				if _, err := pipeWriter.Write(frame); err != nil {
					return
				}
			}
		}
	}()

	stop := func() {
		_ = pipeWriter.Close()

		<-replayDone
	}

	return bufio.NewReaderSize(pipeReader, streamBufSize), stop
}
