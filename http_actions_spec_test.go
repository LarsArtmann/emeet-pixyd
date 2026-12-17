//go:build linux

package main

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	pixy "github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	errorfamily "github.com/larsartmann/go-error-family"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Action endpoints driven by the web UI", func() {
	Context("camera modes", func() {
		DescribeTable("switches the camera intent and activates only the matching mode card",
			func(endpoint string, want pixy.CameraState, toast string) {
				_, simulator := withPixySimulator()
				daemon := newSpecDaemon(pixy.DesiredIdle, testVideoDev, testHIDDev, simulator)
				server := specWebServer(daemon)

				cards := []struct {
					state pixy.CameraState
					class string
				}{
					{pixy.StateTracking, "mode-track"},
					{pixy.StateIdle, "mode-idle"},
					{pixy.StatePrivacy, "mode-privacy"},
				}

				patch := specPost(server, endpoint, "")

				Expect(patch.Status).To(Equal(http.StatusOK))
				Expect(patch.Body).To(ContainSubstring("datastar-patch-elements"))
				Expect(patch.Body).To(ContainSubstring(toast))

				for _, card := range cards {
					if card.state == want {
						Expect(patch.Body).To(ContainSubstring(card.class + " active"))

						continue
					}

					Expect(patch.Body).NotTo(ContainSubstring(card.class + " active"))
				}

				status := specStatusJSON(server)
				Expect(status.Camera).To(Equal(want))
			},
			Entry("activating tracking", "/api/track", pixy.StateTracking, toastTrackingEnabled),
			Entry("going idle", "/api/idle", pixy.StateIdle, toastCameraIdle),
			Entry("covering the lens", "/api/privacy", pixy.StatePrivacy, toastPrivacyOn),
		)

		It("flips the privacy toggle from tracking to privacy", func() {
			_, simulator := withPixySimulator()
			daemon := newSpecDaemon(pixy.DesiredTracking, testVideoDev, testHIDDev, simulator)
			server := specWebServer(daemon)

			patch := specPost(server, "/api/toggle-privacy", "")

			Expect(patch.Status).To(Equal(http.StatusOK))
			Expect(patch.Body).To(ContainSubstring("mode-privacy active"))
			// toggle-privacy has no entry in actionToasts, so success stays silent.
			Expect(patch.Body).NotTo(ContainSubstring("window.__showToast"))

			status := specStatusJSON(server)
			Expect(status.Camera).To(Equal(pixy.StatePrivacy))
		})

		It("flips the privacy toggle from privacy back to tracking", func() {
			_, simulator := withPixySimulator()
			daemon := newSpecDaemon(pixy.DesiredPrivacy, testVideoDev, testHIDDev, simulator)
			server := specWebServer(daemon)

			patch := specPost(server, "/api/toggle-privacy", "")

			Expect(patch.Status).To(Equal(http.StatusOK))
			Expect(patch.Body).To(ContainSubstring("mode-track active"))
			Expect(patch.Body).NotTo(ContainSubstring("mode-privacy active"))

			status := specStatusJSON(server)
			Expect(status.Camera).To(Equal(pixy.StateTracking))
		})

		It("morphs the preview stage to a privacy placeholder and back on mode changes", func() {
			_, simulator := withPixySimulator()
			daemon := newSpecDaemon(pixy.DesiredTracking, testVideoDev, testHIDDev, simulator)
			server := specWebServer(daemon)

			covered := specPost(server, "/api/privacy", "")
			Expect(covered.Status).To(Equal(http.StatusOK))
			Expect(covered.Body).To(ContainSubstring(`id="preview"`))
			Expect(covered.Body).To(ContainSubstring("Privacy mode: lens covered"))
			Expect(covered.Body).NotTo(ContainSubstring(`id="preview-img"`))
			Expect(covered.Body).NotTo(ContainSubstring(`id="snapshot-btn"`))

			live := specPost(server, "/api/track", "")
			Expect(live.Status).To(Equal(http.StatusOK))
			Expect(live.Body).To(ContainSubstring(`<img src="/api/stream" id="preview-img"`))
			Expect(live.Body).NotTo(ContainSubstring("Privacy mode: lens covered"))
		})

		It("flips the gesture switch and follows it in the status", func() {
			_, simulator := withPixySimulator()
			daemon := newSpecDaemon(pixy.DesiredIdle, testVideoDev, testHIDDev, simulator)
			server := specWebServer(daemon)

			enabled := specPost(server, "/api/gesture", "")
			Expect(enabled.Status).To(Equal(http.StatusOK))
			Expect(enabled.Body).To(ContainSubstring(toastGestureToggled))

			status := specStatusJSON(server)
			Expect(status.Gesture).To(BeTrue())

			disabled := specPost(server, "/api/gesture", "")
			Expect(disabled.Status).To(Equal(http.StatusOK))

			status = specStatusJSON(server)
			Expect(status.Gesture).To(BeFalse())
		})

		It("toggles auto mode off and back on in the status", func() {
			_, simulator := withPixySimulator()
			daemon := newSpecDaemon(pixy.DesiredIdle, testVideoDev, testHIDDev, simulator)
			server := specWebServer(daemon)

			off := specPost(server, "/api/auto", "")
			Expect(off.Status).To(Equal(http.StatusOK))
			Expect(off.Body).To(ContainSubstring(toastAutoToggled))

			status := specStatusJSON(server)
			Expect(status.Auto).To(Equal(pixy.AutoOff))

			on := specPost(server, "/api/auto", "")
			Expect(on.Status).To(Equal(http.StatusOK))

			status = specStatusJSON(server)
			Expect(status.Auto).To(Equal(pixy.AutoFull))
		})
	})

	Context("audio", func() {
		DescribeTable("applies an audio mode, reports it, and names it in the toast",
			func(mode string, want pixy.AudioMode) {
				_, simulator := withPixySimulator()
				daemon := newSpecDaemon(pixy.DesiredIdle, testVideoDev, testHIDDev, simulator)
				server := specWebServer(daemon)

				patch := specPost(server, "/api/audio/"+mode, "")

				Expect(patch.Status).To(Equal(http.StatusOK))
				Expect(patch.Body).To(ContainSubstring("Audio: " + string(want)))

				status := specStatusJSON(server)
				Expect(status.Audio).To(Equal(want))
			},
			Entry("noise cancellation", "nc", pixy.AudioNC),
			Entry("live", "live", pixy.AudioLive),
			Entry("original", "org", pixy.AudioOriginal),
		)

		It("rejects an unknown audio mode with the error banner and keeps the mode", func() {
			_, simulator := withPixySimulator()
			daemon := newSpecDaemon(pixy.DesiredIdle, testVideoDev, testHIDDev, simulator)
			server := specWebServer(daemon)

			patch := specPost(server, "/api/audio/blorp", "")

			Expect(patch.Status).To(Equal(http.StatusOK))
			Expect(patch.Body).To(ContainSubstring("error-banner"))
			Expect(patch.Body).To(ContainSubstring("invalid audio mode"))

			status := specStatusJSON(server)
			Expect(status.Audio).To(Equal(pixy.AudioNC))
		})
	})

	Context("PTZ", func() {
		It("accepts a pan move and answers a patch-signals event", func() {
			_, simulator := withPixySimulator()
			daemon := newSpecDaemon(pixy.DesiredIdle, testVideoDev, testHIDDev, simulator)
			server := specWebServer(daemon)

			patch := specPost(server, "/api/ptz/pan", `{"pan":120}`)

			Expect(patch.Status).To(Equal(http.StatusOK))
			Expect(patch.Body).To(ContainSubstring("datastar-patch-signals"))
			Expect(patch.Body).NotTo(ContainSubstring("datastar-patch-elements"))
		})

		It("clamps a pan move beyond the hardware limit to the pan maximum", func() {
			_, simulator := withPixySimulator()
			calls := []v4l2Call{}
			daemon := newSpecDaemon(pixy.DesiredIdle, testVideoDev, testHIDDev, simulator, withCaptureV4L2(&calls))
			server := specWebServer(daemon)

			patch := specPost(server, "/api/ptz/pan", `{"pan":999}`)

			Expect(patch.Status).To(Equal(http.StatusOK))
			// V4L2 stores degrees as 3600 control units per degree.
			Expect(calls).To(ContainElement(v4l2Call{
				dev:  testVideoDev,
				ctrl: "pan_absolute",
				val:  strconv.Itoa(pixy.PanRange.Max * v4l2UnitsPerDegree),
			}))
		})

		DescribeTable("rejects a malformed PTZ request with a plain 400",
			func(path, body, message string) {
				_, simulator := withPixySimulator()
				daemon := newSpecDaemon(pixy.DesiredIdle, testVideoDev, testHIDDev, simulator)
				server := specWebServer(daemon)

				response := specPost(server, path, body)

				Expect(response.Status).To(Equal(http.StatusBadRequest))
				Expect(response.Body).To(ContainSubstring(message))
			},
			Entry("an unknown axis", "/api/ptz/wheel", "{}", "invalid axis"),
			Entry("a non-JSON body", "/api/ptz/pan", "not-json", "invalid signals"),
		)
	})

	Context("speed", func() {
		DescribeTable("stores a numeric speed and shows it in the panel signals",
			func(axis, signal string) {
				_, simulator := withPixySimulator()
				daemon := newSpecDaemon(pixy.DesiredIdle, testVideoDev, testHIDDev, simulator)
				server := specWebServer(daemon)

				patch := specPost(server, "/api/speed/"+axis, `{"`+signal+`":7}`)

				Expect(patch.Status).To(Equal(http.StatusOK))
				Expect(patch.Body).To(ContainSubstring(toastSpeedChanged))

				panel := specGet(server, "/panel")
				Expect(panel.Body).To(ContainSubstring(signal + ":7"))
			},
			Entry("pan", "pan", "speedPan"),
			Entry("tilt", "tilt", "speedTilt"),
			Entry("zoom", "zoom", "speedZoom"),
		)

		It("rejects a non-numeric speed with a plain 400", func() {
			_, simulator := withPixySimulator()
			daemon := newSpecDaemon(pixy.DesiredIdle, testVideoDev, testHIDDev, simulator)
			server := specWebServer(daemon)

			response := specPost(server, "/api/speed/pan", `{"speedPan":"fast"}`)

			Expect(response.Status).To(Equal(http.StatusBadRequest))
			Expect(response.Body).To(ContainSubstring("invalid signals"))
		})
	})

	Context("tracking variants", func() {
		DescribeTable("persists a variant and marks its panel segment active while tracking",
			func(variant string) {
				_, simulator := withPixySimulator()
				daemon := newSpecDaemon(pixy.DesiredTracking, testVideoDev, testHIDDev, simulator)
				server := specWebServer(daemon)

				patch := specPost(server, "/api/tracking/"+variant, "")

				Expect(patch.Status).To(Equal(http.StatusOK))
				Expect(patch.Body).To(ContainSubstring("datastar-patch-elements"))

				panel := specGet(server, "/panel")

				marker := `class="segment active" data-on:click="@post(&#39;/api/tracking/` + variant + `&#39;)"`
				Expect(panel.Body).To(ContainSubstring(marker))
			},
			Entry("none", "none"),
			Entry("face", "face"),
			Entry("half body", "halfbody"),
			Entry("full body", "fullbody"),
		)

		It("answers an unknown variant with the error banner", func() {
			_, simulator := withPixySimulator()
			daemon := newSpecDaemon(pixy.DesiredTracking, testVideoDev, testHIDDev, simulator)
			server := specWebServer(daemon)

			patch := specPost(server, "/api/tracking/sideways", "")

			Expect(patch.Status).To(Equal(http.StatusOK))
			Expect(patch.Body).To(ContainSubstring("error-banner"))
			Expect(patch.Body).To(ContainSubstring("usage: tracking"))
		})

		It("carries the seeded PTZ position into the panel patch instead of resetting it", func() {
			const (
				specPan  = 37
				specTilt = -12
				specZoom = 120
			)

			_, simulator := withPixySimulator()
			daemon := newSpecDaemon(pixy.DesiredTracking, testVideoDev, testHIDDev, simulator)
			server := specWebServer(daemon)

			daemon.ptzCache.Set(pixy.PTZValues{Pan: specPan, Tilt: specTilt, Zoom: specZoom}, ptzCacheTTL)

			patch := specPost(server, "/api/tracking/face", "")

			Expect(patch.Status).To(Equal(http.StatusOK))
			Expect(patch.Body).To(ContainSubstring("datastar-patch-elements"))
			Expect(patch.Body).To(ContainSubstring(
				fmt.Sprintf(`data-signals="{pan:%d,tilt:%d,zoom:%d,`, specPan, specTilt, specZoom),
			))
		})
	})

	Context("presets", func() {
		It("saves a preset that the panel lists and later patches carry", func() {
			_, simulator := withPixySimulator()
			daemon := newSpecDaemon(pixy.DesiredIdle, testVideoDev, testHIDDev, simulator)
			server := specWebServer(daemon)

			saved := specPost(server, "/api/preset/save/desk", "")
			Expect(saved.Status).To(Equal(http.StatusOK))

			panel := specGet(server, "/panel")
			Expect(panel.Body).To(ContainSubstring("/api/preset/load/desk"))

			next := specPost(server, "/api/audio/nc", "")
			Expect(next.Body).To(ContainSubstring("/api/preset/load/desk"))
		})

		DescribeTable("rejects an ill-formed name with the validation status and stores nothing",
			func(name string) {
				_, simulator := withPixySimulator()
				daemon := newSpecDaemon(pixy.DesiredIdle, testVideoDev, testHIDDev, simulator)
				server := specWebServer(daemon)

				response := specPost(server, "/api/preset/save/"+url.PathEscape(name), "")

				validation := pixy.ValidatePresetName(name)
				Expect(validation).NotTo(Succeed())
				Expect(response.Status).To(Equal(errorfamily.HTTPStatus(validation)))

				panel := specGet(server, "/panel")
				Expect(panel.Body).NotTo(ContainSubstring("preset-chip"))
			},
			Entry("a backslash", `a\b`),
			Entry("only spaces", "  "),
			Entry("a control character", "bell\aroom"),
			Entry("one rune over the limit", strings.Repeat("n", pixy.MaxPresetNameLength+1)),
		)

		It("refuses a preset beyond the store capacity with the error banner", func() {
			_, simulator := withPixySimulator()
			daemon := newSpecDaemon(pixy.DesiredIdle, testVideoDev, testHIDDev, simulator)
			server := specWebServer(daemon)

			for i := range pixy.MaxPresets {
				response := specPost(server, "/api/preset/save/spot-"+fmt.Sprintf("%02d", i), "")

				Expect(response.Status).To(Equal(http.StatusOK))
				Expect(response.Body).NotTo(ContainSubstring("error-banner"))
			}

			overflow := specPost(server, "/api/preset/save/overflow", "")

			Expect(overflow.Status).To(Equal(http.StatusOK))
			Expect(overflow.Body).To(ContainSubstring("error-banner"))
			Expect(overflow.Body).To(ContainSubstring("preset limit reached"))

			panel := specGet(server, "/panel")
			Expect(panel.Body).To(ContainSubstring(
				fmt.Sprintf("%d/%d", pixy.MaxPresets, pixy.MaxPresets),
			))
		})

		It("loads a saved preset without an error banner", func() {
			_, simulator := withPixySimulator()
			daemon := newSpecDaemon(pixy.DesiredIdle, testVideoDev, testHIDDev, simulator)
			server := specWebServer(daemon)

			saved := specPost(server, "/api/preset/save/desk", "")
			Expect(saved.Status).To(Equal(http.StatusOK))

			loaded := specPost(server, "/api/preset/load/desk", "")

			Expect(loaded.Status).To(Equal(http.StatusOK))
			Expect(loaded.Body).To(ContainSubstring("datastar-patch-elements"))
			Expect(loaded.Body).NotTo(ContainSubstring("error-banner"))
		})

		It("deletes a saved preset so the panel stops listing it", func() {
			_, simulator := withPixySimulator()
			daemon := newSpecDaemon(pixy.DesiredIdle, testVideoDev, testHIDDev, simulator)
			server := specWebServer(daemon)

			saved := specPost(server, "/api/preset/save/desk", "")
			Expect(saved.Status).To(Equal(http.StatusOK))

			deleted := specPost(server, "/api/preset/delete/desk", "")
			Expect(deleted.Status).To(Equal(http.StatusOK))

			panel := specGet(server, "/panel")
			Expect(panel.Body).NotTo(ContainSubstring("preset-chip"))
		})

		It("answers deleting a missing preset with the error banner", func() {
			_, simulator := withPixySimulator()
			daemon := newSpecDaemon(pixy.DesiredIdle, testVideoDev, testHIDDev, simulator)
			server := specWebServer(daemon)

			patch := specPost(server, "/api/preset/delete/ghost", "")

			Expect(patch.Status).To(Equal(http.StatusOK))
			Expect(patch.Body).To(ContainSubstring("error-banner"))
			Expect(patch.Body).To(ContainSubstring("preset not found"))
		})

		It("answers a pull with the sweep summary in a panel patch", func() {
			_, simulator := withPixySimulator()
			daemon := newSpecDaemon(pixy.DesiredIdle, testVideoDev, testHIDDev, simulator)
			server := specWebServer(daemon)

			patch := specPost(server, "/api/preset/pull", "")

			Expect(patch.Status).To(Equal(http.StatusOK))
			Expect(patch.Body).To(ContainSubstring("datastar-patch-elements"))
			// The default simulator answers every slot mode-only, so nothing lands.
			Expect(patch.Body).To(ContainSubstring("preset pull"))
			Expect(patch.Body).To(ContainSubstring("no slot positions"))
			Expect(patch.Body).NotTo(ContainSubstring("error-banner"))
		})
	})

	Context("when no camera is connected", func() {
		DescribeTable("keeps the mode intent and answers the error banner instead of a success toast",
			func(endpoint, successToast string) {
				daemon := newSpecDaemon(pixy.DesiredIdle, "", "")
				server := specWebServer(daemon)

				patch := specPost(server, endpoint, "")

				Expect(patch.Status).To(Equal(http.StatusOK))
				Expect(patch.Body).To(ContainSubstring("error-banner"))
				Expect(patch.Body).To(ContainSubstring("not connected"))

				if successToast != "" {
					Expect(patch.Body).NotTo(ContainSubstring(successToast))
				}

				status := specStatusJSON(server)
				Expect(status.Camera).To(Equal(pixy.StateIdle))
			},
			Entry("tracking", "/api/track", toastTrackingEnabled),
			Entry("idle", "/api/idle", toastCameraIdle),
			Entry("privacy", "/api/privacy", toastPrivacyOn),
			Entry("toggle privacy", "/api/toggle-privacy", ""),
		)

		It("answers a preset save with the device-not-found error banner", func() {
			daemon := newSpecDaemon(pixy.DesiredIdle, "", "")
			server := specWebServer(daemon)

			patch := specPost(server, "/api/preset/save/desk", "")

			Expect(patch.Status).To(Equal(http.StatusOK))
			Expect(patch.Body).To(ContainSubstring("error-banner"))
			Expect(patch.Body).To(ContainSubstring("device not found"))

			panel := specGet(server, "/panel")
			Expect(panel.Body).NotTo(ContainSubstring("preset-chip"))
		})

		It("answers a preset push with the error banner", func() {
			daemon := newSpecDaemon(pixy.DesiredIdle, "", "")
			setPresets(daemon, pixy.PresetMap{
				"desk": pixy.PTZValues{Pan: pixy.PanRange.Max, Tilt: pixy.TiltRange.Max, Zoom: pixy.ZoomRange.Max},
			})
			server := specWebServer(daemon)

			patch := specPost(server, "/api/preset/push/desk", "")

			Expect(patch.Status).To(Equal(http.StatusOK))
			Expect(patch.Body).To(ContainSubstring("error-banner"))
		})
	})
})
