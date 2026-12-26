//go:build linux

package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os/exec"
	"syscall"
	"time"

	errorfamily "github.com/larsartmann/go-error-family"
)

const (
	ffmpegBin             = "ffmpeg"
	ffmpegShutdownTimeout = 2 * time.Second
	ffmpegKillGrace       = 5 * time.Second
	streamCooldownWindow  = 1 * time.Second
	streamBufSize         = 64 * 1024

	// snapshotFrameMaxAge bounds how old a cached frame may be when serving
	// a snapshot: a still must come from a recent live stream pass, so frames
	// older than this window are treated as absent, like a fresh stream start.
	snapshotFrameMaxAge = 2 * time.Second
)

var errJPEGMaxIterations error = errorfamily.NewTransient(
	"stream.jpeg_scan_exhausted",
	"max iterations reached scanning for JPEG frame",
)

// Typed stream errors with Infrastructure classification.
// errorfamily.HTTPStatus() derives 503 for all of these.
var (
	errStreamNoFrame      error = errorfamily.NewInfrastructure("stream.no_frame", "no frame available")
	errStreamInUse        error = errorfamily.NewInfrastructure("stream.in_use", "stream already in use")
	errStreamNoDevice     error = errorfamily.NewInfrastructure("stream.no_device", "no camera device")
	errStreamFFmpeg       error = errorfamily.NewInfrastructure("stream.ffmpeg_missing", "ffmpeg not available")
	errStreamNotSupported error = errorfamily.NewInfrastructure("stream.not_supported", "streaming not supported")
	errStreamPipe         error = errorfamily.NewInfrastructure("stream.pipe_error", "stream pipe error")
	errStreamStart        error = errorfamily.NewInfrastructure("stream.start_error", "stream start error")
	errStreamPrivacy      error = errorfamily.NewInfrastructure("stream.privacy", "camera in privacy mode")
	errStreamSilent       error = errorfamily.NewTransient("stream.no_first_frame", "ffmpeg produced no frame in time")
	errStreamCooldown     error = errorfamily.NewTransient(
		"stream.retry_cooldown",
		"stream request inside the 1s retry cooldown; wait 1s (Retry-After) before reconnecting",
	)
)

// writeStreamError answers a refused media request with the HTTP API's
// Problem body, so every endpoint of the daemon reports errors the same way.
func writeStreamError(responseWriter http.ResponseWriter, err error) {
	respondWithProblem(responseWriter, problemFor(err))
}

const (
	jpegMarker = 0xFF
	jpegSOI    = 0xD8
	jpegEOI    = 0xD9
)

func (s *webServer) handleSnapshot(responseWriter http.ResponseWriter, _ *http.Request) {
	if s.daemon.videoDevice() != "" && s.daemon.cameraIsPrivacy() {
		writeStreamError(responseWriter, errStreamPrivacy)

		return
	}

	frame, fresh := s.daemon.lastFrame.Fresh(snapshotFrameMaxAge)
	if !fresh {
		writeStreamError(responseWriter, errStreamNoFrame)

		return
	}

	responseWriter.Header().Set("Content-Type", "image/jpeg")
	responseWriter.Header().Set("Cache-Control", "no-store")

	if _, writeErr := responseWriter.Write(frame); writeErr != nil {
		slog.Debug("snapshot write failed", "err", writeErr)
	}
}

func ffmpegStreamCmd(ctx context.Context, device string) *exec.Cmd {
	return exec.CommandContext(
		ctx,
		ffmpegBin,
		"-f", "v4l2",
		"-input_format", "mjpeg",
		"-i", device,
		"-f", "image2pipe",
		"-vcodec", "mjpeg",
		"-q:v", "5",
		"-vf", "scale=640:-1",
		"pipe:1",
	)
}

func cleanupFFmpeg(cmd *exec.Cmd) {
	cleanupFFmpegTimeouts(cmd, ffmpegShutdownTimeout, ffmpegKillGrace)
}

