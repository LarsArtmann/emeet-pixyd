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
	hidPairAudioHead      = pixy.V2Head{cameraConfigPrefix, hidInterfaceAudio, audioConfigMarker, 0x04}
	hidPairPushedModeHead = pixy.V2Head{cameraConfigPrefix, hidInterfaceTracking, 0x01, 0x01}
)

type hidPairRecv struct {
	data []byte
	err  error
}

type hidPairQuery struct {
	mode pixy.AudioMode
	err  error
}

func newHidPair() (string, HIDDevice, *os.File) {
	path := filepath.Join(GinkgoT().TempDir(), "hidraw0")

	fds, sockErr := unix.Socketpair(unix.AF_UNIX, unix.SOCK_SEQPACKET, 0)
	Expect(sockErr).NotTo(HaveOccurred())
	Expect(unix.SetNonblock(fds[0], true)).To(Succeed())
	Expect(unix.SetNonblock(fds[1], true)).To(Succeed())
	devEnd := os.NewFile(uintptr(fds[0]), "hidraw-spec-device")
	testEnd := os.NewFile(uintptr(fds[1]), "hidraw-spec-test")

	previous := hidrawOpen
	hidrawOpen = func(_ string, _ int, _ os.FileMode) (*os.File, error) { return devEnd, nil }
	DeferCleanup(func() {
		hidrawOpen = previous
		_ = devEnd.Close()
		_ = testEnd.Close()
	})

	return path, newHIDRawDevice(path), testEnd
}

func hidPairPadded(report []byte) []byte {
	padded := make([]byte, hidBufSize)
	copy(padded, report)

	return padded
}

func hidPairInputReport(head pixy.V2Head, payload ...byte) []byte {
	report := make([]byte, hidBufSize)
	copy(report, v2Response(head, payload...))
	report[5] = byte(len(payload))
	report[7] = byte(len(payload))

	return report
}

func testEndReadReport(testEnd *os.File) []byte {
	report := make([]byte, hidBufSize)
	Expect(testEnd.SetReadDeadline(time.Now().Add(hidrawSpecTimeout))).To(Succeed())

	n, err := io.ReadFull(testEnd, report)
	Expect(err).NotTo(HaveOccurred())
	Expect(n).To(Equal(hidBufSize))

	return report
}

func testEndWriteReport(testEnd *os.File, report []byte) {
	n, err := testEnd.Write(report)
	Expect(err).NotTo(HaveOccurred())
	Expect(n).To(Equal(len(report)))
}

func hidPairStartRecv(testEnd *os.File, dev HIDDevice, request []byte) chan hidPairRecv {
	recv := make(chan hidPairRecv, 1)

	go func() {
		data, err := dev.SendRecv(context.Background(), request)
		recv <- hidPairRecv{data: data, err: err}
	}()

	Expect(testEndReadReport(testEnd)).To(Equal(hidPairPadded(request)))

	return recv
}

var _ = Describe("hidraw transport", func() {
	It("writes the 9-byte config report padded to 32 bytes and closes the device", func() {
		_, dev, testEnd := newHidPair()

		config := pixyConfig(hidInterfaceTracking, hidBytePrivacy)
		Expect(dev.Send(config)).To(Succeed())

		Expect(testEndReadReport(testEnd)).To(Equal(hidPairPadded(config)))

		Expect(testEnd.SetReadDeadline(time.Now().Add(hidrawSpecTimeout))).To(Succeed())
		_, err := testEnd.Read(make([]byte, hidBufSize))
		Expect(err).To(MatchError(io.EOF))
	})

	It("writes the 4-byte commit report padded to 32 bytes and closes the device", func() {
		_, dev, testEnd := newHidPair()

		commit := pixyCommit(hidInterfaceAudio)
		Expect(dev.Send(commit)).To(Succeed())

		Expect(testEndReadReport(testEnd)).To(Equal(hidPairPadded(commit)))

		Expect(testEnd.SetReadDeadline(time.Now().Add(hidrawSpecTimeout))).To(Succeed())
		_, err := testEnd.Read(make([]byte, hidBufSize))
		Expect(err).To(MatchError(io.EOF))
	})

	It("returns a 32-byte framed answer verbatim", func() {
		_, dev, testEnd := newHidPair()

		answer := hidPairInputReport(hidPairAudioHead, hidByteLive)
		recv := hidPairStartRecv(testEnd, dev, audioQueryRequest())

		testEndWriteReport(testEnd, answer)

		var got hidPairRecv
		Eventually(recv, hidrawSpecTimeout).Should(Receive(&got))
		Expect(got.err).To(Succeed())
		Expect(got.data).To(Equal(answer))
	})

	It("returns a short read at the exact payload length", func() {
		_, dev, testEnd := newHidPair()

		answer := v2Response(hidPairAudioHead, hidByteLive)
		Expect(answer).To(HaveLen(pixy.V2ResponsePayloadOffset + 1))

		recv := hidPairStartRecv(testEnd, dev, audioQueryRequest())

		testEndWriteReport(testEnd, answer)

		var got hidPairRecv
		Eventually(recv, hidrawSpecTimeout).Should(Receive(&got))
		Expect(got.err).To(Succeed())
		Expect(got.data).To(Equal(answer))
	})

	It("skips a pushed frame and pairs the next well-formed answer", func() {
		_, dev, testEnd := newHidPair()

		query := make(chan hidPairQuery, 1)

		go func() {
			mode, err := queryAudioOf(context.Background(), dev)
			query <- hidPairQuery{mode: mode, err: err}
		}()

		Expect(testEndReadReport(testEnd)).To(Equal(hidPairPadded(audioQueryRequest())))

		testEndWriteReport(testEnd, hidPairInputReport(hidPairPushedModeHead, hidBytePrivacy))
		testEndWriteReport(testEnd, hidPairInputReport(hidPairAudioHead, hidByteLive))

		var got hidPairQuery
		Eventually(query, hidrawSpecTimeout).Should(Receive(&got))
		Expect(got.err).To(Succeed())
		Expect(got.mode).To(Equal(pixy.AudioLive))
	})

	It("does not pair a lone frame whose head does not echo the request", func() {
		_, dev, testEnd := newHidPair()

		recv := hidPairStartRecv(testEnd, dev, audioQueryRequest())

		testEndWriteReport(testEnd, hidPairInputReport(hidPairPushedModeHead, hidBytePrivacy))

		var got hidPairRecv
		Eventually(recv, hidrawSpecTimeout).Should(Receive(&got))
		Expect(got.err).NotTo(HaveOccurred())
		Expect(got.data).To(BeNil())
	})

	It("reports no response when the deadline passes without an answer", func() {
		_, dev, _ := newHidPair()

		_, err := queryAudioOf(context.Background(), dev)
		Expect(errors.Is(err, errNoHIDResponse)).To(BeTrue())
		Expect(err.Error()).To(ContainSubstring("hid.query_no_response"))
	})
})
