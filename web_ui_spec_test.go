//go:build linux

package main

import (
	"bytes"
	"fmt"
	"net/http"
	"strings"

	pixy "github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	"github.com/larsartmann/go-datastar/static"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// renderedCounts pins the element counts the panel promises, named so the
// spec bodies carry named words instead of bare numerals.
const (
	modeCardTotal    = 3
	ptzSliderTotal   = 3
	speedSliderTotal = 3
)

// renderPage renders the full control panel page into HTML, failing the spec
// on a template error.
func renderPage(status webStatus) string {
	GinkgoHelper()

	var buf bytes.Buffer

	err := page(status).Render(GinkgoT().Context(), &buf)
	Expect(err).NotTo(HaveOccurred())

	return buf.String()
}

// renderPanel renders the morphable status panel fragment into HTML, failing
// the spec on a template error.
func renderPanel(status webStatus) string {
	GinkgoHelper()

	var buf bytes.Buffer

	err := statusPanel(status).Render(GinkgoT().Context(), &buf)
	Expect(err).NotTo(HaveOccurred())

	return buf.String()
}

// onlineStatus returns a healthy baseline for a controllable tracking camera;
// every spec copies it and tweaks only the fields under test.
func onlineStatus() webStatus {
	GinkgoHelper()

	status := webStatus{
		Zoom:         pixy.ZoomDefault,
		Camera:       pixy.StateTracking,
		Audio:        pixy.AudioNC,
		Auto:         pixy.AutoFull,
		Online:       true,
		Controllable: true,
		Device:       testVideoDev,
		Model:        "EMEET PIXY",
		Version:      "1.2.3",
		TrackMode:    pixy.TrackFace.String(),
	}

	return status
}

var _ = Describe("Web control panel", func() {
	Describe("page shell", func() {
		It("declares English as the document language", func() {
			html := renderPage(onlineStatus())

			Expect(html).To(ContainSubstring(`<html lang="en">`))
		})

		DescribeTable(
			"names the displayed camera state in the document title",
			func(camera pixy.CameraState, want string) {
				status := onlineStatus()
				status.Camera = camera

				html := renderPage(status)

				Expect(html).To(ContainSubstring(want))
			},
			Entry(
				"tracking",
				pixy.StateTracking,
				`<title data-text="'EMEET PIXY — ' + $documentTitle">EMEET PIXY — tracking</title>`,
			),
			Entry(
				"privacy",
				pixy.StatePrivacy,
				`<title data-text="'EMEET PIXY — ' + $documentTitle">EMEET PIXY — privacy</title>`,
			),
			Entry(
				"offline",
				pixy.StateOffline,
				`<title data-text="'EMEET PIXY — ' + $documentTitle">EMEET PIXY — offline</title>`,
			),
		)

		DescribeTable("shows the connectivity badge matching the device state",
			func(online bool, want, other string) {
				status := onlineStatus()
				status.Online = online

				html := renderPage(status)

				Expect(html).To(ContainSubstring(want))
				Expect(html).NotTo(ContainSubstring(other))
			},
			Entry("an online device", true,
				`<span id="device-badge" class="header-badge header-badge-online">Online</span>`,
				`<span id="device-badge" class="header-badge header-badge-offline">`),
			Entry("a missing device", false,
				`<span id="device-badge" class="header-badge header-badge-offline">Offline</span>`,
				`<span id="device-badge" class="header-badge header-badge-online">`),
		)

		It("boots the live-update stream over server-sent events", func() {
			html := renderPage(onlineStatus())

			Expect(
				html,
			).To(ContainSubstring(`data-init="@get('/ui/events', {openWhenHidden: true})"`))
		})

		It("loads the versioned DataStar client, app script and stylesheet", func() {
			html := renderPage(onlineStatus())

			Expect(
				html,
			).To(ContainSubstring(`<script type="module" src="/static/datastar.js?v=` + static.Version + `"></script>`))
			Expect(html).To(ContainSubstring(`<script src="/static/app.js?v=1.2.3"></script>`))
			Expect(
				html,
			).To(ContainSubstring(`<link rel="stylesheet" href="/static/style.css?v=1.2.3">`))
		})

		It("keeps the offline connection banner hidden until the stream drops", func() {
			html := renderPage(onlineStatus())

			Expect(
				html,
			).To(ContainSubstring(`<div id="offline-banner" class="offline-banner" style="display:none" role="alert">`))
		})

		It("omits the degraded banner while the daemon runs healthy", func() {
			html := renderPage(onlineStatus())

			Expect(html).NotTo(ContainSubstring("degraded-banner"))
		})

		Context("when the daemon runs degraded", func() {
			It("alerts with the joined degradation reasons", func() {
				status := onlineStatus()
				status.Degraded = true
				status.DegradedReasons = []string{"web-server", "socket-accept"}

				html := renderPage(status)

				Expect(
					html,
				).To(ContainSubstring(`<div id="degraded-banner" class="degraded-banner" role="alert">`))
				Expect(html).To(ContainSubstring("restart fixes it): web-server, socket-accept"))
			})
		})

		Context("when the camera is online", func() {
			It("streams the live preview from the MJPEG endpoint", func() {
				html := renderPage(onlineStatus())

				Expect(html).To(ContainSubstring(`<img src="/api/stream" id="preview-img"`))
			})

			It(
				"replaces the live preview with a privacy placeholder while privacy is active",
				func() {
					status := onlineStatus()
					status.Camera = pixy.StatePrivacy

					html := renderPage(status)

					Expect(
						html,
					).To(ContainSubstring(`class="preview-placeholder preview-privacy" role="status"`))
					Expect(html).To(ContainSubstring(`Privacy mode: lens covered`))
					Expect(html).NotTo(ContainSubstring(`id="preview-img"`))
					Expect(html).NotTo(ContainSubstring(`id="snapshot-btn"`))
					Expect(html).To(ContainSubstring(`header-badge-online`))
				},
			)

			It("keeps the in-use fallback hidden behind the live feed", func() {
				html := renderPage(onlineStatus())

				Expect(
					html,
				).To(ContainSubstring(`<div id="preview-fallback" class="preview-placeholder" style="display:none`))
			})

			It("labels the snapshot action Take snapshot", func() {
				html := renderPage(onlineStatus())

				Expect(
					html,
				).To(ContainSubstring(`<button class="preview-snapshot" id="snapshot-btn" type="button" aria-label="Take snapshot">`))
				Expect(html).To(ContainSubstring(`<span>Snapshot</span>`))
			})
		})

		Context("when no camera device is connected", func() {
			It("shows the Camera offline placeholder without preview or snapshot", func() {
				status := onlineStatus()
				status.Online = false
				status.Device = ""

				html := renderPage(status)

				Expect(html).To(ContainSubstring(`<div>Camera offline</div>`))
				Expect(html).NotTo(ContainSubstring(`id="preview-img"`))
				Expect(html).NotTo(ContainSubstring(`id="snapshot-btn"`))
			})
		})

		It("always ships the shortcut legend, its floating button and the toast container", func() {
			html := renderPage(onlineStatus())

			Expect(
				html,
			).To(ContainSubstring(`<aside class="shortcut-legend" id="shortcut-legend" hidden>`))
			Expect(html).To(ContainSubstring(`<button class="shortcut-fab" id="shortcut-fab"`))
			Expect(html).To(ContainSubstring(`<div id="toast-container"></div>`))
		})

		Context("when the real HTTP stack serves the panel", func() {
			It("answers the index with the tracking title and the status panel", func() {
				daemon := newSpecDaemon(
					pixy.DesiredTracking,
					testVideoDev,
					testHIDDev,
					withNoopTracking(),
					withNoopAudio(),
				)
				server := specWebServer(daemon)

				resp := specGet(server, "/")

				Expect(resp.Status).To(Equal(http.StatusOK))
				Expect(
					resp.Body,
				).To(ContainSubstring(`<title data-text="'EMEET PIXY — ' + $documentTitle">EMEET PIXY — tracking</title>`))
				Expect(resp.Body).To(ContainSubstring(`id="status-panel"`))
				Expect(resp.Body).To(ContainSubstring(`class="mode-card mode-track active"`))
			})

			It(
				"answers the deviceless index with the offline badge and the camera placeholder",
				func() {
					daemon := newSpecDaemon(pixy.DesiredPrivacy, "", "")
					server := specWebServer(daemon)

					resp := specGet(server, "/")

					Expect(resp.Status).To(Equal(http.StatusOK))
					// The panel titles the desired intent; only the badge and
					// the preview placeholder observe connectivity.
					Expect(
						resp.Body,
					).To(ContainSubstring(`<title data-text="'EMEET PIXY — ' + $documentTitle">EMEET PIXY — privacy</title>`))
					Expect(
						resp.Body,
					).To(ContainSubstring(`<span id="device-badge" class="header-badge header-badge-offline">Offline</span>`))
					Expect(resp.Body).To(ContainSubstring(`<div>Camera offline</div>`))
					Expect(resp.Body).NotTo(ContainSubstring(`id="preview-img"`))
				},
			)

			It("exposes the status panel fragment at /panel", func() {
				daemon := newSpecDaemon(
					pixy.DesiredTracking,
					testVideoDev,
					testHIDDev,
					withNoopTracking(),
					withNoopAudio(),
				)
				server := specWebServer(daemon)

				resp := specGet(server, "/panel")

				Expect(resp.Status).To(Equal(http.StatusOK))
				Expect(resp.Body).To(ContainSubstring(`id="status-panel"`))
				Expect(resp.Body).To(ContainSubstring(`class="mode-card mode-track active"`))
				Expect(resp.Body).NotTo(ContainSubstring("<title>"))
			})
		})
	})

	Describe("status panel", func() {
		It("omits the error banner while no error is reported", func() {
			html := renderPanel(onlineStatus())

			Expect(html).NotTo(ContainSubstring("error-banner"))
		})

		Context("when an error is reported", func() {
			It("surfaces the message in a role-alert banner", func() {
				status := onlineStatus()
				status.Error = "Battery read failed"

				html := renderPanel(status)

				Expect(
					html,
				).To(ContainSubstring(`<div class="error-banner" role="alert">Battery read failed</div>`))
			})
		})

		Context("when an unsupported device is detected", func() {
			const fullHint = "EMEET C960 (USB product ID 0x003f) is recognized but not controllable: " +
				"update the firmware to control it from the panel"

			It("explains the offline device with the short hint and the full tooltip", func() {
				status := onlineStatus()
				status.Online = false
				status.Controllable = false
				status.Device = ""
				status.UnsupportedHint = fullHint

				html := renderPanel(status)

				Expect(html).To(ContainSubstring(
					`<div class="unsupported-hint" role="note" title="` + fullHint + `">`,
				))
				Expect(
					html,
				).To(ContainSubstring("is recognized but not controllable — hover for details"))
			})

			It("suppresses the hint while the device is online", func() {
				status := onlineStatus()
				status.UnsupportedHint = fullHint

				html := renderPanel(status)

				Expect(html).NotTo(ContainSubstring(`class="unsupported-hint"`))
			})
		})

		It("omits the in-call strip between calls", func() {
			html := renderPanel(onlineStatus())

			Expect(html).NotTo(ContainSubstring("status-strip"))
		})

		Context("during a call", func() {
			It("raises the In call strip", func() {
				status := onlineStatus()
				status.InCall = true

				html := renderPanel(status)

				Expect(
					html,
				).To(ContainSubstring(`<div class="status-strip"><span class="status-call-dot"></span> In call</div>`))
			})
		})

		Context("while a camera-mode write is still being reasserted", func() {
			It("warns that the camera keeps retrying the mode", func() {
				status := onlineStatus()
				status.CameraReassertPending = true

				html := renderPanel(status)

				Expect(
					html,
				).To(ContainSubstring(`<div id="reassert-pending" class="degraded-banner" role="status">`))
				Expect(
					html,
				).To(ContainSubstring("Camera mode pending — still being confirmed on hardware; the camera will retry automatically"))
			})

			It("hides the warning once the reassert settles", func() {
				status := onlineStatus()
				status.CameraReassertPending = false

				html := renderPanel(status)

				Expect(html).NotTo(ContainSubstring(`id="reassert-pending"`))
			})
		})

		It("renders exactly three mode cards posting to their mode endpoints", func() {
			html := renderPanel(onlineStatus())

			Expect(strings.Count(html, `class="mode-card`)).To(Equal(modeCardTotal))
			Expect(html).To(ContainSubstring(`data-on:click="@post(&#39;/ui/track&#39;)"`))
			Expect(html).To(ContainSubstring(`data-on:click="@post(&#39;/ui/idle&#39;)"`))
			Expect(html).To(ContainSubstring(`data-on:click="@post(&#39;/ui/privacy&#39;)"`))
		})

		DescribeTable("activates exactly the card matching the camera mode",
			func(camera pixy.CameraState, active string, dormant []string) {
				status := onlineStatus()
				status.Camera = camera

				html := renderPanel(status)

				Expect(html).To(ContainSubstring(active))

				for _, other := range dormant {
					Expect(html).NotTo(ContainSubstring(other))
				}
			},
			Entry(
				"tracking",
				pixy.StateTracking,
				`class="mode-card mode-track active"`,
				[]string{
					`class="mode-card mode-idle active"`,
					`class="mode-card mode-privacy active"`,
				},
			),
			Entry(
				"idling",
				pixy.StateIdle,
				`class="mode-card mode-idle active"`,
				[]string{
					`class="mode-card mode-track active"`,
					`class="mode-card mode-privacy active"`,
				},
			),
			Entry(
				"privacy",
				pixy.StatePrivacy,
				`class="mode-card mode-privacy active"`,
				[]string{
					`class="mode-card mode-track active"`,
					`class="mode-card mode-idle active"`,
				},
			),
		)

		Context("when the camera is not controllable", func() {
			It("disables every mode card", func() {
				status := onlineStatus()
				status.Controllable = false

				html := renderPanel(status)

				Expect(
					html,
				).To(ContainSubstring(`aria-label="Track" aria-current="true" disabled=""`))
				Expect(html).To(ContainSubstring(`aria-label="Idle" disabled=""`))
				Expect(html).To(ContainSubstring(`aria-label="Privacy" disabled=""`))
			})

			It("disables the audio segments", func() {
				status := onlineStatus()
				status.Controllable = false

				html := renderPanel(status)

				Expect(html).To(ContainSubstring(`aria-label="Noise Cancel" disabled=""`))
				Expect(html).To(ContainSubstring(`aria-label="Live" disabled=""`))
				Expect(html).To(ContainSubstring(`aria-label="Original" disabled=""`))
			})

			It("disables the gesture switch", func() {
				status := onlineStatus()
				status.Controllable = false

				html := renderPanel(status)

				Expect(
					html,
				).To(ContainSubstring(`aria-labelledby="gesture-label" role="switch" aria-checked="false" disabled=""`))
			})

			It("hides the tracking variants", func() {
				status := onlineStatus()
				status.Controllable = false

				html := renderPanel(status)

				Expect(html).NotTo(ContainSubstring("tracking-variants"))
			})
		})

		It("renders the tracking variants while a controllable camera tracks", func() {
			html := renderPanel(onlineStatus())

			Expect(html).To(ContainSubstring(`aria-label="Tracking variant"`))
			Expect(html).To(ContainSubstring(`>None</button>`))
			Expect(html).To(ContainSubstring(`>Face</button>`))
			Expect(html).To(ContainSubstring(`>Half Body</button>`))
			Expect(html).To(ContainSubstring(`>Full Body</button>`))
		})

		// NNTin/emeet-pixyd#12: the PIXY firmware tracks only while it streams video.
		It("says that tracking needs a video stream while a controllable camera tracks", func() {
			html := renderPanel(onlineStatus())

			Expect(html).To(ContainSubstring(`id="tracking-stream-note"`))
			Expect(html).To(ContainSubstring("follows you only while video streams"))
		})

		It("leaves the stream note out while the camera does not track", func() {
			status := onlineStatus()
			status.Camera = pixy.StateIdle

			Expect(renderPanel(status)).NotTo(ContainSubstring("tracking-stream-note"))
		})

		DescribeTable(
			"marks the active tracking variant",
			func(variant pixy.TargetTrackMode, want string) {
				status := onlineStatus()
				status.TrackMode = variant.String()

				html := renderPanel(status)

				Expect(html).To(ContainSubstring(want))
			},
			Entry(
				"none",
				pixy.TrackNone,
				`class="segment active" data-on:click="@post(&#39;/ui/tracking/none&#39;)"`,
			),
			Entry(
				"face",
				pixy.TrackFace,
				`class="segment active" data-on:click="@post(&#39;/ui/tracking/face&#39;)"`,
			),
			Entry(
				"half body",
				pixy.TrackHalfBody,
				`class="segment active" data-on:click="@post(&#39;/ui/tracking/halfbody&#39;)"`,
			),
			Entry(
				"full body",
				pixy.TrackFullBody,
				`class="segment active" data-on:click="@post(&#39;/ui/tracking/fullbody&#39;)"`,
			),
		)

		DescribeTable(
			"marks the active audio mode",
			func(mode pixy.AudioMode, want string) {
				status := onlineStatus()
				status.Audio = mode

				html := renderPanel(status)

				Expect(html).To(ContainSubstring(want))
			},
			Entry(
				"noise cancellation",
				pixy.AudioNC,
				`class="segment active" data-on:click="@post(&#39;/ui/audio/nc&#39;)"`,
			),
			Entry(
				"live",
				pixy.AudioLive,
				`class="segment active" data-on:click="@post(&#39;/ui/audio/live&#39;)"`,
			),
			Entry(
				"original",
				pixy.AudioOriginal,
				`class="segment active" data-on:click="@post(&#39;/ui/audio/org&#39;)"`,
			),
		)

		DescribeTable("reports the gesture switch state",
			func(switchOn bool, classWant, ariaWant string) {
				status := onlineStatus()
				status.Gesture = switchOn

				html := renderPanel(status)

				Expect(html).To(ContainSubstring(classWant))
				Expect(html).To(ContainSubstring(ariaWant))
			},
			Entry("on", true,
				`class="toggle on" data-on:click="@post('/ui/gesture')"`,
				`aria-labelledby="gesture-label" role="switch" aria-checked="true"`),
			Entry("off", false,
				`class="toggle" data-on:click="@post('/ui/gesture')"`,
				`aria-labelledby="gesture-label" role="switch" aria-checked="false"`),
		)

		It("omits the battery row while the device reports none", func() {
			html := renderPanel(onlineStatus())

			Expect(html).NotTo(ContainSubstring(`<span class="toggle-label">Battery</span>`))
		})

		Context("when the device reports a battery", func() {
			It("shows the battery reading", func() {
				status := onlineStatus()
				status.Battery = "87% (charging)"

				html := renderPanel(status)

				Expect(
					html,
				).To(ContainSubstring(`<span class="toggle-label">Battery</span> <span class="toggle-desc">87% (charging)</span>`))
			})
		})

		DescribeTable("reflects the auto mode in the switch and its badge",
			func(mode pixy.AutoMode, wants, forbids []string) {
				status := onlineStatus()
				status.Auto = mode

				html := renderPanel(status)

				for _, want := range wants {
					Expect(html).To(ContainSubstring(want))
				}

				for _, forbid := range forbids {
					Expect(html).NotTo(ContainSubstring(forbid))
				}
			},
			Entry("off", pixy.AutoOff,
				[]string{
					`class="toggle" data-on:click="@post('/ui/auto')"`,
					`aria-labelledby="auto-label" role="switch" aria-checked="false"`,
				},
				[]string{
					`Auto Mode <span class="badge-mini">`,
					`class="toggle on" data-on:click="@post('/ui/auto')"`,
				}),
			Entry("full", pixy.AutoFull,
				[]string{
					`class="toggle on" data-on:click="@post('/ui/auto')"`,
					`aria-labelledby="auto-label" role="switch" aria-checked="true"`,
					`Auto Mode <span class="badge-mini">full</span>`,
				},
				[]string{`aria-labelledby="auto-label" role="switch" aria-checked="false"`}),
			Entry("tracking-only", pixy.AutoTrackingOnly,
				[]string{
					`class="toggle on" data-on:click="@post('/ui/auto')"`,
					`aria-labelledby="auto-label" role="switch" aria-checked="true"`,
					`Auto Mode <span class="badge-mini">tracking-only</span>`,
				},
				[]string{`aria-labelledby="auto-label" role="switch" aria-checked="false"`}),
			Entry("privacy-only", pixy.AutoPrivacyOnly,
				[]string{
					`class="toggle on" data-on:click="@post('/ui/auto')"`,
					`aria-labelledby="auto-label" role="switch" aria-checked="true"`,
					`Auto Mode <span class="badge-mini">privacy-only</span>`,
				},
				[]string{`aria-labelledby="auto-label" role="switch" aria-checked="false"`}),
		)

		Context("when the device is offline", func() {
			It("disables the auto switch", func() {
				status := onlineStatus()
				status.Online = false
				status.Controllable = false

				html := renderPanel(status)

				Expect(
					html,
				).To(ContainSubstring(`aria-labelledby="auto-label" role="switch" aria-checked="true" disabled=""`))
			})

			It("mutes the position card with a connect hint", func() {
				status := onlineStatus()
				status.Online = false
				status.Controllable = false
				status.Device = ""

				html := renderPanel(status)

				Expect(html).To(ContainSubstring(`<div class="card card-muted">`))
				Expect(html).To(ContainSubstring(`Connect device to control position`))
				Expect(html).NotTo(ContainSubstring(`id="slider-pan"`))
				Expect(html).NotTo(ContainSubstring(`id="speed-slider-pan"`))
			})
		})

		Context("when the camera is online", func() {
			It("binds the pan, tilt and zoom sliders to their signal ranges", func() {
				html := renderPanel(onlineStatus())

				Expect(html).To(ContainSubstring(`id="slider-pan" min="-150" max="150" value="0"`))
				Expect(html).To(ContainSubstring(`id="slider-tilt" min="-90" max="90" value="0"`))
				Expect(
					html,
				).To(ContainSubstring(`id="slider-zoom" min="100" max="150" value="100"`))
				Expect(strings.Count(html, `id="slider-`)).To(Equal(ptzSliderTotal))
			})

			It("seeds the DataStar signals with the current position and speeds", func() {
				html := renderPanel(onlineStatus())

				Expect(
					html,
				).To(ContainSubstring(`data-signals="{pan:0,tilt:0,zoom:100,speedPan:0,speedTilt:0,speedZoom:0,presetName:&#39;&#39;}"`))
			})

			It("aims the PTZ radar at the current position", func() {
				html := renderPanel(onlineStatus())

				Expect(
					html,
				).To(ContainSubstring(`class="ptz-radar" style="--pan-x: 50.0%; --pan-y: 50.0%; --zoom-pct: 0.0%;"`))
			})

			It("offers the three motor speed sliders on the zero-to-hundred scale", func() {
				html := renderPanel(onlineStatus())

				Expect(
					html,
				).To(ContainSubstring(`id="speed-slider-pan" min="0" max="100" step="1"`))
				Expect(
					html,
				).To(ContainSubstring(`id="speed-slider-tilt" min="0" max="100" step="1"`))
				Expect(
					html,
				).To(ContainSubstring(`id="speed-slider-zoom" min="0" max="100" step="1"`))
				Expect(
					strings.Count(html, `class="ptz-slider speed-slider"`),
				).To(Equal(speedSliderTotal))
			})

			It("offers the center camera action", func() {
				html := renderPanel(onlineStatus())

				Expect(html).To(ContainSubstring(`data-on:click="@post('/ui/center')"`))
				Expect(
					html,
				).To(ContainSubstring(`aria-label="Center camera">Center<span class="kbd">C</span>`))
			})
		})

		DescribeTable(
			"renders extreme positions without error",
			func(values pixy.PTZValues, want string) {
				status := onlineStatus()
				status.PTZValues = values

				html := renderPanel(status)

				Expect(html).To(ContainSubstring(want))
			},
			Entry(
				"pan at the left limit",
				pixy.PTZValues{Pan: pixy.PanRange.Min, Zoom: pixy.ZoomDefault},
				`--pan-x: 0.0%`,
			),
			Entry(
				"pan at the right limit",
				pixy.PTZValues{Pan: pixy.PanRange.Max, Zoom: pixy.ZoomDefault},
				`--pan-x: 100.0%`,
			),
			Entry(
				"tilt at the bottom limit",
				pixy.PTZValues{Tilt: pixy.TiltRange.Min, Zoom: pixy.ZoomDefault},
				`--pan-y: 100.0%`,
			),
			Entry(
				"tilt at the top limit",
				pixy.PTZValues{Tilt: pixy.TiltRange.Max, Zoom: pixy.ZoomDefault},
				`--pan-y: 0.0%`,
			),
			Entry(
				"zoom at the wide limit",
				pixy.PTZValues{Zoom: pixy.ZoomRange.Min},
				`--zoom-pct: 0.0%`,
			),
			Entry(
				"zoom at the tele limit",
				pixy.PTZValues{Zoom: pixy.ZoomRange.Max},
				`--zoom-pct: 100.0%`,
			),
		)

		It("shows the preset controls without chips while none are saved", func() {
			html := renderPanel(onlineStatus())

			Expect(html).To(ContainSubstring(`id="preset-name-input"`))
			Expect(html).To(ContainSubstring(`id="preset-save-btn"`))
			Expect(html).NotTo(ContainSubstring(`class="preset-chips"`))
			Expect(html).NotTo(ContainSubstring(`class="preset-count"`))
		})

		Context("when presets are saved", func() {
			It("lists one chip per saved preset with its load and delete actions", func() {
				status := onlineStatus()
				status.PresetNames = []string{"Balcony", "Desk shelf"}

				html := renderPanel(status)

				Expect(html).To(ContainSubstring(`<span class="preset-count">2/16</span>`))
				Expect(html).To(ContainSubstring(`<option value="Balcony"></option>`))
				Expect(
					html,
				).To(ContainSubstring(`data-on:click="@post(&#39;/ui/preset/load/Balcony&#39;)"`))
				Expect(
					html,
				).To(ContainSubstring(`data-on:click="@post(&#39;/ui/preset/load/Desk shelf&#39;)"`))
				Expect(
					html,
				).To(ContainSubstring(`data-on:click="@post(&#39;/ui/preset/delete/Balcony&#39;)"`))
			})

			It("marks the collection as full at the preset limit", func() {
				status := onlineStatus()

				names := make([]string, pixy.MaxPresets)
				for i := range names {
					names[i] = fmt.Sprintf("Slot %02d", i)
				}

				status.PresetNames = names

				html := renderPanel(status)

				Expect(html).To(ContainSubstring(
					fmt.Sprintf(
						`<span class="preset-count">%d/%d</span>`,
						pixy.MaxPresets,
						pixy.MaxPresets,
					),
				))
			})
		})

		It("offers the state sync and device probe actions", func() {
			html := renderPanel(onlineStatus())

			Expect(html).To(ContainSubstring(`data-on:click="@post('/ui/sync')"`))
			Expect(html).To(ContainSubstring(`aria-label="Sync state">Sync</button>`))
			Expect(html).To(ContainSubstring(`data-on:click="@post('/ui/probe')"`))
			Expect(html).To(ContainSubstring(`aria-label="Probe devices">Probe</button>`))
		})

		It("shows the camera model while it is known", func() {
			html := renderPanel(onlineStatus())

			Expect(
				html,
			).To(ContainSubstring(`<span class="last-synced footer-model">EMEET PIXY</span>`))
		})

		It("omits the model line while the model is unknown", func() {
			status := onlineStatus()
			status.Model = ""

			html := renderPanel(status)

			Expect(html).NotTo(ContainSubstring("footer-model"))
		})

		It("stamps the last sync time and version after a sync", func() {
			status := onlineStatus()
			status.LastSynced = "3 minutes ago"

			html := renderPanel(status)

			Expect(html).To(ContainSubstring(`Last synced 3 minutes ago · v1.2.3`))
		})

		It("shows only the version while nothing has synced", func() {
			html := renderPanel(onlineStatus())

			Expect(html).To(ContainSubstring(`<span class="last-synced">v1.2.3</span>`))
			Expect(html).NotTo(ContainSubstring("Last synced"))
		})

		It("omits the update link while no release is known", func() {
			html := renderPanel(onlineStatus())

			Expect(html).NotTo(ContainSubstring("update-available"))
		})

		Context("when a newer release exists", func() {
			It("links the release page with the available version", func() {
				status := onlineStatus()
				status.Update = &UpdateInfo{
					Version: "1.3.0",
					URL:     "https://github.com/LarsArtmann/emeet-pixyd/releases/tag/v1.3.0",
				}

				html := renderPanel(status)

				Expect(
					html,
				).To(ContainSubstring(`<a class="last-synced update-available" href="https://github.com/LarsArtmann/emeet-pixyd/releases/tag/v1.3.0"`))
				Expect(html).To(ContainSubstring(`rel="noopener"`))
				Expect(html).To(ContainSubstring(`>1.3.0 available</a>`))
			})
		})
	})
})