func cleanupFFmpegTimeouts(cmd *exec.Cmd, shutdownTimeout, killGrace time.Duration) {
	if cmd.Process == nil {
		if waitErr := cmd.Wait(); waitErr != nil {
			slog.Debug("ffmpeg wait before start failed", "err", waitErr)
		}

		return
	}

	if sigErr := cmd.Process.Signal(syscall.SIGTERM); sigErr != nil {
		slog.Warn("ffmpeg SIGTERM failed", "pid", cmd.Process.Pid, "err", sigErr)
	}

	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()

	select {
	case waitErr := <-done:
		if waitErr != nil {
			slog.Debug("ffmpeg exited nonzero", "err", waitErr)
		}
	case <-time.After(shutdownTimeout):
		if killErr := cmd.Process.Kill(); killErr != nil {
			slog.Warn("ffmpeg kill after shutdown timeout failed", "pid", cmd.Process.Pid, "err", killErr)
		}

		select {
		case waitErr := <-done:
			if waitErr != nil {
				slog.Debug("ffmpeg wait after kill failed", "err", waitErr)
			}
		case <-time.After(killGrace):
			slog.Warn("ffmpeg did not exit after kill; abandoning its reaper", "pid", cmd.Process.Pid)
		}
	}
}

// allowStreamSpawn is the server half of the stream retry cooldown: it
// admits at most one ffmpeg spawn per streamCooldownWindow, so a reload or
// several open panels cannot multiply the client backoff into a spawn burst
// of encoders that each die after the first-frame timeout. It reports
// whether a spawn may start and stamps it as the new anchor.
func (d *Daemon) allowStreamSpawn() bool {
	d.streamSpawnMu.Lock()
	defer d.streamSpawnMu.Unlock()

	if time.Since(d.lastStreamSpawn) < streamCooldownWindow {
		return false
	}

	d.lastStreamSpawn = time.Now()

	return true
}

func (s *webServer) handleStream(
	responseWriter http.ResponseWriter,
	request *http.Request,
) {
	ctx := request.Context()

	select {
	case s.daemon.streamSema <- struct{}{}:
	default:
		writeStreamError(responseWriter, errStreamInUse)

		return
	}

	defer func() { <-s.daemon.streamSema }()

	streamCtx, cancelStream := context.WithCancel(ctx)

	controller := http.NewResponseController(responseWriter)

	events := s.daemon.broadcaster.Subscribe()

	watcherDone := make(chan struct{})

	go func() {
		defer close(watcherDone)

		for {
			select {
			case <-streamCtx.Done():
				return
			case <-events:
				if s.daemon.cameraIsPrivacy() {
					// A write wedged on a slow client never observes the
					// context or the privacy flag: with WriteTimeout disabled
					// server-wide, only a past deadline aborts it in place.
					if deadlineErr := controller.SetWriteDeadline(time.Now()); deadlineErr != nil {
						// The wedged write then ends with the client only.
						slog.Debug("stream privacy abort: set write deadline failed", "err", deadlineErr)
					}

					cancelStream()

					return
				}
			}
		}
	}()

	defer func() {
		cancelStream()
		<-watcherDone

		s.daemon.broadcaster.Unsubscribe(events)
	}()

	result := s.setupStream(responseWriter, streamCtx)
	if !result.ok {
		return
	}

	defer result.cleanup()

	streamStart := time.Now()

	defer func() {
		recordStreamDuration(ctx, time.Since(streamStart).Seconds())
	}()

	s.writeFrames(responseWriter, result.reader, result.flusher, streamCtx)
}

type streamResult struct {
	reader  *bufio.Reader
	cleanup func()
	flusher http.Flusher
	ok      bool
}

func (s *webServer) checkDevice(ctx context.Context, responseWriter http.ResponseWriter) (webStatus, bool) {
	status := s.getWebStatus(ctx)
	if status.Device == "" {
		writeStreamError(responseWriter, errStreamNoDevice)

		return status, false
	}

	if s.daemon.cameraIsPrivacy() {
		writeStreamError(responseWriter, errStreamPrivacy)

		return status, false
	}

	return status, true
}

