//go:build linux

package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"syscall"
	"time"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// Wire format of the live view, as a viewer depends on it.
const (
	// mjpegBoundary is the multipart boundary every part of the stream starts with.
	mjpegBoundary = "frame"
	// mjpegContentType is the content type every part of the stream announces.
	mjpegContentType = "image/jpeg"
	// mjpegSeparator is the carriage-return line-feed that ends header lines and every part.
	mjpegSeparator = "\r\n"
	// mjpegHeaderEnd is the blank line that closes a part header.
	mjpegHeaderEnd = "\r\n\r\n"
	// snapshotPath is the endpoint that serves the last frame outside the live view.
	snapshotPath = "/api/snapshot"
)

// Shape of the synthetic frames and of the streams the specs build from them.
const (
	// mjpegFrameCount is the number of frames the multi-frame specs pump.
	mjpegFrameCount = 3
	// singleFrame builds the stream of the single-frame spec.
	singleFrame = 1
	// firstFrameIndex addresses the first frame of a frame set.
	firstFrameIndex = 0
	// lastFrameIndex addresses the last frame of the multi-frame specs.
	lastFrameIndex = firstFrameIndex + mjpegFrameCount - 1
	// jpegMarkerLen is the byte length of a marker pair such as FF D8.
	jpegMarkerLen = 2
	// halved splits a frame in the middle of its payload.
	halved = 2
	// firstFrameTag starts the byte that tells the frames of a spec apart; every frame gets the next value.
	firstFrameTag = 0xA1
	// mjpegMinPayloadUnits is the payload length of the first frame; every further frame is one unit longer.
	mjpegMinPayloadUnits = 2
	// mjpegPayloadFiller opens a payload unit of a synthetic frame.
	mjpegPayloadFiller = 0x5A
	// mjpegStuffedZero follows the marker byte inside a payload, the way entropy-coded JPEG data escapes 0xFF.
	mjpegStuffedZero = 0x00
	// mjpegGarbage is what a noisy source writes around its frames: marker bytes, but no start-of-image pair.
	mjpegGarbage = "\x00\x7f\xff\x00\xff\xff\xff\xd9"
	// mjpegOnce is how often each frame must occur in what the viewer received.
	mjpegOnce = 1
	// noBytes is what a pump that never started consumed and wrote.
	noBytes = 0
	// mjpegOneByteInto is how far a cut lands into the stretch of a part it targets.
	mjpegOneByteInto = 1
	// neverBreaks is the breaksAfter of a viewer whose connection holds.
	neverBreaks = 0
)

// Stretches of one stream part, as targets for a connection that breaks.
const (
	// mjpegSegmentHeader is the part header.
	mjpegSegmentHeader = iota
	// mjpegSegmentBody is the frame itself.
	mjpegSegmentBody
	// mjpegSegmentSeparator is the line break after the frame.
	mjpegSegmentSeparator
)

// Stand-ins for the ffmpeg process of a stream, and the bounds of the shutdown specs.
const (
	// shellBinary runs the stand-in scripts.
	shellBinary = "sh"
	// shellScriptFlag hands shellBinary its script.
	shellScriptFlag = "-c"
	// sleepBinary is the stand-in that keeps running until it is terminated.
	sleepBinary = "sleep"
	// standInSleepSeconds is how long a stand-in sleeps: far longer than any spec lasts.
	standInSleepSeconds = "30"
	// readyLine is what a stand-in prints once its script is running.
	readyLine = "ready\n"
	// ignoreSIGTERMScript ignores SIGTERM like a wedged ffmpeg would, announces itself, and then sleeps.
	ignoreSIGTERMScript = "trap '' TERM; echo ready; exec " + sleepBinary + " " + standInSleepSeconds
	// exitScript announces itself and exits with status zero at once.
	exitScript = "echo ready; exit 0"
	// shutdownHangSlack is how much longer than the shutdown timeout a shutdown may take.
	shutdownHangSlack = 10 * time.Second
	// specShutdownTimeout is the SIGTERM grace the shutdown specs inject.
	specShutdownTimeout = 150 * time.Millisecond
	// specKillGrace is the post-SIGKILL grace the shutdown specs inject.
	specKillGrace = 200 * time.Millisecond
	// existenceProbe is the signal that only reports whether a process still exists.
	existenceProbe = 0
)

