//go:build linux

package main

import (
	"bufio"
	"context"
	"encoding/json/v2"
	"net/http"
	"net/http/httptest"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	"github.com/larsartmann/go-datastar/static"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// sseLineQueueCapacity buffers streamed event lines between the reader
// goroutine and the Eventually assertions draining them.
const sseLineQueueCapacity = 16

// statusJSON mirrors the widget-facing /api/status fields this suite pins,
// typed through the domain vocabulary so a JSON spelling change surfaces as
// a compile error here too.
type statusJSON struct {
	Camera       pixy.CameraState `json:"camera"`
	Device       string           `json:"device"`
	Model        string           `json:"model"`
	Online       bool             `json:"online"`
	Controllable bool             `json:"controllable"`
	InCall       bool             `json:"inCall"`
	Auto         pixy.AutoMode    `json:"auto"`
	Audio        pixy.AudioMode   `json:"audio"`
	Gesture      bool             `json:"gesture"`
	Version      string           `json:"version"`
	Degraded     bool             `json:"degraded"`
}

// healthJSON mirrors the /api/health body fields the suite asserts on.
type healthJSON struct {
	Status   string `json:"status"`
	Version  string `json:"version"`
	Degraded bool   `json:"degraded"`
}

// specStatusJSON fetches the /api/status contract and decodes it, asserting
// the always-answers-200 guarantee on the way.
func specStatusJSON(server *httptest.Server) statusJSON {
	response := specGet(server, "/api/status")
	Expect(response.Status).To(Equal(http.StatusOK))

	var payload statusJSON
	Expect(json.Unmarshal([]byte(response.Body), &payload)).To(Succeed())

	return payload
}

// specEventStream opens the daemon's SSE event stream on a cancellable
// request context and returns the response plus a channel of the stream's
// lines; cancellation and the body close are registered as cleanup.
func specEventStream(server *httptest.Server) (*http.Response, <-chan string) {
	streamCtx, cancelStream := context.WithCancel(GinkgoT().Context())
	DeferCleanup(cancelStream)

	request, requestErr := http.NewRequestWithContext(
		streamCtx, http.MethodGet, server.URL+"/api/events", nil,
	)
	Expect(requestErr).NotTo(HaveOccurred())

	//nolint:bodyclose // the stream body stays open for the spec; DeferCleanup closes it
	response, responseErr := server.Client().Do(request)
	Expect(responseErr).NotTo(HaveOccurred())
	DeferCleanup(func() { _ = response.Body.Close() })

	return response, specStreamLines(response, streamCtx.Done())
}

// specStreamLines reads the SSE response body line by line into a buffered
// channel; the done channel (the stream context's Done) lets the reader exit
// when the spec cancels instead of blocking on a full queue.
func specStreamLines(response *http.Response, done <-chan struct{}) <-chan string {
	lines := make(chan string, sseLineQueueCapacity)

	go func() {
		defer close(lines)

		reader := bufio.NewReader(response.Body)
		for {
			line, readErr := reader.ReadString('\n')
			if readErr != nil {
				return
			}

			select {
			case lines <- line:
			case <-done:
				return
			}
		}
	}()

	return lines
}

// specExpectPanelPatch asserts the stream's connect-time patch: the first
// line must be the DataStar element patch event, and a following data line
// must carry the wanted fragment (robust to JSON escaping of the data line).
func specExpectPanelPatch(lines <-chan string, want string) {
	var firstLine string

	Eventually(lines, datastarTestTimeout).Should(Receive(&firstLine))
	Expect(firstLine).To(ContainSubstring("datastar-patch-elements"))

	Eventually(lines, datastarTestTimeout).Should(Receive(ContainSubstring(want)))
}

var _ = Describe("Status, health and static endpoints", func() {
	Context("when the camera is connected", func() {
		It("reports the user's intent with live connectivity", func() {
			daemon := newSpecDaemon(pixy.DesiredTracking, testVideoDev, testHIDDev, withNoopTracking())
			server := specWebServer(daemon)

			payload := specStatusJSON(server)
			Expect(payload.Camera).To(Equal(pixy.StateTracking))
			Expect(payload.Online).To(BeTrue())
			Expect(payload.Controllable).To(BeTrue())
		})

		It("reports the device path and the recognized model", func() {
			daemon := newSpecDaemon(pixy.DesiredIdle, testVideoDev, testHIDDev, withNoopTracking())
			setModel(daemon, pixy.ModelOriginal)
			server := specWebServer(daemon)

			payload := specStatusJSON(server)
			Expect(payload.Device).To(Equal(testVideoDev))
			Expect(payload.Model).To(Equal(string(pixy.ModelOriginal)))
		})

		It("reports the mode flags and the daemon version", func() {
			daemon := newSpecDaemon(pixy.DesiredIdle, testVideoDev, testHIDDev, withNoopTracking(), withNoopAudio())
			server := specWebServer(daemon)

			payload := specStatusJSON(server)
			Expect(payload.InCall).To(BeFalse())
			Expect(payload.Auto).To(Equal(pixy.AutoFull))
			Expect(payload.Audio).To(Equal(pixy.AudioNC))
			Expect(payload.Gesture).To(BeFalse())
			Expect(payload.Version).To(Equal(buildVersion))
		})

		It("reports an active call to the status contract", func() {
			daemon := newSpecDaemon(pixy.DesiredIdle, testVideoDev, testHIDDev, withNoopTracking(), withInCall(true))
			server := specWebServer(daemon)

			payload := specStatusJSON(server)
			Expect(payload.InCall).To(BeTrue())
		})
	})

	Context("when no camera is present", func() {
		// The machine surfaces keep the raw intent and report connectivity
		// separately (pixy.DisplayCameraState collapses to offline only for
		// human surfaces such as Waybar).
		DescribeTable("keeps the user's intent while reporting no connectivity",
			func(mode pixy.DesiredCameraMode) {
				daemon := newSpecDaemon(mode, "", "")
				server := specWebServer(daemon)

				payload := specStatusJSON(server)
				Expect(payload.Camera).To(Equal(mode.CameraState()))
				Expect(payload.Online).To(BeFalse())
				Expect(payload.Controllable).To(BeFalse())
			},
			Entry("with the idle intent", pixy.DesiredIdle),
			Entry("with the tracking intent", pixy.DesiredTracking),
			Entry("with the privacy intent", pixy.DesiredPrivacy),
		)

		It("omits the battery fields when the device answers no battery query", func() {
			daemon := newSpecDaemon(pixy.DesiredPrivacy, "", "")
			server := specWebServer(daemon)

			response := specGet(server, "/api/status")
			Expect(response.Status).To(Equal(http.StatusOK))

			var payload map[string]any
			Expect(json.Unmarshal([]byte(response.Body), &payload)).To(Succeed())

			Expect(payload).NotTo(HaveKey("battery"))
			Expect(payload).NotTo(HaveKey("batteryPercent"))
			Expect(payload).NotTo(HaveKey("batteryCharging"))
		})
	})

	Context("when reporting health", func() {
		It("answers ok with the version for a connected camera", func() {
			daemon := newSpecDaemon(pixy.DesiredIdle, testVideoDev, testHIDDev, withNoopTracking())
			server := specWebServer(daemon)

			response := specGet(server, "/api/health")
			Expect(response.Status).To(Equal(http.StatusOK))

			var payload healthJSON
			Expect(json.Unmarshal([]byte(response.Body), &payload)).To(Succeed())
			Expect(payload.Status).To(Equal("ok"))
			Expect(payload.Version).To(Equal(buildVersion))
			Expect(payload.Degraded).To(BeFalse())
		})

		It("answers offline when no camera is present", func() {
			daemon := newSpecDaemon(pixy.DesiredPrivacy, "", "")
			server := specWebServer(daemon)

			response := specGet(server, "/api/health")
			Expect(response.Status).To(Equal(http.StatusServiceUnavailable))

			var payload healthJSON
			Expect(json.Unmarshal([]byte(response.Body), &payload)).To(Succeed())
			Expect(payload.Status).To(Equal("offline"))
			Expect(payload.Degraded).To(BeFalse())
		})
	})

	Context("when serving the web pages", func() {
		It("serves the index page as HTML", func() {
			daemon := newSpecDaemon(pixy.DesiredPrivacy, "", "")
			server := specWebServer(daemon)

			response := specGet(server, "/")
			Expect(response.Status).To(Equal(http.StatusOK))
			Expect(response.Header.Get("Content-Type")).To(ContainSubstring("text/html"))
		})

		It("serves the status panel fragment without a document shell", func() {
			daemon := newSpecDaemon(pixy.DesiredPrivacy, "", "")
			server := specWebServer(daemon)

			response := specGet(server, "/panel")
			Expect(response.Status).To(Equal(http.StatusOK))
			Expect(response.Body).To(ContainSubstring(`id="status-panel"`))
			Expect(response.Body).NotTo(ContainSubstring("<html"))
		})

		DescribeTable("rejects a POST to a read-only endpoint with 405",
			func(path string) {
				daemon := newSpecDaemon(pixy.DesiredPrivacy, "", "")
				server := specWebServer(daemon)

				response := specPost(server, path, "{}")
				Expect(response.Status).To(Equal(http.StatusMethodNotAllowed))
			},
			Entry("the status panel fragment", "/panel"),
			Entry("the status JSON contract", "/api/status"),
		)

		It("answers 404 for an unknown path", func() {
			daemon := newSpecDaemon(pixy.DesiredPrivacy, "", "")
			server := specWebServer(daemon)

			response := specGet(server, "/nowhere/at/all")
			Expect(response.Status).To(Equal(http.StatusNotFound))
		})
	})

	Context("when serving static assets", func() {
		It("serves the pinned datastar client bytes as JavaScript", func() {
			daemon := newSpecDaemon(pixy.DesiredPrivacy, "", "")
			server := specWebServer(daemon)

			response := specGet(server, "/static/datastar.js")
			Expect(response.Status).To(Equal(http.StatusOK))
			Expect(response.Header.Get("Content-Type")).To(ContainSubstring("javascript"))
			Expect(response.Body).To(Equal(string(static.Bytes())))
		})

		DescribeTable("serves the app assets with their media types",
			func(path, mediaType string) {
				daemon := newSpecDaemon(pixy.DesiredPrivacy, "", "")
				server := specWebServer(daemon)

				response := specGet(server, path)
				Expect(response.Status).To(Equal(http.StatusOK))
				Expect(response.Header.Get("Content-Type")).To(ContainSubstring(mediaType))
			},
			Entry("the app script", "/static/app.js", "javascript"),
			Entry("the stylesheet", "/static/style.css", "css"),
		)

		It("answers 404 for a missing static asset", func() {
			daemon := newSpecDaemon(pixy.DesiredPrivacy, "", "")
			server := specWebServer(daemon)

			response := specGet(server, "/static/missing.js")
			Expect(response.Status).To(Equal(http.StatusNotFound))
		})
	})

	Context("when scraping metrics", func() {
		// The OTel Prometheus exporter only emits families for instruments
		// recorded at least once, so the spec drives a command first.
		It("exposes recorded daemon metrics under the emeet_pixyd prefix", func() {
			daemon := newSpecDaemon(pixy.DesiredPrivacy, "", "")
			server := specWebServer(daemon)

			daemon.handleCommand(GinkgoT().Context(), "status")

			response := specGet(server, "/metrics")
			Expect(response.Status).To(Equal(http.StatusOK))
			Expect(response.Body).To(ContainSubstring("emeet_pixyd_commands_total"))
		})
	})

	Context("when debug mode is configured", func() {
		It("does not mount the pprof endpoints when debug is off", func() {
			daemon := newSpecDaemon(pixy.DesiredPrivacy, "", "")
			server := specWebServer(daemon)

			response := specGet(server, "/debug/pprof/")
			Expect(response.Status).To(Equal(http.StatusNotFound))
		})

		It("mounts the pprof index when debug is enabled", func() {
			daemon := newSpecDaemon(pixy.DesiredPrivacy, "", "")
			daemon.config.Debug = true
			server := specWebServer(daemon)

			response := specGet(server, "/debug/pprof/")
			Expect(response.Status).To(Equal(http.StatusOK))
		})
	})

	Context("when a request is malformed or misrouted", func() {
		It("rejects a GET on a POST-only route with 405 and an Allow header", func() {
			daemon := newSpecDaemon(pixy.DesiredPrivacy, "", "")
			server := specWebServer(daemon)

			response := specGet(server, "/api/track")
			Expect(response.Status).To(Equal(http.StatusMethodNotAllowed))
			Expect(response.Header.Get("Allow")).To(ContainSubstring(http.MethodPost))
		})

		It("answers missing axis for a PTZ post without an axis", func() {
			daemon := newSpecDaemon(pixy.DesiredPrivacy, "", "")
			server := specWebServer(daemon)

			response := specPost(server, "/api/ptz/", "{}")
			Expect(response.Status).To(Equal(http.StatusBadRequest))
			Expect(response.Body).To(ContainSubstring("missing axis"))
		})
	})

	Context("when streaming without a camera", func() {
		DescribeTable("answers unavailable for the camera media endpoints",
			func(path, fragment string) {
				daemon := newSpecDaemon(pixy.DesiredPrivacy, "", "")
				server := specWebServer(daemon)

				response := specGet(server, path)
				Expect(response.Status).To(Equal(http.StatusServiceUnavailable))
				Expect(response.Body).To(ContainSubstring(fragment))
			},
			Entry("the snapshot endpoint", "/api/snapshot", "no frame available"),
			Entry("the MJPEG stream endpoint", "/api/stream", "no camera device"),
		)
	})

	Context("when a client connects to the event stream", func() {
		It("answers with event-stream and patches the status panel first", func() {
			daemon := newSpecDaemon(pixy.DesiredPrivacy, "", "")
			server := specWebServer(daemon)

			response, lines := specEventStream(server)
			Expect(response.StatusCode).To(Equal(http.StatusOK))
			Expect(response.Header.Get("Content-Type")).To(ContainSubstring("text/event-stream"))

			specExpectPanelPatch(lines, "status-panel")
		})

		// withNoopTracking would swallow the change (the stub neither mutates
		// state nor broadcasts), so the simulator keeps the real setTracking
		// to broadcastStateChanged path alive.
		It("streams a refreshed panel patch after a state change", func() {
			_, simulatorOption := withPixySimulator()
			daemon := newSpecDaemon(pixy.DesiredIdle, testVideoDev, testHIDDev, simulatorOption)
			server := specWebServer(daemon)

			_, lines := specEventStream(server)

			specExpectPanelPatch(lines, "mode-idle active")

			daemon.handleCommand(GinkgoT().Context(), "track")

			Eventually(lines, datastarTestTimeout).Should(Receive(ContainSubstring("mode-track active")))
		})
	})
})
