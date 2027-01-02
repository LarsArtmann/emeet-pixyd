package pixy_test

import (
	"context"
	"errors"
	"net"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	pixy "github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	// chanCapacity lets server handlers record observations without blocking.
	chanCapacity = 4
	// longReplyLength overflows one client chunk so the reply spans reads.
	longReplyLength = 2 * pixy.ConnBufSize
	// paddedReply is the untrimmed answer of the trimming scenario.
	paddedReply = "  tracking \n"
	// sequentialReplyPrefix introduces the answer of each successive connection.
	sequentialReplyPrefix = "reply "

	firstCommand  = "first-command"
	secondCommand = "second-command"
	firstReply    = sequentialReplyPrefix + "0"
	secondReply   = sequentialReplyPrefix + "1"
)

// errStubDeadline is the failure the deadline stub always reports.
var errStubDeadline = errors.New("stub deadline refused")

// deadlineStub implements net.Conn with a SetDeadline method that refuses
// every deadline; the embedded interface itself is never called.
type deadlineStub struct {
	net.Conn
}

// SetDeadline always fails with the stub error.
func (stub deadlineStub) SetDeadline(time.Time) error {
	return errStubDeadline
}

var _ = Describe("Control-socket command client", func() {
	Context("when the daemon answers", func() {
		It("delivers the command text to the daemon verbatim", func() {
			received := make(chan string, chanCapacity)

			socketPath := startListener(readerServer(received, "ok"))

			reply, sendErr := pixy.SendCommand(GinkgoT().Context(), socketPath, "tracking on")

			Expect(sendErr).NotTo(HaveOccurred())
			Expect(reply).To(Equal("ok"))
			Eventually(received).Should(Receive(Equal("tracking on")))
		})

		It("returns the daemon reply trimmed of surrounding whitespace", func() {
			received := make(chan string, chanCapacity)

			socketPath := startListener(readerServer(received, paddedReply))

			reply, sendErr := pixy.SendCommand(GinkgoT().Context(), socketPath, "status")

			Expect(sendErr).NotTo(HaveOccurred())
			Expect(reply).To(Equal("tracking"))
		})

		It("delivers a reply longer than one buffer in full", func() {
			received := make(chan string, chanCapacity)

			socketPath := startListener(readerServer(received, strings.Repeat("x", longReplyLength)))

			reply, sendErr := pixy.SendCommand(GinkgoT().Context(), socketPath, "status")

			Expect(sendErr).NotTo(HaveOccurred())
			Expect(reply).To(HaveLen(longReplyLength))
			Expect(reply).To(Equal(strings.Repeat("x", longReplyLength)))
		})

		It("opens a fresh connection for every command on the same socket path", func() {
			received := make(chan string, chanCapacity)

			socketPath := startListener(numberedServer(received))

			first, firstErr := pixy.SendCommand(GinkgoT().Context(), socketPath, firstCommand)

			Expect(firstErr).NotTo(HaveOccurred())
			Expect(first).To(Equal(firstReply))

			second, secondErr := pixy.SendCommand(GinkgoT().Context(), socketPath, secondCommand)

			Expect(secondErr).NotTo(HaveOccurred())
			Expect(second).To(Equal(secondReply))

			Eventually(received).Should(Receive(Equal(firstCommand)))
			Eventually(received).Should(Receive(Equal(secondCommand)))
		})
	})

	Context("when the call cannot complete", func() {
		It("fails with the dial code for a missing socket path", func() {
			socketPath := filepath.Join(GinkgoT().TempDir(), "pixy-absent.sock")

			_, sendErr := pixy.SendCommand(GinkgoT().Context(), socketPath, "status")

			Expect(sendErr).To(MatchError(ContainSubstring("ipc.dial")))
		})

		It("fails instead of hanging when the context is already cancelled", func() {
			socketPath := startListener(func(_ net.Conn) {})

			callCtx, cancel := context.WithCancel(GinkgoT().Context())

			cancel()

			reply, sendErr := pixy.SendCommand(callCtx, socketPath, "status")

			Expect(sendErr).To(MatchError(ContainSubstring("ipc.dial")))
			Expect(reply).To(BeEmpty())
		})

		It("fails with the read code when the daemon closes without replying", func() {
			// Consuming the command first makes the close deterministic: the
			// client has finished writing by the time the connection drops.
			socketPath := startListener(func(conn net.Conn) {
				buffer := make([]byte, pixy.ConnBufSize)

				_, _ = conn.Read(buffer)
			})

			_, sendErr := pixy.SendCommand(GinkgoT().Context(), socketPath, "status")

			Expect(sendErr).To(MatchError(ContainSubstring("ipc.read")))
		})

		It("fails instead of truncating when the reply exceeds the size cap", func() {
			received := make(chan string, chanCapacity)

			oversizedReply := strings.Repeat("x", pixy.MaxConnResponseSize+1)

			socketPath := startListener(readerServer(received, oversizedReply))

			reply, sendErr := pixy.SendCommand(GinkgoT().Context(), socketPath, "status")

			Expect(sendErr).To(MatchError(pixy.ErrConnResponseTooLarge))
			Expect(sendErr).To(MatchError(ContainSubstring("ipc.read")))
			Expect(reply).To(BeEmpty())
		})
	})

	Context("when a deadline is set", func() {
		It("wraps a refused deadline with the deadline code", func() {
			deadlineErr := pixy.SetDeadline(deadlineStub{}, pixy.DefaultWriteTimeout)

			Expect(deadlineErr).To(MatchError(ContainSubstring("ipc.deadline")))
		})

		It("sets a deadline on a real connection", func() {
			socketPath := startListener(func(conn net.Conn) {
				buffer := make([]byte, pixy.ConnBufSize)

				_, _ = conn.Read(buffer)
			})

			dialer := net.Dialer{}

			conn, dialErr := dialer.DialContext(GinkgoT().Context(), "unix", socketPath)

			Expect(dialErr).NotTo(HaveOccurred())
			Expect(pixy.SetDeadline(conn, pixy.DefaultWriteTimeout)).To(Succeed())

			Expect(conn.Close()).To(Succeed())
		})
	})
})

