//go:build linux

package main

import (
	"net/http"
	"strings"
	"testing"
)

func TestWeb_AudioWithValidModes(t *testing.T) {
	t.Parallel()

	for _, mode := range []string{"nc", audioModeLive, audioModeOrg} {
		t.Run(mode, func(t *testing.T) {
			t.Parallel()
			daemon := newIntegrationDaemon(t)

			server := newTestWebServer(t, daemon)

			resp := post(t, server.URL+"/ui/audio/"+mode, "application/json", strings.NewReader("{}"))

			defer resp.Body.Close()

			assertStatusCode(t, resp, http.StatusOK)
		})
	}
}

func TestWeb_AudioInvalidMode(t *testing.T) {
	t.Parallel()
	daemon := newIntegrationDaemon(t)
	server := newTestWebServer(t, daemon)

	resp := post(t, server.URL+"/ui/audio/blorp", "application/json", strings.NewReader("{}"))
	defer resp.Body.Close()

	assertStatusCode(t, resp, http.StatusOK)
	assertResponseContains(t, resp, "status-panel", "still returns panel even on invalid mode")
}
