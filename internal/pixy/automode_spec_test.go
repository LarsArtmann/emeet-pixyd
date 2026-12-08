package pixy_test

import (
	pixy "github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Auto-management strategy", func() {
	Context("when a strategy names and judges itself", func() {
		DescribeTable("names itself in lowercase",
			func(mode pixy.AutoMode, want string) {
				Expect(mode.String()).To(Equal(want))
			},
			Entry("off names itself", pixy.AutoOff, "off"),
			Entry("full names itself", pixy.AutoFull, "full"),
			Entry("tracking-only names itself", pixy.AutoTrackingOnly, "tracking-only"),
			Entry("privacy-only names itself", pixy.AutoPrivacyOnly, "privacy-only"),
		)

		DescribeTable("is a valid strategy",
			func(mode pixy.AutoMode) {
				Expect(mode.Valid()).To(BeTrue())
			},
			Entry("off", pixy.AutoOff),
			Entry("full", pixy.AutoFull),
			Entry("tracking-only", pixy.AutoTrackingOnly),
			Entry("privacy-only", pixy.AutoPrivacyOnly),
		)

		DescribeTable("rejects any raw value outside the four strategies",
			func(mode pixy.AutoMode) {
				Expect(mode.Valid()).To(BeFalse())
			},
			Entry("the empty value", pixy.AutoMode("")),
			Entry("gibberish", pixy.AutoMode("sideways")),
			Entry("a numeric spelling", pixy.AutoMode("2")),
		)
	})

	Context("when a call starts and ends", func() {
		// The tracking-only strategy also covers the lens at call end; its
		// name names only its call-start behavior.
		DescribeTable(
			"activates the documented hooks for its strategy",
			func(mode pixy.AutoMode, wantTracking, wantAudio, wantPrivacy, wantSource bool) {
				Expect(mode.ActivatesTracking()).To(Equal(wantTracking))
				Expect(mode.ActivatesAudio()).To(Equal(wantAudio))
				Expect(mode.ActivatesPrivacy()).To(Equal(wantPrivacy))
				Expect(mode.SwitchesSource()).To(Equal(wantSource))
			},
			Entry("off manages nothing", pixy.AutoOff, false, false, false, false),
			Entry("full activates everything", pixy.AutoFull, true, true, true, true),
			Entry(
				"tracking-only starts tracking and privacy",
				pixy.AutoTrackingOnly,
				true,
				false,
				true,
				false,
			),
			Entry(
				"privacy-only covers the lens at call end",
				pixy.AutoPrivacyOnly,
				false,
				false,
				true,
				false,
			),
		)

		DescribeTable("reports being off only for the off strategy",
			func(mode pixy.AutoMode, want bool) {
				Expect(mode.IsOff()).To(Equal(want))
			},
			Entry("off", pixy.AutoOff, true),
			Entry("full", pixy.AutoFull, false),
			Entry("tracking-only", pixy.AutoTrackingOnly, false),
			Entry("privacy-only", pixy.AutoPrivacyOnly, false),
		)

		It("is the off strategy exactly when it activates nothing at a call", func() {
			for _, mode := range []pixy.AutoMode{pixy.AutoOff, pixy.AutoFull, pixy.AutoTrackingOnly, pixy.AutoPrivacyOnly} {
				activates := mode.ActivatesTracking() ||
					mode.ActivatesAudio() ||
					mode.SwitchesSource() ||
					mode.ActivatesPrivacy()
				Expect(mode.IsOff()).To(Equal(!activates))
			}
		})
	})

	Context("when auto-management is toggled", func() {
		DescribeTable("switches between off and full management",
			func(from pixy.AutoMode, want pixy.AutoMode) {
				Expect(from.Toggle()).To(Equal(want))
			},
			Entry("off turns full management on", pixy.AutoOff, pixy.AutoFull),
			Entry("full turns management off", pixy.AutoFull, pixy.AutoOff),
			Entry("tracking-only turns management off", pixy.AutoTrackingOnly, pixy.AutoOff),
			Entry("privacy-only turns management off", pixy.AutoPrivacyOnly, pixy.AutoOff),
		)

		DescribeTable("returns to the starting strategy when toggled twice",
			func(mode pixy.AutoMode) {
				Expect(mode.Toggle().Toggle()).To(Equal(mode))
			},
			Entry("from off", pixy.AutoOff),
			Entry("from full", pixy.AutoFull),
		)
	})

	Context("when a spelling is parsed into a strategy", func() {
		DescribeTable("maps a documented spelling or legacy alias onto its strategy",
			func(input string, want pixy.AutoMode) {
				parsed, err := pixy.ParseAutoMode(input)
				Expect(err).NotTo(HaveOccurred())
				Expect(parsed).To(Equal(want))
			},
			Entry("off", "off", pixy.AutoOff),
			Entry("full", "full", pixy.AutoFull),
			Entry("tracking-only", "tracking-only", pixy.AutoTrackingOnly),
			Entry("privacy-only", "privacy-only", pixy.AutoPrivacyOnly),
			Entry("an uppercase spelling", "TRACKING-ONLY", pixy.AutoTrackingOnly),
			Entry("a padded spelling", "  full\t", pixy.AutoFull),
			// Legacy boolean aliases map onto the full and off strategies.
			Entry("the true alias for full", "true", pixy.AutoFull),
			Entry("the numeric 1 alias for full", "1", pixy.AutoFull),
			Entry("an uppercase true alias", "TRUE", pixy.AutoFull),
			Entry("the false alias for off", "false", pixy.AutoOff),
			Entry("the numeric 0 alias for off", "0", pixy.AutoOff),
		)

		DescribeTable("rejects any input outside the documented spellings and aliases",
			func(input string) {
				parsed, err := pixy.ParseAutoMode(input)
				Expect(err).To(MatchError(pixy.ErrInvalidAutoMode))
				// Rejected input still yields the off strategy, so callers fail safe.
				Expect(parsed).To(Equal(pixy.AutoOff))
			},
			Entry("the empty string", ""),
			Entry("whitespace only", "   "),
			Entry("gibberish", "sideways"),
			Entry("a numeric spelling without a legacy alias", "2"),
			Entry("the camera-state spelling tracking", "tracking"),
			Entry("the camera-state spelling privacy", "privacy"),
		)
	})
})
