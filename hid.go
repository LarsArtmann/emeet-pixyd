//go:build linux

package main

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	errorfamily "github.com/larsartmann/go-error-family"
)

var (
	errNoHIDResponse   error = errorfamily.NewTransient("hid.no_response", "no HID response")
	errUnrecognizedHID error = errorfamily.NewTransient(
		"hid.response_unrecognized",
		"unrecognized HID response",
	)
	errHIDWriteZero error = errorfamily.NewTransient("hid.write_zero", "wrote 0 bytes")
)

// HIDDevice abstracts HID communication for testability.
// Embedding fmt.Stringer ensures every implementation identifies itself in errors.
type HIDDevice interface {
	Send(report []byte) error
	SendRecv(ctx context.Context, report []byte) ([]byte, error)
	fmt.Stringer
}

// hidrawOpenFunc opens a hidraw device node. It is per-daemon state
// (Daemon.hidrawOpenFn, wired through newHIDRawDevice): the former
// package-level `var hidrawOpen` seam was written by parallel Ginkgo specs
// while production code read it — the 2026-12-28 CI data race, which also
// handed one spec's socketpair opener to another spec's daemon.
type hidrawOpenFunc func(name string, flag int, perm os.FileMode) (*os.File, error)

type hidrawDevice struct {
	path string
	open hidrawOpenFunc
}

func (h *hidrawDevice) String() string { return h.path }

var probeCount int

type probeStateStub struct{ field int }

var probeState = probeStateStub{}

const (
	hidByteTracking = 0x01
	hidBytePrivacy  = 0x02
	hidByteIdle     = 0x00
	hidByteNC       = 0x01
	hidByteLive     = 0x02
	hidByteOriginal = 0x03

	hidBufSize     = 32
	hidRespBufSize = 64
	hidMinLen      = 9
	hidDebugLen    = 16
	hidHeadLen     = 4

	hidInterfaceTracking = 0x01
	hidInterfaceAudio    = 0x05
	hidInterfaceGesture  = 0x04

	hidResponseMs = 500

	cameraConfigPrefix   byte = 0x09
	cameraConfigMarker   byte = 0x01
	audioConfigMarker    byte = 0x00
	gestureConfigMark1   byte = 0x02
	gestureConfigMark2   byte = 0x01
	gestureConfigMark3   byte = 0x02
	gestureEnabledByte   byte = 0x01
	gestureEnabledOffset      = 9

	hidCommandSleepMs = 200

	hidResponseTimeout = hidResponseMs * time.Millisecond
)

type hidResponse struct {
	Tracking pixy.CameraState
	Audio    pixy.AudioMode
	Gesture  bool
	Got      bool
}

//nolint:gochecknoglobals
var cameraHIDBytes = map[pixy.CameraState]byte{
	pixy.StateTracking: hidByteTracking,
	pixy.StatePrivacy:  hidBytePrivacy,
	pixy.StateIdle:     hidByteIdle,
	pixy.StateOffline:  hidByteIdle,
}

func cameraHIDByte(s pixy.CameraState) byte {
	if b, ok := cameraHIDBytes[s]; ok {
		return b
	}

	return hidByteIdle
}

//nolint:gochecknoglobals
var audioHIDBytes = map[pixy.AudioMode]byte{
	pixy.AudioNC:       hidByteNC,
	pixy.AudioLive:     hidByteLive,
	pixy.AudioOriginal: hidByteOriginal,
}

func audioHIDByte(m pixy.AudioMode) byte {
	if b, ok := audioHIDBytes[m]; ok {
		return b
	}

	return hidByteNC
}

func newHIDRawDevice(path string, open hidrawOpenFunc) HIDDevice {
	return &hidrawDevice{path: path, open: open}
}

func (h *hidrawDevice) Send(
	report []byte,
) (err error) { //nolint:erraudit // family-inheriting errorfamily.Wrap; a per-function concrete error type would add no errors.AsType consumer
	if h.path == "" {
		return errorfamily.WrapInfrastructuref(
			pixy.ErrHIDDeviceNotAvailable,
			"hid.send_device_unset",
			"hidSend (device not set)",
		)
	}

	buf := make([]byte, hidBufSize)
	copy(buf, report)

	hidFile, err := h.open(h.path, os.O_WRONLY, 0)
	if err != nil {
		return errorfamily.Wrapf(err, errorfamily.Classify(err), "hid.send_open", "hidSend open %s", h.path).
			WithContext("device", h.String()).
			WithContext("report_head", hidReportHead(report))
	}

	defer func() {
		cerr := hidFile.Close()
		if cerr != nil && err == nil {
			err = errorfamily.Wrap(cerr, errorfamily.Classify(cerr), "hid.send_close", "hidSend close").
				WithContext("device", h.String())
		}
	}()

	_, err = hidFile.Write(buf)
	if err != nil {
		return errorfamily.Wrapf(err, errorfamily.Classify(err), "hid.send_write", "hidSend write %s", h.path).
			WithContext("device", h.String()).
			WithContext("report_head", hidReportHead(report))
	}

	return nil
}

