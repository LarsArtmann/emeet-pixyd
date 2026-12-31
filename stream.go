//go:build linux

package main

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os/exec"
	"syscall"
	"time"

	errorfamily "github.com/larsartmann/go-error-family"
	"github.com/larsartmann/httputil"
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
	errStreamNoDevice     error = errorfamily.NewInfrastructure("stream.no_device", "no camera device")
	errStreamFFmpeg       error = errorfamily.NewInfrastructure("stream.ffmpeg_missing", "ffmpeg not available")
	errStreamNotSupported error = errorfamily.NewInfrastructure("stream.not_supported", "streaming not supported")
	errStreamPipe         error = errorfamily.NewInfrastructure("stream.pipe_error", "stream pipe error")
	errStreamStart        error = errorfamily.NewInfrastructure("stream.start_error", "stream start error")
	errStreamPrivacy      error = errorfamily.NewInfrastructure("stream.privacy", "camera in privacy mode")
	errStreamSilent       error = errorfamily.NewTransient("stream.no_first_frame", "ffmpeg produced no frame in time")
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

// streamWriteTimeout is how long one part write may block before the viewer
// is dropped. A viewer that stays connected but stops reading blocks its
// Write for good (the server WriteTimeout is disabled for streams, and a
// cancelled context does not end a blocked Write); only a past write deadline
// does. The kernel resumes a blocked write only after much of the send buffer
// has drained, so a shorter limit would also cut off viewers on slow links.
// A stalled viewer never blocks the capture or other viewers either way: the
// hub only overwrites its one-frame buffer.
const streamWriteTimeout = 30 * time.Second

// streamRefusal is one 503 answer of /api/stream and when it is given.
type streamRefusal struct {
	err  error
	when string
}

// streamRefusals lists every refusal /api/stream answers. The getStream
// description is generated from it, so the document names exactly the codes
// the handler answers (pinned by TestStreamRefusals_AreTheHandlerAnswers).
//
//nolint:gochecknoglobals // fixed table, read-only
var streamRefusals = []streamRefusal{
	{errStreamNoDevice, "while the camera is offline"},
	{errStreamPrivacy, "while privacy is the intent"},
	{errStreamFFmpeg, "when ffmpeg is not installed"},
	{errStreamStart, "when ffmpeg cannot be started"},
	{errStreamPipe, "when the ffmpeg output cannot be opened"},
	{errStreamSilent, "when ffmpeg delivered no frame within 5 s"},
	{errStreamNotSupported, "when the connection cannot stream"},
	{errStreamShutdown, "while the daemon shuts down"},
}

// streamAdmission names the video device a capture may open, or the refusal
// that forbids streaming now.
func (d *Daemon) streamAdmission() (string, error) {
	device := d.videoDevice()
	if device == "" {
		return "", errStreamNoDevice
	}

	if d.cameraIsPrivacy() {
		return "", errStreamPrivacy
	}

	return device, nil
}

// openStreamSource starts the MJPEG byte source through the openStream seam.
func (d *Daemon) openStreamSource(ctx context.Context, device string) (*bufio.Reader, func(), error) {
	openStream := d.deps.openStream
	if openStream == nil {
		// Test daemons may leave the seam unset; production wiring is explicit.
		openStream = startFFmpegStreamSource
	}

	return openStream(ctx, device)
}

// frameHub returns the daemon's shared MJPEG capture, building it on first use.
func (d *Daemon) frameHub() *frameHub {
	d.hubOnce.Do(func() {
		d.hub = newFrameHub(frameHubConfig{
			cache:  &d.lastFrame,
			admit:  d.streamAdmission,
			open:   d.openStreamSource,
			events: d.streamEvents,
			// One encoder spawn per window bounds a reconnect burst; viewers
			// that arrive inside the window wait for the shared start.
			cooldown:  streamCooldownWindow,
			idleGrace: frameHubIdleGrace,
			// The firmware tracks only while it streams (NNTin/emeet-pixyd#12): write
			// the believed mode again once the capture delivers frames.
			streaming: d.notifyStreamLive,
		})
	})

	return d.hub
}

// notifyStreamLive runs the streamLive dependency, read at call time so a
// test may set it after the hub was built.
func (d *Daemon) notifyStreamLive() {
	if hook := d.deps.streamLive; hook != nil {
		hook()
	}
}

// streamEvents subscribes the hub to daemon state changes.
func (d *Daemon) streamEvents() (<-chan struct{}, func()) {
	if d.broadcaster == nil {
		return nil, func() {}
	}

	events := d.broadcaster.Subscribe()

	return events, func() { d.broadcaster.Unsubscribe(events) }
}

// handleStream serves /api/stream: one viewer of the shared capture. Viewers
// come and go independently; the capture (one ffmpeg) is shared by all.
func (s *webServer) handleStream(
	responseWriter http.ResponseWriter,
	request *http.Request,
) {
	ctx := request.Context()

	flusher, flushOk := responseWriter.(http.Flusher)
	if !flushOk {
		writeStreamError(responseWriter, errStreamNotSupported)

		return
	}

	hub := s.daemon.frameHub()

	sub, subErr := hub.Subscribe(ctx)
	if subErr != nil {
		if ctx.Err() == nil {
			writeStreamError(responseWriter, subErr)
		}

		return
	}

	defer hub.Unsubscribe(sub)

	responseWriter.Header().Set("Content-Type", "multipart/x-mixed-replace; boundary=frame")
	responseWriter.Header().Set("Cache-Control", "no-store")
	responseWriter.WriteHeader(http.StatusOK)
	flusher.Flush()

	streamStart := time.Now()

	defer func() {
		recordStreamDuration(ctx, time.Since(streamStart).Seconds())
	}()

	serveFrames(ctx, responseWriter, flusher, sub)
}

