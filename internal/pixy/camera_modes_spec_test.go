package pixy_test

import (
	pixy "github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// Persisted tracking-preference spellings, named so table entries read as
// domain words instead of raw string literals.
const (
	prefNone     = pixy.TrackModePref("none")
	prefFace     = pixy.TrackModePref("face")
	prefHalfBody = pixy.TrackModePref("halfbody")
	prefFullBody = pixy.TrackModePref("fullbody")
)

var _ = Describe("Camera intent, display state and audio modes", func() {
	Context("when a user chooses a camera intent", func() {
		DescribeTable("names its own lowercase spelling",
			func(mode pixy.DesiredCameraMode, want string) {
				Expect(mode.String()).To(Equal(want))
			},
			Entry("idle names itself", pixy.DesiredIdle, "idle"),
			Entry("tracking names itself", pixy.DesiredTracking, "tracking"),
			Entry("privacy names itself", pixy.DesiredPrivacy, "privacy"),
		)

		DescribeTable("is a valid intent",
			func(mode pixy.DesiredCameraMode) {
				Expect(mode.Valid()).To(BeTrue())
			},
			Entry("idle", pixy.DesiredIdle),
			Entry("tracking", pixy.DesiredTracking),
			Entry("privacy", pixy.DesiredPrivacy),
		)

		// The intent type cannot hold StateOffline; this cast is the only way
		// to smuggle the connectivity value in, so its rejection is the
		// runtime pin of the type-enforced rule (ADR
		// 2026-10-01_camera-intent-vs-connectivity).
		It("never accepts the offline connectivity value as an intent", func() {
			smuggled := pixy.DesiredCameraMode(pixy.StateOffline.String())
			Expect(smuggled.Valid()).To(BeFalse())
		})

		DescribeTable("projects onto the matching camera state for display",
			func(mode pixy.DesiredCameraMode, want pixy.CameraState) {
				Expect(mode.CameraState()).To(Equal(want))
			},
			Entry("idle", pixy.DesiredIdle, pixy.StateIdle),
			Entry("tracking", pixy.DesiredTracking, pixy.StateTracking),
			Entry("privacy", pixy.DesiredPrivacy, pixy.StatePrivacy),
		)
	})

	Context("when a human surface reads the camera state", func() {
		DescribeTable("shows the chosen intent while the camera is online",
			func(mode pixy.DesiredCameraMode, want pixy.CameraState) {
				Expect(pixy.DisplayCameraState(true, mode)).To(Equal(want))
			},
			Entry("idle stays idle", pixy.DesiredIdle, pixy.StateIdle),
			Entry("tracking stays tracking", pixy.DesiredTracking, pixy.StateTracking),
			Entry("privacy stays privacy", pixy.DesiredPrivacy, pixy.StatePrivacy),
		)

		DescribeTable("collapses to offline while no video device is present, whatever the intent",
			func(mode pixy.DesiredCameraMode) {
				Expect(pixy.DisplayCameraState(false, mode)).To(Equal(pixy.StateOffline))
			},
			Entry("with the idle intent", pixy.DesiredIdle),
			Entry("with the tracking intent", pixy.DesiredTracking),
			Entry("with the privacy intent", pixy.DesiredPrivacy),
		)

		DescribeTable("treats every documented value as a valid camera state",
			func(state pixy.CameraState) {
				Expect(state.Valid()).To(BeTrue())
			},
			Entry("idle", pixy.StateIdle),
			Entry("tracking", pixy.StateTracking),
			Entry("privacy", pixy.StatePrivacy),
			// Offline is a connectivity observation, valid for display only.
			Entry("offline", pixy.StateOffline),
		)
	})

	Context("when parsing a camera state", func() {
		DescribeTable("maps a documented spelling onto its camera state",
			func(input string, want pixy.CameraState) {
				parsed, err := pixy.ParseCameraState(input)
				Expect(err).NotTo(HaveOccurred())
				Expect(parsed).To(Equal(want))
			},
			Entry("idle", "idle", pixy.StateIdle),
			Entry("tracking", "tracking", pixy.StateTracking),
			Entry("privacy", "privacy", pixy.StatePrivacy),
			Entry("offline", "offline", pixy.StateOffline),
			Entry("an uppercase spelling", "TRACKING", pixy.StateTracking),
			Entry("a padded spelling", "  idle\t", pixy.StateIdle),
		)

		DescribeTable("rejects an unknown spelling",
			func(input string) {
				parsed, err := pixy.ParseCameraState(input)
				Expect(err).To(MatchError(pixy.ErrInvalidCameraState))
				Expect(parsed).To(Equal(pixy.CameraState("")))
			},
			Entry("the empty string", ""),
			Entry("gibberish", "sideways"),
		)
	})

	Context("when an audio mode is picked", func() {
		DescribeTable("names its own spelling",
			func(mode pixy.AudioMode, want string) {
				Expect(mode.String()).To(Equal(want))
			},
			Entry("noise cancellation names itself", pixy.AudioNC, "nc"),
			Entry("live names itself", pixy.AudioLive, "live"),
			Entry("original names itself", pixy.AudioOriginal, "original"),
		)

		DescribeTable("is a valid audio mode",
			func(mode pixy.AudioMode) {
				Expect(mode.Valid()).To(BeTrue())
			},
			Entry("noise cancellation", pixy.AudioNC),
			Entry("live", pixy.AudioLive),
			Entry("original", pixy.AudioOriginal),
		)

		DescribeTable("cycles to the next mode in the NC, Live, Original order",
			func(from pixy.AudioMode, want pixy.AudioMode) {
				Expect(from.Next()).To(Equal(want))
			},
			Entry("noise cancellation is followed by live", pixy.AudioNC, pixy.AudioLive),
			Entry("live is followed by original", pixy.AudioLive, pixy.AudioOriginal),
			Entry("original wraps back to noise cancellation", pixy.AudioOriginal, pixy.AudioNC),
		)
	})

	Context("when typing an audio mode into the CLI", func() {
		DescribeTable("maps a documented spelling onto its audio mode",
			func(input string, want pixy.AudioMode) {
				parsed, err := pixy.ParseAudioMode(input)
				Expect(err).NotTo(HaveOccurred())
				Expect(parsed).To(Equal(want))
			},
			Entry("noise cancellation", "nc", pixy.AudioNC),
			Entry("live", "live", pixy.AudioLive),
			Entry("original", "original", pixy.AudioOriginal),
			Entry("the org shorthand for original", "org", pixy.AudioOriginal),
			Entry("an uppercase spelling", "NC", pixy.AudioNC),
			Entry("a padded spelling", "  live\t", pixy.AudioLive),
		)

		DescribeTable("rejects an unknown or empty input",
			func(input string) {
				parsed, err := pixy.ParseAudioMode(input)
				Expect(err).To(MatchError(pixy.ErrInvalidAudioMode))
				Expect(parsed).To(Equal(pixy.AudioMode("")))
			},
			Entry("the empty string", ""),
			Entry("gibberish", "karaoke"),
			Entry("a truncated original", "origin"),
		)
	})

	Context("when persisting the tracking preference", func() {
		DescribeTable("stores every tracking target as its spelled-out preference",
			func(target pixy.TargetTrackMode, want pixy.TrackModePref) {
				Expect(pixy.TrackModePrefFromTarget(target)).To(Equal(want))
			},
			Entry("none", pixy.TrackNone, prefNone),
			Entry("face", pixy.TrackFace, prefFace),
			Entry("half body", pixy.TrackHalfBody, prefHalfBody),
			Entry("full body", pixy.TrackFullBody, prefFullBody),
		)

		DescribeTable("reads every stored preference back as its tracking target",
			func(target pixy.TargetTrackMode) {
				stored := pixy.TrackModePrefFromTarget(target)
				Expect(stored.Effective()).To(Equal(target))
			},
			Entry("none", pixy.TrackNone),
			Entry("face", pixy.TrackFace),
			Entry("half body", pixy.TrackHalfBody),
			Entry("full body", pixy.TrackFullBody),
		)

		DescribeTable("accepts the unset value and the four documented preferences",
			func(pref pixy.TrackModePref) {
				Expect(pref.Valid()).To(BeTrue())
			},
			Entry("the unset value", pixy.TrackModePref("")),
			Entry("none", prefNone),
			Entry("face", prefFace),
			Entry("half body", prefHalfBody),
			Entry("full body", prefFullBody),
		)

		DescribeTable("rejects an unknown preference",
			func(pref pixy.TrackModePref) {
				Expect(pref.Valid()).To(BeFalse())
			},
			Entry("gibberish", pixy.TrackModePref("sideways")),
			Entry("a numeric alias", pixy.TrackModePref("2")),
		)
	})

	Context("when the daemon starts for the first time", func() {
		It("ships a valid default state with the privacy intent", func() {
			fresh := pixy.DefaultState()
			Expect(fresh.Camera).To(Equal(pixy.DesiredPrivacy))
			Expect(fresh.Valid()).To(BeTrue())
		})
	})

	Context("when loading a legacy state file", func() {
		// v1 state files could carry the "offline" connectivity value in the
		// camera field; the in-memory intent type forbids it, so validation
		// must reject it and the write sites normalize instead.
		It("rejects a state whose camera field carries the offline spelling", func() {
			stale := pixy.State{
				Camera:    pixy.DesiredCameraMode(pixy.StateOffline.String()),
				Audio:     pixy.AudioNC,
				AutoMode:  pixy.AutoFull,
				TrackMode: prefFace,
			}
			Expect(stale.Valid()).To(BeFalse())
		})
	})
})