// errViewerDisconnected stands in for the transport failure of a viewer whose
// connection broke.
var errViewerDisconnected = errors.New("stream viewer went away")

// errSourceFailed stands in for the read error of an ffmpeg stdout pipe that
// failed instead of reaching its end.
var errSourceFailed = errors.New("stream source failed")

// specJPEGFrame builds synthetic frame index: it starts with the start-of-image
// pair, ends with the end-of-image pair, and carries payload with a stuffed
// marker pair (FF 00). Its tag and its length, both derived from index, tell it
// apart from the other frames.
func specJPEGFrame(index int) []byte {
	frame := []byte{jpegMarker, jpegSOI}

	for range mjpegMinPayloadUnits + index {
		frame = append(frame, mjpegPayloadFiller, jpegMarker, mjpegStuffedZero, byte(firstFrameTag+index))
	}

	return append(frame, jpegMarker, jpegEOI)
}

// specJPEGFrames builds the first count synthetic frames.
func specJPEGFrames(count int) [][]byte {
	frames := make([][]byte, 0, count)

	for index := range count {
		frames = append(frames, specJPEGFrame(index))
	}

	return frames
}

// frameStart keeps the first half of synthetic frame index: its start-of-image
// pair and part of its payload.
func frameStart(index int) []byte {
	frame := specJPEGFrame(index)

	return frame[:len(frame)/halved]
}

// frameWithoutEndMarker drops the end-of-image pair from synthetic frame index.
func frameWithoutEndMarker(index int) []byte {
	frame := specJPEGFrame(index)

	return frame[:len(frame)-jpegMarkerLen]
}

// frameWithDanglingMarker drops only the end-of-image byte, so that synthetic
// frame index ends on a lone marker byte.
func frameWithDanglingMarker(index int) []byte {
	return slices.Concat(frameWithoutEndMarker(index), []byte{jpegMarker})
}

// mjpegPart renders the part header a viewer expects ahead of a frame: the
// JPEG content type, the frame's byte length, and the blank line that ends
// the header. The boundary that opens the part closed the part before it (or
// opened the body).
func mjpegPart(frame []byte) string {
	return "Content-Type: " + mjpegContentType + mjpegSeparator +
		"Content-Length: " + strconv.Itoa(len(frame)) + mjpegHeaderEnd
}

// mjpegClosingBoundary ends every part: the separator and the next boundary,
// so the viewer knows the part is complete as soon as it is flushed.
const mjpegClosingBoundary = mjpegSeparator + "--" + mjpegBoundary + mjpegSeparator

// mjpegStream renders the bytes a viewer expects for frames after the opening
// boundary: one part per frame, each closed by the next boundary.
func mjpegStream(frames [][]byte) []byte {
	var stream []byte

	for _, frame := range frames {
		stream = append(stream, mjpegPart(frame)...)
		stream = append(stream, frame...)
		stream = append(stream, mjpegClosingBoundary...)
	}

	return stream
}

// mjpegInput renders what a stand-in ffmpeg writes for frames: the frames back to back.
func mjpegInput(frames [][]byte) []byte {
	return slices.Concat(frames...)
}

// mjpegFlushOffsets returns, for each frame, how many stream bytes a viewer has
// received once that frame's part is complete: the pump must flush exactly there.
func mjpegFlushOffsets(frames [][]byte) []int {
	if len(frames) == 0 {
		return nil
	}

	offsets := make([]int, 0, len(frames))
	received := 0

	for _, frame := range frames {
		received += len(mjpegPart(frame)) + len(frame) + len(mjpegClosingBoundary)
		offsets = append(offsets, received)
	}

	return offsets
}

// mjpegCut returns the stream offset one byte into the given stretch of the
// given frame's part: a connection that breaks there fails exactly that write.
// The closing boundary counts as the stretch after the frame, so a cut there
// lands on its first byte.
func mjpegCut(frames [][]byte, frameIndex int, segment int) int {
	frame := frames[frameIndex]
	cut := len(mjpegStream(frames[:frameIndex])) + len(mjpegPart(frame))

	if segment != mjpegSegmentHeader {
		cut += len(frame)
	}

	return cut + mjpegOneByteInto
}

