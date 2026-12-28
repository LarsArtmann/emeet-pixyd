//go:build linux

package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"golang.org/x/sys/unix"
)

const (
	// ueventBranchParkedPollInterval parks the polling ticker for the whole
	// spec: the uevent branch is then the only driver of probes and HID
	// writes, so every call count in the assertions is exact.
	ueventBranchParkedPollInterval = time.Hour
	// ueventBranchTrackingReports is what one camera re-assert writes on the
	// tracking interface: the 9-byte config report and the 4-byte commit
	// report, both padded to 32 bytes on the wire.
	ueventBranchTrackingReports = 2
	// ueventBranchWatchdog bounds the mixed lock-order workload the way
	// TestLockOrder_V4L2MoveWithHIDCommands does: an inverted lock nesting
	// deadlocks the workload and the watchdog fails the spec instead of
	// hanging the suite.
	ueventBranchWatchdog = 20 * time.Second
	// ueventBranchCommandRounds bounds the concurrent command workload so the
	// driving goroutine always terminates, even after a watchdog failure.
	ueventBranchCommandRounds = 6
	// ueventSpecV1OpenFlag is the wired firmware's answer on the V1 camera
	// head while the lens is open: hardware-decoded 2026-12-22, the word
	// 09 01 01 01 is a privacy flag (02 in privacy, 03 in idle AND tracking
	// alike), never a three-way mode the daemon could adopt.
	ueventSpecV1OpenFlag = 0x03
)

// errUeventSpecOpenFailed is the injected transport failure of the failed
// re-assert spec: the daemon sees it as an unreachable hidraw node.
var errUeventSpecOpenFailed = errors.New("uevent spec: injected hidraw open failure")

// scriptedProbe is the probe dependency of the uevent branch specs: it hands
// out the result the spec last set and counts every call, so a spec can pin
// that exactly one uevent probes exactly once.
type scriptedProbe struct {
	mu     sync.Mutex
	result probeResult
	calls  int
}

func newScriptedProbe() *scriptedProbe {
	return &scriptedProbe{}
}

func (s *scriptedProbe) setResult(result probeResult) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.result = result
}

func (s *scriptedProbe) dependency() func([]pixy.USBProductID) probeResult {
	return func([]pixy.USBProductID) probeResult {
		s.mu.Lock()
		defer s.mu.Unlock()

		s.calls++

		return s.result
	}
}

func (s *scriptedProbe) callCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.calls
}

// scriptedUevents is the UeventListener of the uevent branch specs. Listen
// records the event loop's channel and returns at once, so the fake leaves no
// goroutine of its own; fire() hands the loop one uevent the way the kernel
// would.
type scriptedUevents struct {
	mu       sync.Mutex
	signals  chan<- struct{}
	listened chan struct{}
}

func newScriptedUevents() *scriptedUevents {
	return &scriptedUevents{listened: make(chan struct{})}
}

func (s *scriptedUevents) Listen(_ context.Context, signals chan<- struct{}) {
	s.mu.Lock()
	s.signals = signals
	s.mu.Unlock()

	close(s.listened)
}

func (s *scriptedUevents) ready() bool {
	select {
	case <-s.listened:
		return true
	default:
		return false
	}
}

func (s *scriptedUevents) fire() {
	GinkgoHelper()

	Eventually(func() bool {
		s.mu.Lock()
		defer s.mu.Unlock()

		select {
		case s.signals <- struct{}{}:
			return true
		default:
			return false
		}
	}, lifecycleTimeout).Should(BeTrue(), "the event loop did not take the scripted uevent")
}

// ueventHIDSeam stands in for the hidraw node the scripted probe reports.
// Every open of any path duplicates one end of a socketpair into a fresh
// *os.File, because each hidraw operation opens the node and closes it again
// on return: a shared wrapper would be closed by the first config write and
// the commit write would hit an already-closed file. The reports arrive at
// the spec's end as 32-byte messages and no /dev/hidraw* node is ever
// touched. The opener is the seam's own per-daemon hidrawOpenFunc: the daemon
// receives it through withHIDRawOpener before it starts, so no package global
// is written and parallel specs cannot hand this socketpair to another
// daemon.
type ueventHIDSeam struct {
	videoPath  string
	hidrawPath string

	hidrawFd  int
	testEnd   *os.File
	open      hidrawOpenFunc
	failOpens atomic.Bool

	framesMu sync.Mutex
	frames   [][]byte

	collectorDone chan struct{}
}

