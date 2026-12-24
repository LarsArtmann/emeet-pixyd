//go:build linux

package main

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"golang.org/x/sys/unix"
)

const hidrawSpecTimeout = 5 * time.Second

var (
	hidFifoAudioHead      = pixy.V2Head{cameraConfigPrefix, hidInterfaceAudio, audioConfigMarker, 0x04}
	hidFifoPushedModeHead = pixy.V2Head{cameraConfigPrefix, hidInterfaceTracking, 0x01, 0x01}
)

type hidFifoRecv struct {
	data []byte
	err  error
}

type hidFifoQuery struct {
	mode pixy.AudioMode
	err  error
}

func hidFifoPath() string {
	path := filepath.Join(GinkgoT().TempDir(), "hidraw0")
	Expect(unix.Mkfifo(path, 0o600)).To(Succeed())

	return path
}

func openHidrawFifoSide(path string, readOnly bool) *os.File {
	flags := os.O_RDWR
	if readOnly {
		flags = os.O_RDONLY | unix.O_NONBLOCK
	}

	side, err := os.OpenFile(path, flags, 0)
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(func() {
		_ = side.Close()
	})

	return side
}

func hidFifoPadded(report []byte) []byte {
	padded := make([]byte, hidBufSize)
	copy(padded, report)

	return padded
}

func hidFifoInputReport(head pixy.V2Head, payload ...byte) []byte {
	report := make([]byte, hidBufSize)
	copy(report, v2Response(head, payload...))
	report[5] = byte(len(payload))
	report[7] = byte(len(payload))

	return report
}

func sideReadReport(side *os.File) []byte {
	report := make([]byte, hidBufSize)
	Expect(side.SetReadDeadline(time.Now().Add(hidrawSpecTimeout))).To(Succeed())

	n, err := io.ReadFull(side, report)
	Expect(err).NotTo(HaveOccurred())
	Expect(n).To(Equal(hidBufSize))

	return report
}

func hidFifoDrained(side *os.File) bool {
	drained := false

	conn, err := side.SyscallConn()
	if err != nil {
		return drained
	}

	_ = conn.Control(func(fd uintptr) {
		pollFds := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN, Revents: 0}}
		n, pollErr := unix.Poll(pollFds, 0)
		drained = pollErr == nil && (n == 0 || pollFds[0].Revents&unix.POLLIN == 0)
	})

	return drained
}

func hidFifoStartRecv(side *os.File, dev HIDDevice, request []byte) chan hidFifoRecv {
	recv := make(chan hidFifoRecv, 1)
	go func() {
		data, err := dev.SendRecv(context.Background(), request)
		recv <- hidFifoRecv{data: data, err: err}
	}()

	Expect(sideReadReport(side)).To(Equal(hidFifoPadded(request)))

	return recv
}

func sideWriteReport(side *os.File, report []byte) {
	n, err := side.Write(report)
	Expect(err).NotTo(HaveOccurred())
	Expect(n).To(Equal(len(report)))
}

var _ = Describe("hidraw transport", func() {
	It("writes the 9-byte config report padded to 32 bytes and closes the device", func() {
		path := hidFifoPath()
		side := openHidrawFifoSide(path, true)
		dev := newHIDRawDevice(path)

		config := pixyConfig(hidInterfaceTracking, hidBytePrivacy)
		Expect(dev.Send(config)).To(Succeed())

		Expect(sideReadReport(side)).To(Equal(hidFifoPadded(config)))

		Expect(side.SetReadDeadline(time.Now().Add(hidrawSpecTimeout))).To(Succeed())
		_, err := side.Read(make([]byte, hidBufSize))
		Expect(err).To(MatchError(io.EOF))
	})

	It("writes the 4-byte commit report padded to 32 bytes and closes the device", func() {
		path := hidFifoPath()
		side := openHidrawFifoSide(path, true)
		dev := newHIDRawDevice(path)

		commit := pixyCommit(hidInterfaceAudio)
		Expect(dev.Send(commit)).To(Succeed())

		Expect(sideReadReport(side)).To(Equal(hidFifoPadded(commit)))

		Expect(side.SetReadDeadline(time.Now().Add(hidrawSpecTimeout))).To(Succeed())
		_, err := side.Read(make([]byte, hidBufSize))
		Expect(err).To(MatchError(io.EOF))
	})

	It("returns a 32-byte framed answer verbatim", func() {
		path := hidFifoPath()
		side := openHidrawFifoSide(path, false)
		dev := newHIDRawDevice(path)

		answer := hidFifoInputReport(hidFifoAudioHead, hidByteLive)
		recv := hidFifoStartRecv(side, dev, audioQueryRequest())

		sideWriteReport(side, answer)

		var got hidFifoRecv
		Eventually(recv, hidrawSpecTimeout).Should(Receive(&got))
		Expect(got.err).To(Succeed())
		Expect(got.data).To(Equal(answer))
	})

	It("returns a short read at the exact payload length", func() {
		path := hidFifoPath()
		side := openHidrawFifoSide(path, false)
		dev := newHIDRawDevice(path)

		answer := v2Response(hidFifoAudioHead, hidByteLive)
		Expect(answer).To(HaveLen(pixy.V2ResponsePayloadOffset + 1))

		recv := hidFifoStartRecv(side, dev, audioQueryRequest())

		sideWriteReport(side, answer)

		var got hidFifoRecv
		Eventually(recv, hidrawSpecTimeout).Should(Receive(&got))
		Expect(got.err).To(Succeed())
		Expect(got.data).To(Equal(answer))
	})

	It("skips a pushed frame and pairs the next well-formed answer", func() {
		path := hidFifoPath()
		side := openHidrawFifoSide(path, false)
		dev := newHIDRawDevice(path)

		query := make(chan hidFifoQuery, 1)
		go func() {
			mode, err := queryAudioOf(context.Background(), dev)
			query <- hidFifoQuery{mode: mode, err: err}
		}()

		Expect(sideReadReport(side)).To(Equal(hidFifoPadded(audioQueryRequest())))

		sideWriteReport(side, hidFifoInputReport(hidFifoPushedModeHead, hidBytePrivacy))
		Eventually(func() bool {
			return hidFifoDrained(side)
		}, hidrawSpecTimeout).Should(BeTrue())

		sideWriteReport(side, hidFifoInputReport(hidFifoAudioHead, hidByteLive))

		var got hidFifoQuery
		Eventually(query, hidrawSpecTimeout).Should(Receive(&got))
		Expect(got.err).To(Succeed())
		Expect(got.mode).To(Equal(pixy.AudioLive))
	})

	It("does not pair a lone frame whose head does not echo the request", func() {
		path := hidFifoPath()
		side := openHidrawFifoSide(path, false)
		dev := newHIDRawDevice(path)

		recv := hidFifoStartRecv(side, dev, audioQueryRequest())

		sideWriteReport(side, hidFifoInputReport(hidFifoPushedModeHead, hidBytePrivacy))

		var got hidFifoRecv
		Eventually(recv, hidrawSpecTimeout).Should(Receive(&got))
		Expect(got.err).NotTo(HaveOccurred())
		Expect(got.data).To(BeNil())
	})

	It("reports no response when the deadline passes without an answer", func() {
		path := hidFifoPath()
		dev := newHIDRawDevice(path)

		_, err := queryAudioOf(context.Background(), dev)
		Expect(errors.Is(err, errNoHIDResponse)).To(BeTrue())
		Expect(err.Error()).To(ContainSubstring("hid.query_no_response"))
	})
})