// streamViewer is the viewer's end of the stream: it keeps every byte the pump
// delivered, notes after how many bytes each flush landed, and, once it has
// accepted breaksAfter bytes, fails every further write the way a closed
// connection does. It is the pump's writer and flusher at once.
type streamViewer struct {
	breaksAfter int
	onFlush     func()

	written   []byte
	flushedAt []int
	calls     int
	afterFail int
	failed    bool
}

// Write accepts chunk while the connection lasts and fails for good at the
// first byte beyond it.
func (viewer *streamViewer) Write(chunk []byte) (int, error) {
	viewer.calls++

	if viewer.failed {
		viewer.afterFail++

		return 0, errViewerDisconnected
	}

	accepted := len(chunk)

	if viewer.breaksAfter > neverBreaks {
		accepted = min(accepted, viewer.breaksAfter-len(viewer.written))
	}

	viewer.written = append(viewer.written, chunk[:accepted]...)

	if accepted < len(chunk) {
		viewer.failed = true

		return accepted, errViewerDisconnected
	}

	return accepted, nil
}

// Flush records where the flush landed and runs the hook, if any.
func (viewer *streamViewer) Flush() {
	viewer.flushedAt = append(viewer.flushedAt, len(viewer.written))

	if viewer.onFlush != nil {
		viewer.onFlush()
	}
}

// failingReader delivers its bytes and then fails every read with err, the way
// a pipe reports an error instead of its end.
type failingReader struct {
	data []byte
	err  error
}

// Read hands out what is left of the data, then the error.
func (reader *failingReader) Read(buffer []byte) (int, error) {
	if len(reader.data) == 0 {
		return 0, reader.err
	}

	copied := copy(buffer, reader.data)
	reader.data = reader.data[copied:]

	return copied, nil
}

// framePump is the frame pump wired to an in-memory source and a viewer, on a
// daemon of its own.
type framePump struct {
	daemon *Daemon
	server *webServer
	reader *bufio.Reader
	viewer *streamViewer
}

// newFramePump builds the pump over source, which stands in for ffmpeg's
// stdout, for a viewer.
func newFramePump(source io.Reader, viewer *streamViewer) *framePump {
	GinkgoHelper()

	daemon := newSpecDaemon(pixy.DesiredIdle, testVideoDev, testHIDDev)

	return &framePump{
		daemon: daemon,
		server: &webServer{daemon: daemon},
		reader: bufio.NewReader(source),
		viewer: viewer,
	}
}

// newViewerPump builds the pump over input for a viewer whose connection holds.
func newViewerPump(input []byte) *framePump {
	GinkgoHelper()

	return newFramePump(bytes.NewReader(input), &streamViewer{})
}

// run pumps until the pump returns on its own.
func (pump *framePump) run(ctx context.Context) {
	GinkgoHelper()

	// The two production halves of the stream, composed synchronously: the
	// capture pump publishes each frame through the hub (which caches it),
	// and the viewer's writer sends it as a multipart part.
	hub := pump.daemon.frameHub()

	pumpFrames(ctx, pump.reader, func(frame []byte) bool {
		if !hub.publish(nil, frame) {
			return false
		}

		return writeMJPEGPart(pump.viewer, pump.viewer, frame, false)
	})
}

// expectDelivered asserts that the viewer received exactly frames, each once
// and as a part of its own that ends in a flush, and that the daemon cached the
// last of them.
func (pump *framePump) expectDelivered(frames [][]byte) {
	GinkgoHelper()

	Expect(pump.viewer.written).To(Equal(mjpegStream(frames)))
	Expect(pump.viewer.flushedAt).To(Equal(mjpegFlushOffsets(frames)))

	for index, frame := range frames {
		Expect(bytes.Count(pump.viewer.written, frame)).To(Equal(mjpegOnce), "frame %d", index)
	}

	if len(frames) == 0 {
		Expect(pump.viewer.calls).To(BeZero())
		Expect(pump.daemon.lastFrame.Get()).To(BeEmpty())

		return
	}

	Expect(pump.daemon.lastFrame.Get()).To(Equal(frames[len(frames)-1]))
}

