//go:build linux

package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	"github.com/larsartmann/go-datastar/datastartest"
)

// postZoomBody posts body verbatim to the zoom action and answers the status
// and the response text.
func postZoomBody(t *testing.T, server *httptest.Server, body string) (int, string) {
	t.Helper()

	request, err := http.NewRequestWithContext(
		t.Context(), http.MethodPost, server.URL+"/ui/ptz/zoom", strings.NewReader(body),
	)
	if err != nil {
		t.Fatalf("create request: %v", err)
	}

	request.Header.Set("Content-Type", "application/json")

	response, err := server.Client().Do(request)
	if err != nil {
		t.Fatalf("POST /ui/ptz/zoom: %v", err)
	}

	defer func() { _ = response.Body.Close() }()

	payload, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}

	return response.StatusCode, string(payload)
}

// postZoomSignal posts value as the zoom signal, the way the panel's slider
// does, and answers the status and the response text.
func postZoomSignal(t *testing.T, server *httptest.Server, value string) (int, string) {
	t.Helper()

	return postZoomBody(t, server, `{"zoom":`+value+`}`)
}

func TestWebZoom_ClampsToTheHardwareRange(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		posted string
		want   string
	}{
		{"the wide end", "100", "100"},
		{"mid range", "120", "120"},
		{"the tele end", "150", "150"},
		{"below the wide end", "40", "100"},
		{"zero", "0", "100"},
		{"negative", "-3", "100"},
		{"above the tele end", "999", "150"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			d, moves := newZoomDaemon(t)
			server := newTestWebServer(t, d)

			status, body := postZoomSignal(t, server, tc.posted)

			if status != http.StatusOK {
				t.Fatalf("POST zoom %s: status = %d, want 200; body: %s", tc.posted, status, body)
			}

			if got, want := zoomWrites(*moves), []string{tc.want}; !slices.Equal(got, want) {
				t.Errorf("zoom writes = %q, want %q", got, want)
			}

			assertContainsAll(t, body, []string{"datastar-patch-signals", `"zoom":` + tc.want})

			if strings.Contains(body, "status-panel") {
				t.Errorf("a zoom move answers signal patches, not the whole panel: %s", body)
			}
		})
	}
}

func TestWebZoom_RejectsSignalsThatAreNotAWholeNumber(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body string
	}{
		{"no signals", `{}`},
		{"another axis only", `{"tilt":10}`},
		{"null", `{"zoom":null}`},
		{"a fraction", `{"zoom":120.5}`},
		{"a string", `{"zoom":"120"}`},
		{"a boolean", `{"zoom":true}`},
		{"not JSON", `zoom=120`},
		{"an empty body", ``},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			d, moves := newZoomDaemon(t)
			server := newTestWebServer(t, d)

			status, body := postZoomBody(t, server, tc.body)

			if status != http.StatusBadRequest {
				t.Errorf("POST %s: status = %d, want 400; body: %s", tc.body, status, body)
			}

			if len(*moves) != 0 {
				t.Errorf(
					"POST %s moved the camera to %+v: a defaulted 0 would be a real move to the wide end",
					tc.body,
					*moves,
				)
			}

			if zoom, known := cachedZoom(t, d); known && zoom != pixy.ZoomDefault {
				t.Errorf("POST %s changed the shown zoom to %d", tc.body, zoom)
			}
		})
	}
}

func TestWebZoom_AnswersTheCommandedZoomNotAMidTravelReading(t *testing.T) {
	t.Parallel()

	// The camera keeps reporting the wide end while the motor travels.
	camera := newScriptedPTZ(pixy.HomePTZ())
	d, moves := newZoomDaemon(t, camera.option())
	server := newTestWebServer(t, d)

	_, body := postZoomSignal(t, server, "140")

	if got, want := zoomWrites(*moves), []string{"140"}; !slices.Equal(got, want) {
		t.Errorf("zoom writes = %q, want %q", got, want)
	}

	if !strings.Contains(body, `"zoom":140`) {
		t.Errorf("the slider is told %s, want the commanded zoom 140", body)
	}

	if strings.Contains(body, `"zoom":100`) {
		t.Errorf("the slider is snapped back to the camera's mid-travel reading: %s", body)
	}
}

func TestSSEEndpoint_ZoomMovePatchesTheZoomSignal(t *testing.T) {
	t.Parallel()

	d, _ := newZoomDaemon(t, withSeededPTZCache())
	server := newTestWebServer(t, d)

	ctx, cancel := context.WithTimeout(t.Context(), datastarTestTimeout)
	defer cancel()

	resp := doSSE(t, ctx, server, "/ui/ptz/zoom", strings.NewReader(`{"zoom":125}`))

	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	events := datastartest.MustReadNEvents(t, resp.Body, 1)
	datastartest.RequireEventCount(t, events, 1)

	patch := events[0]

	datastartest.RequireEventType(t, patch, "datastar-patch-signals")

	if !strings.Contains(string(patch.SignalsJSON()), `"zoom":125`) {
		t.Errorf("signals JSON = %s, want the zoom signal 125", patch.SignalsJSON())
	}
}