// startFFmpegStreamSource is the production openStream implementation: it
// spawns the ffmpeg encoder for device (the command line is pinned by
// ffmpegStreamCmd) and hands back its stdout as the MJPEG byte source. The
// wait for the first frame is bounded at ffmpegFirstFrameTimeout (#190): the
// probe consumes that frame, and a wedged encoder is killed so the read ends
// instead of holding the stream semaphore until the client hangs up. The
// returned cleanup owns the process — cleanupFFmpeg stays the only cmd.Wait
// caller. An error means no stream; the handler answers it as a Problem.
func startFFmpegStreamSource(ctx context.Context, device string) (*bufio.Reader, func(), error) {
	if _, lookErr := exec.LookPath(ffmpegBin); lookErr != nil {
		return nil, nil, errStreamFFmpeg
	}

	cmd := ffmpegStreamCmd(ctx, device)

	stdOut, pipeErr := cmd.StdoutPipe()
	if pipeErr != nil {
		return nil, nil, errStreamPipe
	}

	stdErr, stdErrErr := cmd.StderrPipe()
	if stdErrErr != nil {
		slog.Debug("ffmpeg stderr pipe error", "error", stdErrErr)
	} else {
		go func() {
			scanner := bufio.NewScanner(stdErr)
			for scanner.Scan() {
				slog.Debug("ffmpeg", "line", scanner.Text())
			}

			if scanErr := scanner.Err(); scanErr != nil {
				slog.Debug("ffmpeg stderr scan error", "error", scanErr)
			}
		}()
	}

	startErr := cmd.Start()
	if startErr != nil {
		return nil, nil, errStreamStart
	}

	cleanup := func() { cleanupFFmpeg(cmd) }

	// Killing the encoder on expiry unblocks the probe read with EOF.
	firstFrameKiller := time.AfterFunc(ffmpegFirstFrameTimeout, func() {
		if killErr := cmd.Process.Kill(); killErr != nil {
			slog.Debug("ffmpeg first-frame timeout kill failed", "pid", cmd.Process.Pid, "err", killErr)
		}
	})

	var probeBuf bytes.Buffer

	reader := bufio.NewReaderSize(stdOut, streamBufSize)

	_, probeErr := extractJPEGFrame(reader, &probeBuf)

	firstFrameKiller.Stop()

	if probeErr != nil {
		cleanup()
		slog.Warn("ffmpeg produced no frame within the first-frame timeout", "device", device, "error", probeErr)

		return nil, nil, errStreamSilent
	}

	return reader, cleanup, nil
}

func (s *webServer) setupStream(
	responseWriter http.ResponseWriter,
	ctx context.Context,
) streamResult {
	status, ok := s.checkDevice(ctx, responseWriter)
	if !ok {
		return streamResult{}
	}

	flusher, flushOk := responseWriter.(http.Flusher)
	if !flushOk {
		writeStreamError(responseWriter, errStreamNotSupported)

		return streamResult{}
	}

	if !s.daemon.allowStreamSpawn() {
		writeStreamError(responseWriter, errStreamCooldown)

		return streamResult{}
	}

	// The server has no global WriteTimeout (httpWriteTimeoutDisabled), so the stream needs no per-handler deadline reset.

	openStream := s.daemon.deps.openStream
	if openStream == nil {
		// Test daemons may leave the seam unset; production wiring is explicit.
		openStream = startFFmpegStreamSource
	}

	reader, cleanup, openErr := openStream(ctx, status.Device)
	if openErr != nil {
		writeStreamError(responseWriter, openErr)

		return streamResult{}
	}

	responseWriter.Header().Set("Content-Type", "multipart/x-mixed-replace; boundary=frame")
	responseWriter.Header().Set("Cache-Control", "no-store")
	responseWriter.WriteHeader(http.StatusOK)
	flusher.Flush()

	return streamResult{
		reader:  reader,
		cleanup: cleanup,
		flusher: flusher,
		ok:      true,
	}
}