// expectConsumed fails the spec unless the pump took exactly want bytes from source.
func expectConsumed(source *bytes.Reader, reader *bufio.Reader, want int) {
	GinkgoHelper()

	Expect(int(source.Size()) - source.Len() - reader.Buffered()).To(Equal(want))
}

// ffmpegStandIn is a benign stand-in for the ffmpeg process a stream owns. It is
// built the way the stream handler builds ffmpeg: bound to the context of the
// request, with a stdout and a stderr pipe. A command bound to a context reports
// its shutdown through a channel that only one Wait can take, so a stand-in
// built any other way would shut down differently from the real process.
type ffmpegStandIn struct {
	cmd    *exec.Cmd
	stdout io.ReadCloser
}

// startStandIn starts the stand-in command and registers the kill that makes
// sure it outlives no spec, however the spec ends.
func startStandIn(name string, args ...string) *ffmpegStandIn {
	GinkgoHelper()

	cmd := exec.CommandContext(GinkgoT().Context(), name, args...)

	stdout, err := cmd.StdoutPipe()
	Expect(err).NotTo(HaveOccurred())

	_, err = cmd.StderrPipe()
	Expect(err).NotTo(HaveOccurred())

	Expect(cmd.Start()).To(Succeed())
	DeferCleanup(func() { _ = syscall.Kill(cmd.Process.Pid, syscall.SIGKILL) })

	return &ffmpegStandIn{cmd: cmd, stdout: stdout}
}

// pid is the process id of the stand-in.
func (standIn *ffmpegStandIn) pid() int {
	return standIn.cmd.Process.Pid
}

// awaitReady blocks until the stand-in announced itself, which its script only
// does once its signal handling is in place.
func (standIn *ffmpegStandIn) awaitReady() {
	GinkgoHelper()

	line, err := bufio.NewReader(standIn.stdout).ReadString('\n')
	Expect(err).NotTo(HaveOccurred())
	Expect(line).To(Equal(readyLine))
}

// awaitExit blocks until the stand-in's stdout closed, which happens once the
// process exited, and checks that the script ran to its end.
func (standIn *ffmpegStandIn) awaitExit() {
	GinkgoHelper()

	output, err := io.ReadAll(standIn.stdout)
	Expect(err).NotTo(HaveOccurred())
	Expect(string(output)).To(Equal(readyLine))
}

// shutDown runs the shutdown with the specs' short injected graces on the
// command in the background and returns how long it took, failing the spec if
// it has not returned within the hang bound.
func shutDown(cmd *exec.Cmd) time.Duration {
	GinkgoHelper()

	returned := make(chan struct{})
	startedAt := time.Now()

	go func() {
		defer close(returned)

		cleanupFFmpegTimeouts(cmd, specShutdownTimeout, specKillGrace)
	}()

	Eventually(returned, specShutdownTimeout+shutdownHangSlack).Should(
		BeClosed(),
		"cleanupFFmpeg must return once it killed and reaped the process",
	)

	return time.Since(startedAt)
}

// terminationSignal reports the signal the reaped process died from.
func terminationSignal(state *os.ProcessState) syscall.Signal {
	GinkgoHelper()

	status, ok := state.Sys().(syscall.WaitStatus)
	Expect(ok).To(BeTrue())

	return status.Signal()
}

// expectProcessGone fails the spec unless the process is gone for good: an
// exited process that was not reaped would still answer the probe as a zombie.
func expectProcessGone(pid int) {
	GinkgoHelper()

	Expect(syscall.Kill(pid, existenceProbe)).To(MatchError(syscall.ESRCH))
}