func TestWebPanel_ZoomSliderShowsPercentAndItsName(t *testing.T) {
	t.Parallel()

	d, _ := newZoomDaemon(t)
	d.ptzCache.Set(pixy.PTZValues{Pan: 10, Tilt: -20, Zoom: 120}, ptzCacheTTL)
	server := newTestWebServer(t, d)

	body := getPanelBody(t, server)

	assertContainsAll(t, body, []string{
		`id="slider-zoom" min="100" max="150" value="120"`,
		`aria-label="Zoom"`,
		`aria-valuetext="120%"`,
		`data-attr:aria-valuetext="$zoom + &#39;%&#39;"`,
		`data-text="$zoom + &#39;%&#39;"`,
		`>120%</span>`,
		`data-signals="{pan:10,tilt:-20,zoom:120,`,
		`aria-label="Pan"`,
		`aria-label="Tilt"`,
		`aria-label="Zoom speed"`,
	})

	// A multiplier label would claim UVC semantics that are not verified.
	for _, wrong := range []string{"120x", "1.2x", `&#39;x&#39;`} {
		if strings.Contains(body, wrong) {
			t.Errorf("the panel labels zoom as a multiplier: %q", wrong)
		}
	}
}

func TestWebPanel_ZoomNeverShowsAValueOutsideTheRange(t *testing.T) {
	t.Parallel()

	t.Run("never read", func(t *testing.T) {
		t.Parallel()

		camera := newUnreadablePTZ()
		d, _ := newZoomDaemon(t, camera.option())
		server := newTestWebServer(t, d)

		for range 2 {
			body := getPanelBody(t, server)

			assertContainsAll(t, body, []string{`id="slider-zoom" min="100" max="150" value="100"`, `>100%</span>`})

			if strings.Contains(body, `id="slider-zoom" min="100" max="150" value="0"`) {
				t.Errorf("a failed read shows zoom 0, which the slider cannot even hold: %s", body)
			}
		}

		if got, want := camera.calls(), 2; got != want {
			t.Errorf("the camera was read %d times, want %d: a failed read is never cached", got, want)
		}
	})

	t.Run("last position read", func(t *testing.T) {
		t.Parallel()

		d, _ := newZoomDaemon(t, newUnreadablePTZ().option())
		d.ptzCache.Set(pixy.PTZValues{Zoom: 130}, ptzCacheTTL)
		d.ptzCache.Invalidate()
		server := newTestWebServer(t, d)

		body := getPanelBody(t, server)

		assertContainsAll(t, body, []string{`id="slider-zoom" min="100" max="150" value="130"`, `>130%</span>`})
	})
}

func newZoomAPIDaemon(t *testing.T, camera *scriptedPTZ) (*Daemon, *[]v4l2Call, *httptest.Server) {
	t.Helper()

	_, withSimulator := withPixySimulator()

	var moves []v4l2Call

	options := []testDaemonOption{withSimulator, camera.option(), withCaptureV4L2(&moves)}
	d := newTestDaemon(t, pixy.DesiredPrivacy, testVideoDev, testHIDDev, options...)

	return d, &moves, apiServer(t, d)
}

func TestAPI_ZoomAcceptsOnlyTheHardwareRange(t *testing.T) {
	t.Parallel()

	t.Run("inside the range", func(t *testing.T) {
		t.Parallel()

		for _, zoom := range []int{pixy.ZoomRange.Min, 125, pixy.ZoomRange.Max} {
			_, moves, server := newZoomAPIDaemon(t, newScriptedPTZ(pixy.HomePTZ()))

			response := callAPI(t, server, http.MethodPost, "/api/ptz/zoom", map[string]int{"zoom": zoom}, "")
			requireStatus(t, response, http.StatusOK)

			var action Action

			response.decode(t, &action)

			if action.PTZ == nil || action.PTZ.Zoom != zoom {
				t.Errorf("zoom %d: action.ptz = %+v, want the commanded zoom", zoom, action.PTZ)
			}

			if got, want := zoomWrites(*moves), []string{strconv.Itoa(zoom)}; !slices.Equal(got, want) {
				t.Errorf("zoom %d: zoom writes = %q, want %q", zoom, got, want)
			}
		}
	})

	t.Run("outside or not a whole number", func(t *testing.T) {
		t.Parallel()

		for _, body := range []string{
			`{"zoom":99}`, `{"zoom":0}`, `{"zoom":-5}`, `{"zoom":151}`, `{"zoom":1000}`,
			`{"zoom":120.5}`, `{"zoom":"120"}`, `{"zoom":null}`, `{}`,
		} {
			_, moves, server := newZoomAPIDaemon(t, newScriptedPTZ(pixy.HomePTZ()))

			requireProblem(t, callAPI(t, server, http.MethodPost, "/api/ptz/zoom", body, ""),
				http.StatusUnprocessableEntity, "api.validation_failed", "rejection")

			if len(*moves) != 0 {
				t.Errorf("%s reached the camera: %+v", body, *moves)
			}
		}
	})
}

