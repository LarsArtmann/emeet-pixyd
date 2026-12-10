//go:build linux

package main

import (
	"context"
	"encoding/json/v2"

	pixy "github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// runCLI sends one command the way the `emeet-pixyd <command>` invocation does
// and fails the spec on a transport error, returning the daemon's reply.
func runCLI(cfg pixy.Config, command string) string {
	GinkgoHelper()

	reply, sendErr := pixy.SendCommand(GinkgoT().Context(), cfg.SocketPath(), command)
	Expect(sendErr).NotTo(HaveOccurred())

	return reply
}

// noCameraSocketDaemon serves the CLI socket for a daemon with no camera
// connected, so specs can pin how commands degrade without hardware.
func noCameraSocketDaemon() pixy.Config {
	GinkgoHelper()

	daemon := newSpecDaemon(pixy.DesiredPrivacy, "", "", withConfig(specShortDir()))

	listener, listenErr := daemon.newUnixListener()
	Expect(listenErr).NotTo(HaveOccurred())

	ctx, cancel := context.WithCancel(GinkgoT().Context())
	DeferCleanup(cancel)

	go daemon.acceptUnixLoop(ctx, listener)

	return daemon.config
}

var _ = Describe("Command line over the control socket", func() {
	Context("camera modes", func() {
		It("status names the current camera mode", func() {
			_, cfg := specSocketDaemon()

			reply := runCLI(cfg, cmdStatus)
			Expect(reply).To(HavePrefix("camera=idle "))
		})

		It("track confirms and status then reports tracking", func() {
			_, cfg := specSocketDaemon()

			reply := runCLI(cfg, cmdTrack)
			Expect(reply).To(Equal("tracking on"))

			state := runCLI(cfg, cmdStatus)
			Expect(state).To(HavePrefix("camera=tracking "))
		})

		It("idle confirms and status then reports idle", func() {
			_, cfg := specSocketDaemon()

			reply := runCLI(cfg, cmdIdle)
			Expect(reply).To(Equal("tracking off"))

			state := runCLI(cfg, cmdStatus)
			Expect(state).To(HavePrefix("camera=idle "))
		})

		It("privacy confirms and status then reports privacy", func() {
			_, cfg := specSocketDaemon()

			reply := runCLI(cfg, cmdPrivacy)
			Expect(reply).To(Equal("privacy on"))

			state := runCLI(cfg, cmdStatus)
			Expect(state).To(HavePrefix("camera=privacy "))
		})

		It("toggle-privacy flips privacy to tracking and back", func() {
			_, cfg := specSocketDaemon()

			firstReply := runCLI(cfg, cmdTogglePrivacy)
			Expect(firstReply).To(Equal("privacy on"))

			secondReply := runCLI(cfg, cmdTogglePrivacy)
			Expect(secondReply).To(Equal("tracking on"))

			thirdReply := runCLI(cfg, cmdTogglePrivacy)
			Expect(thirdReply).To(Equal("privacy on"))
		})

		It("gesture-on and gesture-off are accepted with their confirmations", func() {
			_, cfg := specSocketDaemon()

			enabledReply := runCLI(cfg, cmdGestureOn)
			Expect(enabledReply).To(Equal("gesture on"))

			disabledReply := runCLI(cfg, cmdGestureOff)
			Expect(disabledReply).To(Equal("gesture off"))
		})

		It("toggle-auto flips automatic management off and on again", func() {
			_, cfg := specSocketDaemon()

			offReply := runCLI(cfg, cmdToggleAuto)
			Expect(offReply).To(Equal("auto mode: off"))

			fullReply := runCLI(cfg, cmdToggleAuto)
			Expect(fullReply).To(Equal("auto mode: full"))
		})

		It("auto off sets automatic management off and bare auto reports it", func() {
			_, cfg := specSocketDaemon()

			offReply := runCLI(cfg, "auto off")
			Expect(offReply).To(Equal("auto mode: off"))

			readReply := runCLI(cfg, cmdAuto)
			Expect(readReply).To(Equal("auto mode: off"))
		})
	})

	Context("audio", func() {
		It("audio cycles noise cancellation, live, original, and back", func() {
			_, cfg := specSocketDaemon()

			Expect(runCLI(cfg, cmdAudio)).To(Equal("audio: live"))
			Expect(runCLI(cfg, cmdAudio)).To(Equal("audio: original"))
			Expect(runCLI(cfg, cmdAudio)).To(Equal("audio: nc"))
		})

		DescribeTable("audio <mode> sets that mode directly",
			func(command, want string) {
				_, cfg := specSocketDaemon()

				reply := runCLI(cfg, command)
				Expect(reply).To(Equal(want))
			},
			Entry("nc names noise cancellation", "audio nc", "audio: nc"),
			Entry("org is the shorthand for original", "audio org", "audio: original"),
		)

		It("an unknown audio mode answers a helpful error and changes nothing", func() {
			_, cfg := specSocketDaemon()

			reply := runCLI(cfg, "audio badmode")
			Expect(reply).To(HavePrefix("error: audio badmode:"))
			Expect(reply).To(ContainSubstring("invalid audio mode"))

			next := runCLI(cfg, cmdAudio)
			Expect(next).To(Equal("audio: live"))
		})
	})

	Context("presets", func() {
		It("preset save confirms and the preset loads and deletes by name", func() {
			_, cfg := specSocketDaemon()

			saveReply := runCLI(cfg, "preset save desk")
			Expect(saveReply).To(Equal(`preset "desk" saved: pan=0 tilt=0 zoom=100`))

			loadReply := runCLI(cfg, "preset load desk")
			Expect(loadReply).To(Equal(`preset "desk" loaded: pan=0 tilt=0 zoom=100`))

			deleteReply := runCLI(cfg, "preset delete desk")
			Expect(deleteReply).To(Equal(`preset "desk" deleted`))
		})

		DescribeTable("rejects invalid preset names",
			func(command, wantPart string) {
				_, cfg := specSocketDaemon()

				reply := runCLI(cfg, command)
				Expect(reply).To(HavePrefix("error:"))
				Expect(reply).To(ContainSubstring(wantPart))
			},
			Entry("a missing name", "preset save", "preset save: missing name"),
			Entry("a name containing a slash", "preset save desk/1", "contains an illegal character"),
		)

		It("an unknown preset subcommand answers the usage", func() {
			_, cfg := specSocketDaemon()

			reply := runCLI(cfg, "preset frobnicate")
			Expect(reply).To(Equal("usage: preset <save|load|delete|push|pull [--dry-run]|list> [name]"))
		})
	})

	Context("position", func() {
		DescribeTable("moves answer with the settled position",
			func(command, want string) {
				_, cfg := specSocketDaemon()

				reply := runCLI(cfg, command)
				Expect(reply).To(Equal(want))
			},
			Entry("absolute pan", "pan 10", "pan set to 10"),
			Entry("absolute tilt below zero", "tilt -5", "tilt set to -5"),
			Entry("absolute zoom", "zoom 120", "zoom set to 120"),
			Entry("relative pan", "pan rel+5", "pan set to 5"),
		)

		It("center answers centered", func() {
			_, cfg := specSocketDaemon()

			reply := runCLI(cfg, cmdCenter)
			Expect(reply).To(Equal("centered"))
		})

		It("speed pan 0.5 is accepted by the connected camera", func() {
			_, cfg := specSocketDaemon()

			reply := runCLI(cfg, "speed pan 0.5")
			Expect(reply).To(Equal("motor speed set: pan 0.5"))
		})

		It("tracking face is accepted", func() {
			_, cfg := specSocketDaemon()

			reply := runCLI(cfg, "tracking face")
			Expect(reply).To(Equal("tracking variant: face"))
		})

		It("tracking with an unknown variant answers the usage", func() {
			_, cfg := specSocketDaemon()

			reply := runCLI(cfg, "tracking bogus")
			Expect(reply).To(Equal("error: usage: tracking <none|face|halfbody|fullbody>"))
		})
	})

	Context("status and diagnostics", func() {
		It("device reports the video and HID nodes with the simulated identity", func() {
			_, cfg := specSocketDaemon()

			reply := runCLI(cfg, cmdDevice)
			Expect(reply).To(HavePrefix("/dev/video0 /dev/hidraw7"))
			Expect(reply).To(ContainSubstring("sn=PIXY-SIM-0001"))
		})

		It("probe answers a device report without an error prefix", func() {
			_, cfg := specSocketDaemon()

			reply := runCLI(cfg, cmdProbe)
			Expect(reply).NotTo(BeEmpty())
			Expect(reply).NotTo(HavePrefix("error: "))
		})

		It("sync reports the synced state without changes", func() {
			_, cfg := specSocketDaemon()

			reply := runCLI(cfg, cmdSync)
			Expect(reply).To(Equal("synced (no changes)"))
		})

		It("waybar answers valid JSON carrying a text field", func() {
			_, cfg := specSocketDaemon()

			reply := runCLI(cfg, cmdWaybar)

			var bar map[string]any

			decodeErr := json.Unmarshal([]byte(reply), &bar)
			Expect(decodeErr).NotTo(HaveOccurred())
			Expect(bar).To(HaveKey("text"))
		})

		It("battery answers with the simulated reading", func() {
			_, cfg := specSocketDaemon()

			reply := runCLI(cfg, cmdBattery)
			Expect(reply).To(Equal("battery: 87% (discharging)"))
		})

		It("every command opens its own connection", func() {
			_, cfg := specSocketDaemon()

			firstReply := runCLI(cfg, cmdPrivacy)
			Expect(firstReply).To(Equal("privacy on"))

			secondReply := runCLI(cfg, cmdStatus)
			Expect(secondReply).To(HavePrefix("camera=privacy "))
		})

		It("returns the status reply through the helper main uses", func() {
			_, cfg := specSocketDaemon()

			resp, sendErr := sendCommand(cfg, cmdStatus)
			Expect(sendErr).NotTo(HaveOccurred())
			Expect(resp).To(ContainSubstring("camera="))
		})
	})

	Context("mistyped commands", func() {
		It("an unknown command answers the unknown-command error", func() {
			_, cfg := specSocketDaemon()

			reply := runCLI(cfg, "foobar")
			Expect(reply).To(Equal("error: unknown command: foobar"))
		})

		It("a blank command answers the status line instead of hanging", func() {
			_, cfg := specSocketDaemon()

			reply := runCLI(cfg, " ")
			Expect(reply).To(HavePrefix("camera="))
		})
	})

	Context("with no camera connected", func() {
		It("status answers with the offline display state", func() {
			cfg := noCameraSocketDaemon()

			reply := runCLI(cfg, cmdStatus)
			Expect(reply).To(HavePrefix("camera=offline "))
			Expect(reply).To(ContainSubstring("device="))
		})

		It("track answers an error telling the user the camera is not connected", func() {
			cfg := noCameraSocketDaemon()

			reply := runCLI(cfg, cmdTrack)
			Expect(reply).To(HavePrefix("error: track tracking:"))
			Expect(reply).To(ContainSubstring("PIXY"))
		})
	})
})
