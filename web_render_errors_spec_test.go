//go:build linux

package main

import (
	"bytes"
	"errors"
	"io"
	"strconv"

	pixy "github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// errClientDisconnected stands in for the transport failure of a client
// connection that breaks mid-render: every error assertion compares against
// this exact sentinel, so a wrapped or replaced error fails the spec.
var errClientDisconnected = errors.New("client went away")

// Sweep limits for the budgeted writer: zero budgets prove nothing can be
// written, the tail includes the full-length offset in the sweep, and the
// beyond-content budget exceeds the whole output by one templ flush chunk.
const (
	zeroBudget          = 0
	budgetTail          = 1
	noCallsAfterFailure = 0
	budgetBeyondContent = 4096
)

// failAfterWriter accepts a bounded number of bytes, mirrors exactly what it
// accepted, and reports the sentinel for the first write that exceeds the
// budget. Every call is counted, and any call made after a failure is counted
// separately, so specs can prove the render stopped at the failing write.
type failAfterWriter struct {
	budget    int
	written   []byte
	calls     int
	afterFail int
	failed    bool
}

// Write copies chunk only while the budget lasts, then fails with the
// sentinel without accepting anything further.
func (w *failAfterWriter) Write(chunk []byte) (int, error) {
	if w.failed {
		w.afterFail++
	}

	w.calls++

	if w.budget <= zeroBudget {
		w.failed = true

		return zeroBudget, errClientDisconnected
	}

	copied := min(len(chunk), w.budget)

	w.budget -= copied
	w.written = append(w.written, chunk[:copied]...)

	if copied < len(chunk) {
		w.failed = true

		return copied, errClientDisconnected
	}

	return copied, nil
}

// Healthy-snapshot values for the populated status: named so the builder
// reads like a real device report and no bare numerals enter it.
const (
	healthyPanDegree      = -24
	healthyTiltDegree     = 12
	healthyPanSpeed       = float32(45.5)
	healthyTiltSpeed      = float32(30.5)
	healthyZoomSpeed      = float32(10.5)
	healthyDevice         = "/dev/video4"
	healthySyncedStamp    = "2026-12-10 09:41:07"
	healthyBatteryText    = "87% (charging)"
	healthyBatteryPercent = 87
	healthyUpdateVersion  = "0.7.0"
	healthyUpdateURL      = "https://github.com/LarsArtmann/emeet-pixyd/releases/tag/v0.7.0"
)

// healthyPageStatus assembles the fully populated snapshot of a healthy,
// controllable tracking camera: online and tracking, with presets, battery,
// motor speeds, PTZ position, version and a pending update link.
func healthyPageStatus() webStatus {
	GinkgoHelper()

	return webStatus{
		PTZValues: pixy.PTZValues{
			Pan:  healthyPanDegree,
			Tilt: healthyTiltDegree,
			Zoom: pixy.ZoomDefault,
		},
		Camera:          pixy.StateTracking,
		Audio:           pixy.AudioNC,
		Gesture:         true,
		InCall:          true,
		Auto:            pixy.AutoFull,
		Online:          true,
		Controllable:    true,
		Device:          healthyDevice,
		Model:           "EMEET PIXY",
		LastSynced:      healthySyncedStamp,
		Version:         "1.2.3",
		PresetNames:     []string{"Desk wide", "Close-up", "Whiteboard"},
		Battery:         healthyBatteryText,
		BatteryPercent:  healthyBatteryPercent,
		BatteryCharging: true,
		TrackMode:       pixy.TrackFace.String(),
		Speeds: pixy.SpeedValues{
			Pan:  healthyPanSpeed,
			Tilt: healthyTiltSpeed,
			Zoom: healthyZoomSpeed,
		},
		Update: &availableUpdate{
			Version: healthyUpdateVersion,
			URL:     healthyUpdateURL,
		},
	}
}

var _ = Describe("Web page render under a failing connection", func() {
	renderPageHTML := func(w io.Writer) error {
		return page(healthyPageStatus()).Render(GinkgoT().Context(), w)
	}

	renderPanelHTML := func(w io.Writer) error {
		return statusPanel(healthyPageStatus()).Render(GinkgoT().Context(), w)
	}

	renderLegendHTML := func(w io.Writer) error {
		return shortcutLegend().Render(GinkgoT().Context(), w)
	}

	DescribeTable("renders completely into an unlimited writer, pinning the intact reference output",
		func(render func(io.Writer) error) {
			var reference bytes.Buffer

			Expect(render(&reference)).NotTo(HaveOccurred())

			Expect(reference.Len()).To(BeNumerically(">", zeroBudget))
		},
		Entry("the full control page", renderPageHTML),
		Entry("the morphable status panel", renderPanelHTML),
		Entry("the floating shortcut legend", renderLegendHTML),
	)

	DescribeTable("stops at the first failed write, keeping the intact prefix and the writer error",
		func(label string, render func(io.Writer) error) {
			var reference bytes.Buffer

			Expect(render(&reference)).NotTo(HaveOccurred())

			html := reference.String()
			master := []byte(html)

			// The sweep walks every offset through the full length: each
			// failing offset must leave exactly the intact reference prefix,
			// and only the offset covering the whole output may succeed.
			var failedOffsets int

			for offset := range len(html) + budgetTail {
				w := &failAfterWriter{budget: offset}

				renderErr := render(w)

				if renderErr == nil {
					Expect(offset).To(Equal(len(html)))

					continue
				}

				failedOffsets++

				Expect(renderErr).To(MatchError(errClientDisconnected))
				Expect(w.written).To(Equal(master[:offset]))
				Expect(w.afterFail).To(Equal(noCallsAfterFailure))
			}

			// The failing-offset count is the write-error coverage this run
			// can reach; it is reported because the templ runtime buffers.
			AddReportEntry("failing write offsets (" + label + "): " + strconv.Itoa(failedOffsets))

			Expect(failedOffsets).To(BeNumerically(">", zeroBudget))
		},
		Entry("the full control page", "page", renderPageHTML),
		Entry("the morphable status panel", "status panel", renderPanelHTML),
		Entry("the floating shortcut legend", "shortcut legend", renderLegendHTML),
	)

	DescribeTable("fails before writing anything when the connection dies at offset zero",
		func(render func(io.Writer) error) {
			w := &failAfterWriter{budget: zeroBudget}

			renderErr := render(w)

			Expect(renderErr).To(MatchError(errClientDisconnected))
			Expect(len(w.written)).To(Equal(zeroBudget))
			Expect(w.calls).To(BeNumerically(">", zeroBudget))
			Expect(w.afterFail).To(Equal(noCallsAfterFailure))
		},
		Entry("the full control page", renderPageHTML),
		Entry("the morphable status panel", renderPanelHTML),
		Entry("the floating shortcut legend", renderLegendHTML),
	)

	DescribeTable("delivers the complete output when the budget matches the full reference length",
		func(render func(io.Writer) error) {
			var reference bytes.Buffer

			Expect(render(&reference)).NotTo(HaveOccurred())

			html := reference.String()

			w := &failAfterWriter{budget: len(html)}

			Expect(render(w)).NotTo(HaveOccurred())
			Expect(string(w.written)).To(Equal(html))
		},
		Entry("the full control page", renderPageHTML),
		Entry("the morphable status panel", renderPanelHTML),
		Entry("the floating shortcut legend", renderLegendHTML),
	)

	DescribeTable("never writes past the content when the budget overshoots it",
		func(render func(io.Writer) error) {
			var reference bytes.Buffer

			Expect(render(&reference)).NotTo(HaveOccurred())

			html := reference.String()

			w := &failAfterWriter{budget: len(html) + budgetBeyondContent}

			Expect(render(w)).NotTo(HaveOccurred())
			Expect(string(w.written)).To(Equal(html))
		},
		Entry("the full control page", renderPageHTML),
		Entry("the morphable status panel", renderPanelHTML),
		Entry("the floating shortcut legend", renderLegendHTML),
	)
})