func TestAPI_ZoomAnswersTheCommandedPosition(t *testing.T) {
	t.Parallel()

	// The camera still reports the wide end while the motor travels.
	_, moves, server := newZoomAPIDaemon(t, newScriptedPTZ(pixy.HomePTZ()))

	response := callAPI(t, server, http.MethodPost, "/api/ptz/zoom", map[string]int{"zoom": 130}, "")
	requireStatus(t, response, http.StatusOK)

	var action Action

	response.decode(t, &action)

	if action.PTZ == nil || action.PTZ.Zoom != 130 {
		t.Errorf("action.ptz = %+v, want the commanded zoom 130, not the camera's %d", action.PTZ, pixy.ZoomDefault)
	}

	if got, want := zoomWrites(*moves), []string{"130"}; !slices.Equal(got, want) {
		t.Errorf("zoom writes = %q, want %q", got, want)
	}
}

func TestAPI_ZoomPresetRecallClampsToTheRange(t *testing.T) {
	t.Parallel()

	d, moves, server := newZoomAPIDaemon(t, newScriptedPTZ(pixy.HomePTZ()))
	setPresets(d, pixy.PresetMap{"desk": {Pan: 10, Tilt: -20, Zoom: 999}})

	response := callAPI(t, server, http.MethodPost, "/api/preset/load/desk", nil, "")
	requireStatus(t, response, http.StatusOK)

	var action Action

	response.decode(t, &action)

	if action.PTZ == nil || action.PTZ.Zoom != pixy.ZoomRange.Max {
		t.Errorf("action.ptz = %+v, want the recall clamped to the tele end", action.PTZ)
	}

	if got, want := zoomWrites(*moves), []string{"150"}; !slices.Equal(got, want) {
		t.Errorf("zoom writes = %q, want %q", got, want)
	}
}

func TestAPI_ReadPositionNeverInventsOne(t *testing.T) {
	t.Parallel()

	t.Run("never read", func(t *testing.T) {
		t.Parallel()

		_, _, server := newZoomAPIDaemon(t, newUnreadablePTZ())

		response := callAPI(t, server, http.MethodGet, "/api/ptz", nil, "")
		problem := requireProblem(
			t,
			response,
			http.StatusServiceUnavailable,
			"ptz.position_unknown",
			"transient",
		)

		assertContainsAll(t, problem.Detail, []string{"did not report", "move the camera"})
	})

	t.Run("last position read", func(t *testing.T) {
		t.Parallel()

		d, _, server := newZoomAPIDaemon(t, newUnreadablePTZ())
		d.ptzCache.Set(pixy.PTZValues{Pan: 10, Tilt: -20, Zoom: 130}, ptzCacheTTL)
		d.ptzCache.Invalidate()

		response := callAPI(t, server, http.MethodGet, "/api/ptz", nil, "")
		requireStatus(t, response, http.StatusOK)

		var position PTZPosition

		response.decode(t, &position)

		if position.Zoom != 130 {
			t.Errorf("position = %+v, want the last position the camera reported", position)
		}
	})
}

func TestAPI_MoveReportsNoPositionWhileNoneIsKnown(t *testing.T) {
	t.Parallel()

	_, moves, server := newZoomAPIDaemon(t, newUnreadablePTZ())

	response := callAPI(t, server, http.MethodPost, "/api/ptz/zoom", map[string]int{"zoom": 130}, "")
	requireStatus(t, response, http.StatusOK)

	var action Action

	response.decode(t, &action)

	if action.PTZ != nil {
		t.Errorf(
			"action.ptz = %+v, want none: pan and tilt were never read, so there is no full position to report",
			action.PTZ,
		)
	}

	if got, want := action.Message, "zoom set to 130"; got != want {
		t.Errorf("action.message = %q, want %q", got, want)
	}

	if got, want := zoomWrites(*moves), []string{"130"}; !slices.Equal(got, want) {
		t.Errorf("zoom writes = %q, want %q: the move itself needs no readable position", got, want)
	}
}

func TestAPI_PresetSaveRefusesWhenThePositionIsUnknown(t *testing.T) {
	t.Parallel()

	d, _, server := newZoomAPIDaemon(t, newUnreadablePTZ())

	response := callAPI(t, server, http.MethodPost, "/api/preset/save/desk", nil, "")
	problem := requireProblem(t, response, http.StatusServiceUnavailable, "ptz.position_unknown", "transient")

	assertContainsAll(
		t,
		problem.Detail,
		[]string{`preset "desk" was not saved`, "could not be read", "move the camera first"},
	)

	d.mu.RLock()
	defer d.mu.RUnlock()

	if _, saved := d.state.Presets["desk"]; saved {
		t.Error(
			"the preset was stored although the camera position is unknown: recalling it would move to a made-up position",
		)
	}
}