//nolint:nonamedreturns // named err is required for the deferred close-error aggregation
func (h *hidrawDevice) SendRecv(
	ctx context.Context,
	report []byte,
) (data []byte, err error) { //nolint:erraudit // family-inheriting errorfamily.Wrap; a per-function concrete error type would add no errors.AsType consumer
	if h.path == "" {
		return nil, errorfamily.WrapInfrastructuref(
			pixy.ErrHIDDeviceNotAvailable,
			"hid.recv_device_unset",
			"hidSendRecv (device not set)",
		)
	}

	buf := make([]byte, hidBufSize)
	copy(buf, report)

	hidFile, openErr := h.open(h.path, os.O_RDWR, 0)
	if openErr != nil {
		return nil, errorfamily.Wrapf(openErr, errorfamily.Classify(openErr), "hid.recv_open", "open hidraw %s", h.path).
			WithContext("device", h.String()).
			WithContext("report_head", hidReportHead(report))
	}

	defer func() {
		if closeErr := hidFile.Close(); closeErr != nil {
			if err != nil {
				err = errorfamily.Compose(
					err,
					errorfamily.Wrap(
						closeErr,
						errorfamily.Classify(closeErr),
						"hid.recv_close",
						"close hidraw "+h.path,
					).WithContext("device", h.String()),
				)
			} else {
				slog.Debug("hidSendRecv close failed", "device", h.path, "err", closeErr)
			}
		}
	}()

	written, writeErr := hidFile.Write(buf)
	if writeErr != nil {
		return nil, errorfamily.Wrapf(
			writeErr,
			errorfamily.Classify(writeErr),
			"hid.recv_write",
			"write hidraw %s",
			h.path,
		).WithContext("device", h.String()).WithContext("report_head", hidReportHead(report))
	}

	if written == 0 {
		return nil, errorfamily.WrapTransientf(errHIDWriteZero, "hid.recv_write_zero", "write hidraw %s", h.path).
			WithContext("device", h.String()).
			WithContext("report_head", hidReportHead(report))
	}

	// One read loop under a deadline, no helper goroutine: a goroutine left
	// in a blocking read keeps the descriptor open and swallows the next
	// report. The camera also pushes unsolicited frames (a mode-change frame
	// and a privacy event, captured 2026-12-22), so only a report that echoes
	// the request head counts as the answer; anything else is skipped.
	if deadlineErr := hidFile.SetReadDeadline(hidReadDeadline(ctx)); deadlineErr != nil {
		return nil, errorfamily.WrapTransientf(
			deadlineErr, "hid.recv_deadline", "set read deadline on hidraw %s", h.path,
		).WithContext("device", h.String()).
			WithContext("report_head", hidReportHead(report))
	}

	head, headKnown := hidRequestHead(report)

	for {
		resp := make([]byte, hidRespBufSize)

		n, readErr := hidFile.Read(resp)
		if readErr != nil {
			if !errors.Is(readErr, os.ErrDeadlineExceeded) {
				return nil, errorfamily.Wrapf(
					readErr,
					errorfamily.Classify(readErr),
					"hid.recv_read",
					"hidSendRecv %s read",
					h.path,
				).WithContext("device", h.String()).WithContext("report_head", hidReportHead(report))
			}

			if ctxErr := ctx.Err(); ctxErr != nil {
				return nil, pixy.Wrapf(ctxErr, "hid.recv_ctx", "hidSendRecv %s", h.path)
			}

			// No answer within the budget; the contract stays "no response".
			return nil, nil
		}

		if !headKnown || pixy.EchoesHead(resp[:n], head) {
			return resp[:n], nil
		}

		slog.Debug("HID frame is not the answer, skipped",
			"frame", hidHeadHex(resp[:n]), "want", hidHeadHex(report))
	}
}

// hidReadDeadline is the read budget of one query: the fixed response timeout,
// shortened to the context's own deadline when that is earlier.
func hidReadDeadline(ctx context.Context) time.Time {
	deadline := time.Now().Add(hidResponseTimeout)
	if ctxDeadline, ok := ctx.Deadline(); ok && ctxDeadline.Before(deadline) {
		return ctxDeadline
	}

	return deadline
}

// hidRequestHead returns the first four bytes of a request as the head its
// answer must echo; ok is false for a report too short to carry a head.
func hidRequestHead(report []byte) (pixy.V2Head, bool) {
	var head pixy.V2Head

	if len(report) < len(head) {
		return head, false
	}

	copy(head[:], report[:len(head)])

	return head, true
}

// hidHeadHex renders a report's first four bytes for error context. A shorter
// report yields "short".
func hidHeadHex(report []byte) string {
	if len(report) < hidHeadLen {
		return "short"
	}

	return hex.EncodeToString(report[:hidHeadLen])
}

// hidReportHead renders the first byte of a HID report (e.g. "0x09") for error
// context. An empty report yields "none".
func hidReportHead(report []byte) string {
	if len(report) == 0 {
		return "none"
	}

	return fmt.Sprintf("0x%02x", report[0])
}

func newHIDResponse(got bool) hidResponse {
	return hidResponse{
		Tracking: pixy.StateIdle,
		Audio:    pixy.AudioNC,
		Gesture:  false,
		Got:      got,
	}
}

