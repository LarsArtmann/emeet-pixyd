//go:build linux

package main

import (
	"net/http"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("helpers smoke", func() {
	It("exercises every helper", func() {
		daemon := newSpecDaemon(pixy.DesiredPrivacy, "", "", withNoopTracking(), withNoopAudio())
		server := specWebServer(daemon)

		Expect(specGet(server, "/api/status").Status).To(Equal(http.StatusOK))

		specPost(server, "/api/track", "{}")

		_, cfg := specSocketDaemon()
		reply, err := pixy.SendCommand(GinkgoT().Context(), cfg.SocketPath(), "status")
		Expect(err).NotTo(HaveOccurred())
		Expect(reply).NotTo(BeEmpty())
	})
})