// serveFrames writes the subscriber's frames as multipart parts until the
// viewer leaves, a write fails, or the hub ends the stream (privacy, the
// camera gone, shutdown). A write wedged on a viewer that stopped reading is
// aborted in place by a past write deadline, both when the hub ends the
// stream and after streamWriteTimeout.
func serveFrames(ctx context.Context, viewer io.Writer, flusher http.Flusher, sub *frameSubscriber) {
	controller := viewerController(viewer)

	watchDone := make(chan struct{})
	defer close(watchDone)

	go func() {
		select {
		case <-sub.ended:
			abortViewerWrite(controller, "stream ended")
		case <-ctx.Done():
		case <-watchDone:
		}
	}()

	stalled := time.AfterFunc(streamWriteTimeout, func() {
		abortViewerWrite(controller, "viewer stalled")
	})
	// The opening boundary is the first body write: it sits under the same
	// watchdog as every part, so a viewer stalled from the first byte is
	// aborted too.
	_, openErr := io.WriteString(viewer, mjpegOpeningBoundary)
	if !stalled.Stop() || openErr != nil {
		return
	}

	flusher.Flush()

	// last is the newest frame this viewer got; it is re-sent, marked as a
	// repeat, whenever nothing new arrived for streamRepeatInterval.
	var last []byte

	keepalive := time.NewTicker(streamRepeatInterval)
	defer keepalive.Stop()

	for {
		var (
			frame  []byte
			repeat bool
		)

		select {
		case <-ctx.Done():
			return
		case <-sub.ended:
			return
		case frame = <-sub.frames:
			last = frame
		case <-keepalive.C:
			if last == nil {
				continue
			}

			frame, repeat = last, true
		}

		stalled.Reset(streamWriteTimeout)

		written := writeMJPEGPart(viewer, flusher, frame, repeat)

		// A fired timer has set a past deadline: the connection is done.
		if !stalled.Stop() || !written {
			return
		}

		if !repeat {
			keepalive.Reset(streamRepeatInterval)
		}
	}
}

// abortViewerWrite ends a wedged write with a past deadline. With the
// server-wide WriteTimeout disabled, nothing else can end it.
func abortViewerWrite(controller *http.ResponseController, why string) {
	if deadlineErr := controller.SetWriteDeadline(time.Now()); deadlineErr != nil {
		// The wedged write then ends with the client only.
		slog.Debug("stream write abort: set write deadline failed", "why", why, "err", deadlineErr)
	}
}

// viewerController returns the controller of the connection behind viewer.
// The logging middleware's httputil.ResponseRecorder has no Unwrap method, so
// a controller of the recorder itself could not set deadlines.
func viewerController(viewer io.Writer) *http.ResponseController {
	for {
		recorder, ok := viewer.(*httputil.ResponseRecorder)
		if !ok {
			break
		}

		viewer = recorder.ResponseWriter
	}

	responseWriter, ok := viewer.(http.ResponseWriter)
	if !ok {
		responseWriter = nil
	}

	return http.NewResponseController(responseWriter)
}

// mjpegOpeningBoundary starts the multipart body. Every part ends with the
// next boundary (mjpegPartEnd), so a viewer knows a part is complete the
// moment it is flushed: a browser renders a multipart part only once the
// boundary after it arrives, and with repeats held back that boundary could
// otherwise wait for the next new frame (with a static source, for ever).
const (
	mjpegOpeningBoundary = "--frame\r\n"
	mjpegPartEnd         = "\r\n--frame\r\n"
	// mjpegRepeatHeader marks a part that re-sends a frame the viewer
	// already has.
	mjpegRepeatHeader = "X-Frame-Repeat"
)

// streamRepeatInterval is how long a viewer may go without a part: the hub
// sends only new frames, so on a static scene nothing would flow at all. A
// browser shows a multipart image (and fires its load event) only once the
// part after it starts, so a viewer that got one frame and then silence would
// show nothing; re-sending the last frame, marked as a repeat, keeps every
// viewer current without counting a repeat as a capture.
const streamRepeatInterval = time.Second

// writeMJPEGPart writes one frame as a multipart part, closed by the next
// boundary, and flushes it. A repeat (the keepalive re-send of a frame the
// viewer already has) carries the part header mjpegRepeatHeader, so a
// consumer that counts captures can skip it. It reports false once the
// viewer's connection failed.
func writeMJPEGPart(viewer io.Writer, flusher http.Flusher, frame []byte, repeat bool) bool {
	marker := ""
	if repeat {
		marker = mjpegRepeatHeader + ": 1\r\n"
	}

	if _, headerErr := fmt.Fprintf(
		viewer,
		"Content-Type: image/jpeg\r\n%sContent-Length: %d\r\n\r\n",
		marker,
		len(frame),
	); headerErr != nil {
		return false
	}

	if _, writeErr := viewer.Write(frame); writeErr != nil {
		return false
	}

	if _, endErr := io.WriteString(viewer, mjpegPartEnd); endErr != nil {
		return false
	}

	flusher.Flush()

	return true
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