// startListener listens on a fresh socket path inside a per-spec temporary
// directory, serves every accepted connection through the handler, and
// returns the path. DeferCleanup closes the listener after the spec, which
// ends the accept loop once the running handler returns.
func startListener(handler func(conn net.Conn)) string {
	socketPath := filepath.Join(GinkgoT().TempDir(), "pixy-control.sock")

	listener, listenErr := (&net.ListenConfig{}).Listen(GinkgoT().Context(), "unix", socketPath)

	Expect(listenErr).NotTo(HaveOccurred())

	DeferCleanup(func() {
		_ = listener.Close()
	})

	go func() {
		for {
			conn, acceptErr := listener.Accept()
			if acceptErr != nil {
				return
			}

			handler(conn)

			_ = conn.Close()
		}
	}()

	return socketPath
}

// readerServer reads one command from each connection, reports it on record,
// and answers with the given reply.
func readerServer(record chan<- string, reply string) func(conn net.Conn) {
	return func(conn net.Conn) {
		buffer := make([]byte, pixy.ConnBufSize)

		count, readErr := conn.Read(buffer)
		if readErr != nil {
			record <- "read failed: " + readErr.Error()

			return
		}

		record <- string(buffer[:count])

		_, _ = conn.Write([]byte(reply))
	}
}

// numberedServer reads one command from each connection, reports it on
// record, and answers with a number that grows per connection.
func numberedServer(record chan<- string) func(conn net.Conn) {
	var sequence int

	return func(conn net.Conn) {
		buffer := make([]byte, pixy.ConnBufSize)

		count, readErr := conn.Read(buffer)
		if readErr != nil {
			record <- "read failed: " + readErr.Error()

			return
		}

		record <- string(buffer[:count])

		_, _ = conn.Write([]byte(sequentialReplyPrefix + strconv.Itoa(sequence)))

		sequence++
	}
}