var _ = Describe("MJPEG frame pump", func() {
	Context("when the source delivers complete frames", func() {
		DescribeTable("writes each frame exactly once, as a part of its own that ends in a flush",
			func(frames [][]byte) {
				pump := newViewerPump(mjpegInput(frames))

				pump.run(GinkgoT().Context())

				pump.expectDelivered(frames)
			},
			Entry("for a single frame", specJPEGFrames(singleFrame)),
			Entry("for several frames of different lengths", specJPEGFrames(mjpegFrameCount)),
		)

		It("serves the last pumped frame from the snapshot endpoint", func() {
			frames := specJPEGFrames(mjpegFrameCount)
			pump := newViewerPump(mjpegInput(frames))
			server := specWebServer(pump.daemon)

			Expect(specGet(server, snapshotPath).Status).To(Equal(http.StatusServiceUnavailable))

			pump.run(GinkgoT().Context())

			snapshot := specGet(server, snapshotPath)
			Expect(snapshot.Status).To(Equal(http.StatusOK))
			Expect(snapshot.Header.Get("Content-Type")).To(Equal(mjpegContentType))
			Expect(snapshot.Body).To(Equal(string(frames[len(frames)-1])))
		})
	})

	Context("when the source writes garbage around its frames", func() {
		DescribeTable("skips the garbage ahead of the first start marker",
			func(garbage []byte) {
				frames := specJPEGFrames(mjpegFrameCount)
				pump := newViewerPump(slices.Concat(garbage, mjpegInput(frames)))

				pump.run(GinkgoT().Context())

				pump.expectDelivered(frames)
			},
			Entry("of plain bytes", []byte("this is not a jpeg")),
			Entry("of a lone marker byte", []byte{jpegMarker, mjpegStuffedZero}),
			Entry("of a run of marker bytes", []byte{jpegMarker, jpegMarker, jpegMarker}),
			Entry("of an end-of-image pair", []byte{jpegMarker, jpegEOI}),
			Entry("of everything at once", []byte(mjpegGarbage)),
		)

		It("skips the garbage between the frames as well", func() {
			frames := specJPEGFrames(mjpegFrameCount)
			input := slices.Concat([]byte(mjpegGarbage), frames[firstFrameIndex])

			for _, frame := range frames[singleFrame:] {
				input = slices.Concat(input, []byte(mjpegGarbage), frame)
			}

			pump := newViewerPump(input)

			pump.run(GinkgoT().Context())

			pump.expectDelivered(frames)
		})
	})

	Context("when the source ends without a closing marker", func() {
		DescribeTable("delivers only the frames that were complete",
			func(remainder []byte, completeFrames int) {
				frames := specJPEGFrames(mjpegFrameCount)
				pump := newViewerPump(slices.Concat(mjpegInput(frames[:completeFrames]), remainder))

				pump.run(GinkgoT().Context())

				pump.expectDelivered(frames[:completeFrames])
			},
			Entry("for an empty source", nil, firstFrameIndex),
			Entry("for garbage without a start marker", []byte(mjpegGarbage), firstFrameIndex),
			Entry("for a start marker with nothing after it", []byte{jpegMarker, jpegSOI}, firstFrameIndex),
			Entry("for a start marker followed by a lone marker byte", []byte{jpegMarker, jpegSOI, jpegMarker},
				firstFrameIndex),
			Entry("for a frame without its end marker", frameWithoutEndMarker(firstFrameIndex), firstFrameIndex),
			Entry("for a frame that ends on a lone marker byte", frameWithDanglingMarker(firstFrameIndex),
				firstFrameIndex),
			Entry("for a complete frame followed by one without its end marker",
				frameWithoutEndMarker(lastFrameIndex), singleFrame),
			Entry("for a complete frame followed by garbage", []byte(mjpegGarbage), singleFrame),
		)
	})

	Context("when the source fails with a read error", func() {
		DescribeTable("returns cleanly, keeping only the frames that were complete",
			func(delivered []byte, completeFrames int) {
				frames := specJPEGFrames(mjpegFrameCount)
				source := io.MultiReader(
					bytes.NewReader(slices.Concat(mjpegInput(frames[:completeFrames]), delivered)),
					&failingReader{err: errSourceFailed},
				)
				pump := newFramePump(source, &streamViewer{})

				pump.run(GinkgoT().Context())

				pump.expectDelivered(frames[:completeFrames])
			},
			Entry("when it fails before the first start marker", nil, firstFrameIndex),
			Entry("when it fails right after a start marker", []byte{jpegMarker, jpegSOI}, firstFrameIndex),
			Entry("when it fails inside the first frame", frameStart(firstFrameIndex), firstFrameIndex),
			Entry("when it fails inside a later frame", frameWithoutEndMarker(lastFrameIndex), singleFrame),
		)
	})

	Context("when the viewer's request is cancelled", func() {
		It("writes nothing if the request was cancelled up front", func() {
			frames := specJPEGFrames(mjpegFrameCount)
			source := bytes.NewReader(mjpegInput(frames))
			pump := newFramePump(source, &streamViewer{})
			ctx, cancel := context.WithCancel(GinkgoT().Context())
			cancel()

			pump.run(ctx)

			pump.expectDelivered(nil)
			expectConsumed(source, pump.reader, noBytes)
		})

		It("stops after the first frame when its flush cancels the request", func() {
			frames := specJPEGFrames(mjpegFrameCount)
			source := bytes.NewReader(mjpegInput(frames))
			ctx, cancel := context.WithCancel(GinkgoT().Context())
			DeferCleanup(cancel)

			pump := newFramePump(source, &streamViewer{onFlush: cancel})

			pump.run(ctx)

			pump.expectDelivered(frames[:singleFrame])
			expectConsumed(source, pump.reader, len(frames[firstFrameIndex]))
		})
	})

	Context("when the viewer's connection breaks", func() {
		DescribeTable("stops at the first failed write and delivers no further frame",
			func(frameIndex int, segment int) {
				frames := specJPEGFrames(mjpegFrameCount)
				viewer := &streamViewer{breaksAfter: mjpegCut(frames, frameIndex, segment)}
				pump := newFramePump(bytes.NewReader(mjpegInput(frames)), viewer)

				pump.run(GinkgoT().Context())

				Expect(viewer.failed).To(BeTrue())
				Expect(viewer.written).To(Equal(mjpegStream(frames)[:viewer.breaksAfter]))
				Expect(viewer.afterFail).To(BeZero())
				Expect(viewer.flushedAt).To(Equal(mjpegFlushOffsets(frames[:frameIndex])))
			},
			Entry("in the header of the first part", firstFrameIndex, mjpegSegmentHeader),
			Entry("in the first frame", firstFrameIndex, mjpegSegmentBody),
			Entry("in the separator after the first frame", firstFrameIndex, mjpegSegmentSeparator),
			Entry("in the header of the last part", lastFrameIndex, mjpegSegmentHeader),
			Entry("in the last frame", lastFrameIndex, mjpegSegmentBody),
			Entry("in the separator after the last frame", lastFrameIndex, mjpegSegmentSeparator),
		)
	})
})