func (s *webServer) writeFrames(
	responseWriter io.Writer,
	br *bufio.Reader,
	flusher http.Flusher,
	ctx context.Context,
) {
	var buf bytes.Buffer

	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		if s.daemon.cameraIsPrivacy() {
			return
		}

		frame, frameErr := extractJPEGFrame(br, &buf)
		if frameErr != nil {
			if errors.Is(frameErr, errJPEGMaxIterations) {
				slog.Warn("frame extract exceeded iteration limit", "error", frameErr)
			} else {
				slog.Debug("frame extract error", "error", frameErr)
			}

			return
		}

		s.daemon.lastFrame.Set(frame)
		recordFrame(ctx)

		_, headerErr := fmt.Fprintf(
			responseWriter,
			"--frame\r\nContent-Type: image/jpeg\r\nContent-Length: %d\r\n\r\n",
			len(frame),
		)
		if headerErr != nil {
			return
		}

		_, writeErr := responseWriter.Write(frame)
		if writeErr != nil {
			return
		}

		_, sepErr := fmt.Fprint(responseWriter, "\r\n")
		if sepErr != nil {
			return
		}

		flusher.Flush()
	}
}

// scanForSOI consumes bytes until a JPEG Start-of-Image marker pair is found.
// On success the SOI bytes are written to buf (reset first) and true is
// returned. A lone marker byte is unread so the caller can re-examine it.
func scanForSOI(
	br *bufio.Reader,
	buf *bytes.Buffer,
) (bool, error) { //nolint:erraudit // family-inheriting errorfamily.Wrap; a per-function concrete error type would add no errors.AsType consumer
	b, err := br.ReadByte()
	if err != nil {
		return false, errorfamily.Wrap(err, errorfamily.Classify(err), "stream.soi_read", "read byte")
	}

	if b != jpegMarker {
		return false, nil
	}

	next, nextErr := br.ReadByte()
	if nextErr != nil {
		return false, errorfamily.Wrap(nextErr, errorfamily.Classify(nextErr), "stream.soi_next", "read soi next")
	}

	switch next {
	case jpegSOI:
		buf.Reset()
		buf.Write([]byte{jpegMarker, jpegSOI})

		return true, nil
	case jpegMarker:
		if unreadErr := br.UnreadByte(); unreadErr != nil {
			return false, errorfamily.Wrap(
				unreadErr,
				errorfamily.Classify(unreadErr),
				"stream.soi_unread",
				"unread lone marker byte",
			)
		}
	}

	return false, nil
}

func extractJPEGFrame(
	br *bufio.Reader,
	buf *bytes.Buffer,
) ([]byte, error) { //nolint:erraudit // family-inheriting errorfamily.Wrap; a per-function concrete error type would add no errors.AsType consumer
	const maxIterations = 10 * 1024 * 1024

	var soiFound bool

	for range maxIterations {
		if buf.Len() > maxStreamBufferSize {
			// Buffer overflow: discard everything collected so far and
			// restart the frame scan. Leaving soiFound=true would cause
			// the next bytes to be appended to an empty buffer while we
			// hunt for an EOI that was just thrown away — producing a
			// truncated/garbage frame.
			buf.Reset()

			soiFound = false
		}

		if !soiFound {
			found, err := scanForSOI(br, buf)
			if err != nil {
				return nil, err
			}

			soiFound = found

			continue
		}

		b, err := br.ReadByte()
		if err != nil {
			return nil, errorfamily.Wrap(err, errorfamily.Classify(err), "stream.frame_read", "read byte")
		}

		buf.WriteByte(b)

		if b == jpegMarker {
			next, nextErr := br.ReadByte()
			if nextErr != nil {
				return nil, errorfamily.Wrap(
					nextErr,
					errorfamily.Classify(nextErr),
					"stream.frame_eoi_next",
					"read eoi next",
				)
			}

			buf.WriteByte(next)

			if next == jpegEOI {
				frame := make([]byte, buf.Len())
				copy(frame, buf.Bytes())

				return frame, nil
			}
		}
	}

	return nil, errorfamily.Wrapf(
		errJPEGMaxIterations,
		errorfamily.Classify(errJPEGMaxIterations),
		"stream.frame_scan_exhausted",
		"max iterations (%d) reached scanning for JPEG frame",
		maxIterations,
	)
}