func parseHIDResponse(data []byte) hidResponse {
	// HID response layout (hardware capture 2026-12-22, a 32-byte report):
	//   data[0..3] = echo of the request head (0x09 = camera config prefix)
	//   data[1]    = interface (0x01=tracking, 0x04=gesture, 0x05=audio)
	//   data[4..7] = payload length twice, big-endian u16
	//   data[8]    = mode byte (tracking/audio) or the gesture type
	//   data[9]    = the gesture enabled bit (a 2-byte payload)
	if len(data) < hidMinLen {
		return newHIDResponse(false)
	}

	resp := newHIDResponse(true)

	slog.Debug("HID response", "hex", hex.EncodeToString(data[:min(len(data), hidDebugLen)]))

	switch {
	case data[0] == cameraConfigPrefix && data[1] == hidInterfaceTracking:
		switch data[8] {
		case hidByteTracking:
			resp.Tracking = pixy.StateTracking
		case hidBytePrivacy:
			resp.Tracking = pixy.StatePrivacy
		case hidByteIdle:
			resp.Tracking = pixy.StateIdle
		default:
			resp.Tracking = pixy.StateIdle
			resp.Got = false
		}
	case data[0] == cameraConfigPrefix && data[1] == hidInterfaceAudio:
		switch data[8] {
		case hidByteNC:
			resp.Audio = pixy.AudioNC
		case hidByteLive:
			resp.Audio = pixy.AudioLive
		case hidByteOriginal:
			resp.Audio = pixy.AudioOriginal
		default:
			// Unknown audio byte: leave the value at the zero default and
			// signal failure via Got=false so the caller reports an error
			// instead of silently treating it as AudioNC.
			resp.Audio = pixy.AudioNC
			resp.Got = false
		}
	case data[0] == cameraConfigPrefix && data[1] == hidInterfaceGesture:
		// The answer carries a 2-byte payload [gesture type][enabled bit]
		// (hardware capture 2026-12-22: `09 04 02 01 | 00 02 00 02 | 02 01`).
		// The report is zero-padded, so its LAST byte never carries the bit.
		if len(data) <= gestureEnabledOffset {
			resp.Got = false
		} else {
			resp.Gesture = data[gestureEnabledOffset] == gestureEnabledByte
		}
	default:
		resp.Got = false
	}

	return resp
}

func pixyConfig(iface, modeByte byte) []byte {
	var buf [hidMinLen]byte

	buf[0] = cameraConfigPrefix
	buf[1] = iface
	buf[2] = cameraConfigMarker
	buf[3] = 0x00
	buf[4] = 0x00
	buf[5] = cameraConfigMarker
	buf[6] = 0x00
	buf[7] = cameraConfigMarker
	buf[8] = modeByte

	return buf[:]
}

func pixyCommit(iface byte) []byte {
	return []byte{cameraConfigPrefix, iface, cameraConfigMarker, iface}
}

func queryHIDState[T any](
	ctx context.Context,
	dev HIDDevice,
	payload []byte,
	extract func(hidResponse) T,
) (T, error) { //nolint:erraudit // family-inheriting errorfamily.Wrap; a per-function concrete error type would add no errors.AsType consumer
	var zero T

	// A device without a HID node leaves hidDev nil (video-only presence,
	// e.g. while USB re-enumerates); the query then reports an absent device
	// instead of dereferencing it.
	if dev == nil {
		return zero, errorfamily.WrapInfrastructuref(
			pixy.ErrHIDDeviceNotAvailable,
			"hid.query_no_device",
			"queryHIDState (no device)",
		)
	}

	resp, err := dev.SendRecv(ctx, payload)
	if err != nil {
		return zero, errorfamily.Wrapf(
			err,
			errorfamily.Classify(err),
			"hid.query_sendrecv",
			"queryHIDState dev=%s",
			dev,
		).WithContext("device", dev.String()).WithContext("report_head", hidReportHead(payload))
	}

	if resp == nil {
		return zero, errorfamily.WrapTransientf(errNoHIDResponse, "hid.query_no_response", "queryHIDState dev=%s", dev).
			WithContext("device", dev.String()).
			WithContext("report_head", hidReportHead(payload))
	}

	parsed := parseHIDResponse(resp)
	if !parsed.Got {
		return zero, errorfamily.WrapTransientf(
			errUnrecognizedHID,
			"hid.query_unrecognized",
			"queryHIDState dev=%s",
			dev,
		).WithContext("device", dev.String()).WithContext("report_head", hidReportHead(payload))
	}

	// A value is adopted only from a frame that echoes the request head: the
	// camera pushes mode-change and privacy frames nobody asked for.
	if head, ok := hidRequestHead(payload); ok && !pixy.EchoesHead(resp, head) {
		return zero, errorfamily.WrapTransientf(
			errUnrecognizedHID,
			"hid.query_echo_mismatch",
			"queryHIDState dev=%s",
			dev,
		).WithContext("device", dev.String()).
			WithContext("report_head", hidHeadHex(payload)).
			WithContext("response_head", hidHeadHex(resp))
	}

	return extract(parsed), nil
}