var _ = Describe("ffmpeg shutdown", func() {
	Context("when the command was never started", func() {
		It("returns without panicking and leaves the command untouched", func() {
			cmd := exec.Command(sleepBinary, standInSleepSeconds)

			Expect(func() { cleanupFFmpeg(cmd) }).NotTo(Panic())

			Expect(cmd.Process).To(BeNil())
			Expect(cmd.ProcessState).To(BeNil())
		})
	})

	Context("when the process is running", func() {
		It("terminates it and has reaped it once it returns", func() {
			standIn := startStandIn(sleepBinary, standInSleepSeconds)

			elapsed := shutDown(standIn.cmd)

			Expect(elapsed).To(BeNumerically("<", specShutdownTimeout))
			Expect(standIn.cmd.ProcessState).NotTo(BeNil())
			Expect(terminationSignal(standIn.cmd.ProcessState)).To(Equal(syscall.SIGTERM))
			expectProcessGone(standIn.pid())
		})
	})

	Context("when the process has already exited on its own", func() {
		It("reaps it without waiting for the shutdown timeout", func() {
			standIn := startStandIn(shellBinary, shellScriptFlag, exitScript)
			standIn.awaitExit()

			elapsed := shutDown(standIn.cmd)

			Expect(elapsed).To(BeNumerically("<", specShutdownTimeout))
			Expect(standIn.cmd.ProcessState).NotTo(BeNil())
			Expect(standIn.cmd.ProcessState.Exited()).To(BeTrue())
			expectProcessGone(standIn.pid())
		})
	})

	Context("when the process ignores SIGTERM", func() {
		It("kills it after the shutdown timeout and reaps it without hanging", func() {
			standIn := startStandIn(shellBinary, shellScriptFlag, ignoreSIGTERMScript)
			standIn.awaitReady()

			elapsed := shutDown(standIn.cmd)

			Expect(elapsed).To(BeNumerically(">=", specShutdownTimeout))
			expectProcessGone(standIn.pid())
		})
	})
})