func newUeventHIDSeam() *ueventHIDSeam {
	GinkgoHelper()

	specDir := specShortDir()

	socketFds, socketErr := unix.Socketpair(unix.AF_UNIX, unix.SOCK_SEQPACKET, 0)
	Expect(socketErr).NotTo(HaveOccurred())
	Expect(unix.SetNonblock(socketFds[0], true)).To(Succeed())
	Expect(unix.SetNonblock(socketFds[1], true)).To(Succeed())

	seam := &ueventHIDSeam{
		videoPath:     filepath.Join(specDir, "video0"),
		hidrawPath:    filepath.Join(specDir, "hidraw0"),
		hidrawFd:      socketFds[0],
		testEnd:       os.NewFile(uintptr(socketFds[1]), "uevent-spec-hidraw-test"),
		collectorDone: make(chan struct{}),
	}

	testEnd := seam.testEnd

	seam.open = func(_ string, _ int, _ os.FileMode) (*os.File, error) {
		if seam.failOpens.Load() {
			return nil, errUeventSpecOpenFailed
		}

		duplicated, dupErr := unix.Dup(seam.hidrawFd)
		if dupErr != nil {
			return nil, dupErr
		}

		return os.NewFile(uintptr(duplicated), "uevent-spec-hidraw"), nil
	}

	go func() {
		defer close(seam.collectorDone)

		for {
			report := make([]byte, hidBufSize)

			n, readErr := testEnd.Read(report)
			if readErr != nil {
				return
			}

			seam.framesMu.Lock()
			seam.frames = append(seam.frames, report[:n:n])
			seam.framesMu.Unlock()
		}
	}()

	DeferCleanup(func() {
		// Cleanup runs after lifecycleStop's (DeferCleanup is LIFO and the
		// daemon launched later), so closing the test end cannot race a
		// writer: it only unblocks the collector's pending read.
		_ = testEnd.Close()

		Eventually(seam.collectorDone, lifecycleTimeout).Should(
			BeClosed(),
			"the frame collector goroutine must exit with the seam",
		)

		Expect(unix.Close(seam.hidrawFd)).NotTo(HaveOccurred())
	})

	return seam
}

func (s *ueventHIDSeam) captured() [][]byte {
	s.framesMu.Lock()
	defer s.framesMu.Unlock()

	return append([][]byte(nil), s.frames...)
}

// trackingReports filters the captured frames to the tracking interface,
// where the camera re-assert writes its config and commit reports.
func (s *ueventHIDSeam) trackingReports() [][]byte {
	var reports [][]byte

	for _, frame := range s.captured() {
		if len(frame) > 1 && frame[1] == hidInterfaceTracking {
			reports = append(reports, frame)
		}
	}

	return reports
}

func (s *ueventHIDSeam) trackingReportCount() int {
	return len(s.trackingReports())
}

// pushFrame writes one device frame into the socket before the daemon reads:
// the way a camera pushes an answer nobody asked for.
func (s *ueventHIDSeam) pushFrame(report []byte) {
	Expect(s.testEnd.SetWriteDeadline(time.Now().Add(ueventSpecTimeout))).To(Succeed())

	written, writeErr := s.testEnd.Write(report)
	Expect(writeErr).NotTo(HaveOccurred(), "pushing a device frame into the seam")
	Expect(written).To(Equal(len(report)), "the seam must take the whole pushed frame")
}

// ueventBranchDaemon builds an absent-camera daemon driven through run()'s
// signal seam: the uevent listener and the probe are scripted, the polling
// ticker is parked, and applyProbeResultLocked binds the probed node's
// transport to the socketpair seam, so the branch's reports arrive at the
// spec instead of at hardware.
func ueventBranchDaemon(
	camera pixy.DesiredCameraMode,
	probes *scriptedProbe,
	events *scriptedUevents,
	seam *ueventHIDSeam,
) *Daemon {
	GinkgoHelper()

	daemon := newSpecDaemon(camera, "", "", withAutoOff(), withConfig(specShortDir()),
		withHIDRawOpener(seam.open))
	daemon.config.PollInterval = ueventBranchParkedPollInterval

	daemon.deps.ueventListener = events
	daemon.deps.probeDevices = probes.dependency()

	probes.setResult(probeResult{
		VideoDev:  seam.videoPath,
		HidrawDev: seam.hidrawPath,
		Model:     pixy.Model2K,
	})

	return daemon
}

// ueventBranchLaunch starts the real event loop through the signal seam and
// waits until the loop wired the scripted listener. lifecycleLaunch already
// registered the cleanup that stops the daemon should the spec end early.
func ueventBranchLaunch(daemon *Daemon, events *scriptedUevents) *lifecycleRunning {
	GinkgoHelper()

	running := lifecycleStart(daemon)

	Eventually(events.ready, lifecycleTimeout).Should(
		BeTrue(),
		"the event loop did not wire the uevent listener",
	)

	return running
}

