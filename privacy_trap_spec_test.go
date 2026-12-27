//go:build linux

package main

import (
	"context"
	"time"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The suite specs build their daemons on suiteTB, whose Cleanup only runs
// after the whole suite, so newSpecDaemon registers the re-assert drain as a
// DeferCleanup instead. This spec proves the drain collects a goroutine a
// spec deliberately leaves pending: without it the goroutine would read the
// package-level hidrawOpen seam right when a later spec swaps it (the
// order-dependent seam race). A failure here names the drain bound that
// lapsed.
var _ = Describe("privacy trap re-assert drain", func() {
	It("collects a re-assert goroutine the spec leaves pending", func() {
		original := privacyTrapReassertDelay
		privacyTrapReassertDelay = 50 * time.Millisecond

		DeferCleanup(func() { privacyTrapReassertDelay = original })

		simulator, simulatorOption := withPixySimulator()
		daemon := newSpecDaemon(pixy.DesiredIdle, testVideoDev, testHIDDev, simulatorOption)
		daemon.armPrivacyTrap()

		Expect(daemon.setTracking(context.Background(), pixy.StateTracking)).To(Succeed())
		Expect(countTrackingConfigs(simulator, hidByteTracking)).To(Equal(1))

		// No in-spec wait: the spec ends with the goroutine pending, and the
		// builder's DeferCleanup drain must finish the idle bounce and the
		// mode re-write before the next spec can swap the seam.
	})
})