// ueventBranchAppearReassert fires one add event and waits until the daemon
// is fully present and the camera re-assert settled; it returns the tracking
// reports in wire order.
func ueventBranchAppearReassert(daemon *Daemon, events *scriptedUevents, seam *ueventHIDSeam) [][]byte {
	GinkgoHelper()

	events.fire()

	Eventually(daemon.presence, lifecycleTimeout).Should(
		Equal(devicePresence{
			Online:       true,
			Controllable: true,
			VideoDev:     seam.videoPath,
			HidrawDev:    seam.hidrawPath,
		}),
		"the add event must take the daemon from absent to online and controllable",
	)

	Eventually(seam.trackingReportCount, lifecycleTimeout).Should(
		Equal(ueventBranchTrackingReports),
		"the branch must re-assert the believed camera mode exactly once (config plus commit)",
	)

	return seam.trackingReports()
}

var _ = Describe("Uevent re-probe branch", func() {
	Context("when an add event makes the device fully present", func() {
		DescribeTable("goes online, drops the cached position and re-asserts the believed camera mode exactly once",
			func(camera pixy.DesiredCameraMode) {
				probes := newScriptedProbe()
				events := newScriptedUevents()
				seam := newUeventHIDSeam()
				daemon := ueventBranchDaemon(camera, probes, events, seam)

				daemon.persistedIntent.Store(true)

				// A position cached for the previous device incarnation must
				// not survive a presence change.
				daemon.ptzCache.Set(pixy.HomePTZ(), ptzCacheTTL)

				running := ueventBranchLaunch(daemon, events)

				reports := ueventBranchAppearReassert(daemon, events, seam)

				Expect(reports[0]).To(
					Equal(hidPairPadded(pixyConfig(hidInterfaceTracking, cameraHIDByte(camera.CameraState())))),
					"the re-assert must write the believed mode %s, not a mode adopted from hardware", camera,
				)
				Expect(reports[1]).To(
					Equal(hidPairPadded(pixyCommit(hidInterfaceTracking))),
					"the camera config report must be followed by its commit report",
				)

				_, positionKnown := daemon.ptzCache.Get()
				Expect(positionKnown).To(
					BeFalse(),
					"the presence change must invalidate the cached PTZ position",
				)

				Expect(readCameraState(daemon)).To(
					Equal(camera.CameraState()),
					"the probe and the reconcile must never move the camera intent",
				)
				Expect(daemon.snapshot().Model).To(
					Equal(pixy.Model2K),
					"the probe result must become the daemon's model belief",
				)
				Expect(probes.callCount()).To(
					Equal(1),
					"a single add event must probe exactly once (the ticker is parked)",
				)

				Expect(lifecycleStop(running)).NotTo(HaveOccurred())
			},
			Entry("with a persisted idle intent", pixy.DesiredIdle),
			Entry("with a persisted tracking intent", pixy.DesiredTracking),
			Entry("with a persisted privacy intent", pixy.DesiredPrivacy),
		)
	})

	Context("when the device answers the V1 privacy-flag head", func() {
		It("never adopts the camera intent from the pushed idle answer", func() {
			probes := newScriptedProbe()
			events := newScriptedUevents()
			seam := newUeventHIDSeam()
			daemon := ueventBranchDaemon(pixy.DesiredPrivacy, probes, events, seam)

			daemon.persistedIntent.Store(true)

			running := ueventBranchLaunch(daemon, events)

			// The device pushes an answer for the V1 camera head that says
			// "lens open": if the branch ever queried and adopted that word,
			// the belief below would leave privacy.
			seam.pushFrame(hidPairInputReport(hidPairPushedModeHead, ueventSpecV1OpenFlag))

			reports := ueventBranchAppearReassert(daemon, events, seam)

			Expect(reports[0]).To(
				Equal(hidPairPadded(pixyConfig(hidInterfaceTracking, hidBytePrivacy))),
				"the branch must write privacy onto hardware despite the idle answer",
			)
			Expect(reports[1]).To(
				Equal(hidPairPadded(pixyCommit(hidInterfaceTracking))),
				"the camera config report must be followed by its commit report",
			)

			Expect(readCameraState(daemon)).To(
				Equal(pixy.StatePrivacy),
				"an idle answer on the unreliable V1 head must never move the intent",
			)
			Expect(probes.callCount()).To(Equal(1), "a single add event must probe exactly once")

			Expect(lifecycleStop(running)).NotTo(HaveOccurred())
		})
	})

	Context("when a remove event makes the device vanish", func() {
		It("goes offline and uncontrollable without moving the intent or writing HID", func() {
			probes := newScriptedProbe()
			events := newScriptedUevents()
			seam := newUeventHIDSeam()
			daemon := ueventBranchDaemon(pixy.DesiredPrivacy, probes, events, seam)

			daemon.persistedIntent.Store(true)

			running := ueventBranchLaunch(daemon, events)

			ueventBranchAppearReassert(daemon, events, seam)

			probes.setResult(probeResult{})

			events.fire()

			Eventually(daemon.presence, lifecycleTimeout).Should(
				Equal(devicePresence{}),
				"the remove event must take the daemon offline and uncontrollable",
			)

			// Once presence reads offline the branch has released its locks
			// and, for a remove, touches nothing on the HID path: the
			// reconcile runs only on a full appear, and no ticker or startup
			// goroutine writes either.
			Expect(seam.trackingReportCount()).To(
				Equal(ueventBranchTrackingReports),
				"the remove branch must not write any HID report",
			)
			Expect(readCameraState(daemon)).To(
				Equal(pixy.StatePrivacy),
				"a probe miss must never move the camera intent",
			)
			Expect(probes.callCount()).To(Equal(2), "each uevent must probe exactly once")

			Expect(lifecycleStop(running)).NotTo(HaveOccurred())
		})
	})

	Context("when the device-appear camera write fails", func() {
		It("arms the autoManage retry and keeps the intent", func() {
			probes := newScriptedProbe()
			events := newScriptedUevents()
			seam := newUeventHIDSeam()
			daemon := ueventBranchDaemon(pixy.DesiredPrivacy, probes, events, seam)

			daemon.persistedIntent.Store(true)

			running := ueventBranchLaunch(daemon, events)

			seam.failOpens.Store(true)

			events.fire()

			Eventually(daemon.presence, lifecycleTimeout).Should(
				Equal(devicePresence{
					Online:       true,
					Controllable: true,
					VideoDev:     seam.videoPath,
					HidrawDev:    seam.hidrawPath,
				}),
				"the probe result must apply even when the camera write fails",
			)

			Eventually(func() bool {
				daemon.mu.RLock()
				defer daemon.mu.RUnlock()

				return daemon.cameraReassertPending
			}, lifecycleTimeout).Should(
				BeTrue(),
				"a failed camera re-assert must set the pending flag autoManage retries",
			)

			Expect(readCameraState(daemon)).To(
				Equal(pixy.StatePrivacy),
				"a failed re-assert must not move the camera intent",
			)
			Expect(seam.trackingReportCount()).To(
				Equal(0),
				"a failed hidraw open must deliver no report to the transport",
			)
			Expect(probes.callCount()).To(
				Equal(2),
				"the config-send failure must re-probe once (breaker accounting)",
			)

			Expect(lifecycleStop(running)).NotTo(HaveOccurred())
		})
	})

	Context("when commands run concurrently with the re-probe", func() {
		It("holds the v4l2Mu then hidMu lock order without deadlocking", func() {
			probes := newScriptedProbe()
			events := newScriptedUevents()
			seam := newUeventHIDSeam()
			daemon := ueventBranchDaemon(pixy.DesiredPrivacy, probes, events, seam)

			daemon.persistedIntent.Store(true)

			running := ueventBranchLaunch(daemon, events)

			done := make(chan struct{})

			go func() {
				defer close(done)

				// The mixed workload is the deadlock watchdog from
				// TestLockOrder_V4L2MoveWithHIDCommands: center holds
				// v4l2Mu, sync takes hidMu, and the uevent branch nests both
				// locks. The branch rebuilds the HID transport from the
				// probe result, so the simulator's MaxInFlight high-water
				// mark cannot observe this path; the watchdog plus the
				// successful sync below pin that concurrent commands survive
				// the branch.
				for range ueventBranchCommandRounds {
					_ = daemon.handleCommand(GinkgoT().Context(), cmdSync)
					_ = daemon.handleCommand(GinkgoT().Context(), cmdCenter)
					_ = daemon.handleCommand(GinkgoT().Context(), cmdStatus)
				}
			}()

			ueventBranchAppearReassert(daemon, events, seam)

			Eventually(done, ueventBranchWatchdog).Should(
				BeClosed(),
				"the uevent branch deadlocked against sync/center/status: the lock order v4l2Mu then hidMu is violated",
			)

			synced := daemon.handleCommand(GinkgoT().Context(), cmdSync)
			Expect(synced.IsError()).To(
				BeFalse(),
				"sync must succeed against the re-probed device: %s", synced.String(),
			)
			Expect(readCameraState(daemon)).To(
				Equal(pixy.StatePrivacy),
				"concurrent commands must not move the camera intent",
			)

			Expect(lifecycleStop(running)).NotTo(HaveOccurred())
		})
	})
})
