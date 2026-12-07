package pixy_test

import (
	"encoding/binary"
	"math"

	pixy "github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// Fixture values for motor speeds and stored positions, named because the
// wire format carries them as little-endian float32 payloads.
const (
	speedStopped float32 = 1.0
	speedCruise  float32 = 2.5
	speedCreep   float32 = 0.25
	speedLimit   float32 = 8.0

	panValue  float32 = 90.4
	tiltValue float32 = -45.6
	zoomValue float32 = 120.2
)

// Byte-level fixture values for heads, payloads, and out-of-range bytes.
const (
	presetSlot          byte = 0x01
	modeEmpty           byte = 0x00 // stored slot whose mode byte is not positioned
	modeIdle            byte = 0x02 // undecoded mode value, semantics unconfirmed
	mutatedByte         byte = 0xAA // scratch byte proving Bytes() returns a fresh copy
	motorBytePastZoom   byte = 0x03 // first byte beyond MotorZoom, hence invalid
	motorByteOutOfRange byte = 0x7f // arbitrary invalid motor byte
)

// Payload lengths: the speed payload is [motorType:u8][speed:f32 LE]; the
// partial variants stand in for truncated device answers.
const (
	speedPayloadLen  = 5
	partialSpeedLen  = 5
	presetPartialLen = 10 // slot+mode plus two of the three position floats
)

// frameV2Response frames a V2 GET response exactly as the official device is
// parsed against: the 4-byte request-head echo, the reserved dword (bytes
// 4..7), then the payload at pixy.V2ResponsePayloadOffset.
func frameV2Response(head pixy.V2Head, payload []byte) []byte {
	frame := head.Bytes()
	frame = append(frame, make([]byte, pixy.V2ResponsePayloadOffset-len(head))...)
	frame = append(frame, payload...)

	return frame
}

// speedPayloadBytes builds the [motorType:u8][speed:f32][limit:f32] payload
// of a GetMotorSpeed response, matching the documented GET framing.
func speedPayloadBytes(motor pixy.MotorType, speed, limit float32) []byte {
	payload := binary.LittleEndian.AppendUint32([]byte{byte(motor)}, math.Float32bits(speed))
	payload = binary.LittleEndian.AppendUint32(payload, math.Float32bits(limit))

	return payload
}

// presetFullPayload builds the full SET-echo preset payload
// [slot:u8][mode:u8][pan:f32][tilt:f32][zoom:f32].
func presetFullPayload(slot, mode byte, pan, tilt, zoom float32) []byte {
	payload := []byte{slot, mode}
	payload = binary.LittleEndian.AppendUint32(payload, math.Float32bits(pan))
	payload = binary.LittleEndian.AppendUint32(payload, math.Float32bits(tilt))
	payload = binary.LittleEndian.AppendUint32(payload, math.Float32bits(zoom))

	return payload
}

var _ = Describe("Motor command encoding and response parsing", func() {
	Context("when building the command head", func() {
		It("serializes its four bytes in wire order", func() {
			wire := pixy.V2SetMotorSpeed.Bytes()
			Expect(wire).To(Equal([]byte{pixy.V2ReportPrefix, pixy.V2DevMotor, 0x01, 0x03}))
		})

		It("returns a copy that never aliases the original head", func() {
			wire := pixy.V2GetMotorSpeed.Bytes()
			wire[0] = mutatedByte
			Expect(wire[0]).To(Equal(mutatedByte))
			Expect(pixy.V2GetMotorSpeed[0]).To(Equal(pixy.V2ReportPrefix))
		})

		It("rewrites only the dev byte when routed to the motor MCU iface", func() {
			routed := pixy.V2SetMotorSpeed.WithIface(pixy.MotorMCUIface)
			Expect(routed).To(Equal(pixy.V2Head{pixy.V2ReportPrefix, pixy.MotorMCUIface, 0x01, 0x03}))
		})
	})

	Context("when selecting a motor", func() {
		DescribeTable("maps a PTZ axis to its motor type",
			func(axis pixy.Axis, want pixy.MotorType) {
				motor, ok := pixy.MotorTypeFromAxis(axis)
				Expect(ok).To(BeTrue())
				Expect(motor).To(Equal(want))
			},
			Entry("pan", pixy.AxisPan, pixy.MotorPan),
			Entry("tilt", pixy.AxisTilt, pixy.MotorTilt),
			Entry("zoom", pixy.AxisZoom, pixy.MotorZoom),
		)

		It("rejects an unknown axis", func() {
			_, ok := pixy.MotorTypeFromAxis(pixy.Axis("flash"))
			Expect(ok).To(BeFalse())
		})

		DescribeTable("reports whether a motor byte names a real PTZ axis",
			func(motor pixy.MotorType, want bool) {
				Expect(motor.Valid()).To(Equal(want))
			},
			Entry("pan", pixy.MotorPan, true),
			Entry("tilt", pixy.MotorTilt, true),
			Entry("zoom", pixy.MotorZoom, true),
			Entry("the first byte past zoom", pixy.MotorType(motorBytePastZoom), false),
			Entry("a far out-of-range byte", pixy.MotorType(motorByteOutOfRange), false),
		)

		DescribeTable("names a motor type for logs",
			func(motor pixy.MotorType, want string) {
				Expect(motor.String()).To(Equal(want))
			},
			Entry("pan", pixy.MotorPan, "pan"),
			Entry("tilt", pixy.MotorTilt, "tilt"),
			Entry("zoom", pixy.MotorZoom, "zoom"),
			Entry("an unknown byte by its decimal value", pixy.MotorType(motorByteOutOfRange), "motor(127)"),
		)
	})

	Context("when encoding a motor speed payload", func() {
		DescribeTable("lays out the motor byte followed by the little-endian float speed",
			func(motor pixy.MotorType, speed float32) {
				expected := binary.LittleEndian.AppendUint32([]byte{byte(motor)}, math.Float32bits(speed))
				payload := pixy.MotorSpeedPayload(motor, speed)
				Expect(payload).To(HaveLen(speedPayloadLen))
				Expect(payload).To(Equal(expected))
			},
			Entry("pan", pixy.MotorPan, speedStopped),
			Entry("tilt", pixy.MotorTilt, speedCruise),
			Entry("zoom", pixy.MotorZoom, speedCreep),
		)
	})

	Context("when parsing motor speed responses", func() {
		It("returns the queried motor with its speed and the reported limit", func() {
			head := pixy.V2GetMotorSpeed
			payload := speedPayloadBytes(pixy.MotorZoom, speedCreep, speedLimit)
			reading, err := pixy.ParseMotorSpeedResponse(head, frameV2Response(head, payload))
			Expect(err).NotTo(HaveOccurred())
			Expect(reading.Motor).To(Equal(pixy.MotorZoom))
			Expect(reading.Speed).To(Equal(speedCreep))
			Expect(reading.Limit).To(Equal(speedLimit))
		})

		When("the request was routed through the motor MCU iface", func() {
			It("validates the echo against the head as sent", func() {
				head := pixy.V2GetMotorSpeed.WithIface(pixy.MotorMCUIface)
				payload := speedPayloadBytes(pixy.MotorPan, speedStopped, speedLimit)
				reading, err := pixy.ParseMotorSpeedResponse(head, frameV2Response(head, payload))
				Expect(err).NotTo(HaveOccurred())
				Expect(reading.Motor).To(Equal(pixy.MotorPan))
			})

			It("accepts an echo whose dev byte masks down to the requested dev byte", func() {
				// The official parsers compare resp[1]&0x1F, so a device that
				// echoes the logical motor dev byte still validates against a
				// routed request head.
				head := pixy.V2GetMotorSpeed.WithIface(pixy.MotorMCUIface)
				payload := speedPayloadBytes(pixy.MotorTilt, speedCruise, speedLimit)
				reading, err := pixy.ParseMotorSpeedResponse(head, frameV2Response(pixy.V2GetMotorSpeed, payload))
				Expect(err).NotTo(HaveOccurred())
				Expect(reading.Motor).To(Equal(pixy.MotorTilt))
			})
		})

		When("the response is malformed", func() {
			It("rejects an echo that does not match the request head", func() {
				head := pixy.V2GetMotorSpeed
				payload := speedPayloadBytes(pixy.MotorPan, speedStopped, speedLimit)
				_, err := pixy.ParseMotorSpeedResponse(head, frameV2Response(pixy.V2GetBatteryLevel, payload))
				Expect(err).To(MatchError(pixy.ErrV2ResponseHeadMismatch))
			})

			DescribeTable("rejects a response too short for the payload",
				func(resp []byte) {
					_, err := pixy.ParseMotorSpeedResponse(pixy.V2GetMotorSpeed, resp)
					Expect(err).To(MatchError(pixy.ErrV2ResponseShort))
				},
				Entry("before the head echo is complete", []byte{pixy.V2ReportPrefix, pixy.V2DevMotor}),
				Entry("after the head but before the payload ends", frameV2Response(
					pixy.V2GetMotorSpeed,
					speedPayloadBytes(pixy.MotorZoom, speedCreep, speedLimit)[:partialSpeedLen],
				)),
			)

			DescribeTable("rejects an unknown motor byte in the payload",
				func(motor pixy.MotorType) {
					payload := speedPayloadBytes(motor, speedStopped, speedLimit)
					_, err := pixy.ParseMotorSpeedResponse(pixy.V2GetMotorSpeed, frameV2Response(pixy.V2GetMotorSpeed, payload))
					Expect(err).To(MatchError(pixy.ErrInvalidMotorType))
				},
				Entry("the first byte past zoom", pixy.MotorType(motorBytePastZoom)),
				Entry("a far out-of-range byte", pixy.MotorType(motorByteOutOfRange)),
			)
		})
	})

	Context("when parsing preset-position responses", func() {
		When("the device answers with the mode-only GET shape", func() {
			DescribeTable("reports the slot mode without a position",
				func(mode byte, wantOccupied bool) {
					head := pixy.V2GetMotorPresetPosMode
					reading, err := pixy.ParseMotorPresetPosResponse(head, frameV2Response(head, []byte{mode}))
					Expect(err).NotTo(HaveOccurred())
					Expect(reading.HasPosition()).To(BeFalse())
					Expect(reading.Occupied()).To(Equal(wantOccupied))
				},
				Entry("a positioned slot reads occupied", pixy.MotorPresetPositioned, true),
				Entry("an empty slot reads unoccupied", modeEmpty, false),
			)
		})

		When("the device answers with the full SET-echo shape", func() {
			It("exposes the stored position as rounded PTZ values", func() {
				head := pixy.V2GetMotorPresetPosMode
				payload := presetFullPayload(presetSlot, pixy.MotorPresetPositioned, panValue, tiltValue, zoomValue)
				reading, err := pixy.ParseMotorPresetPosResponse(head, frameV2Response(head, payload))
				Expect(err).NotTo(HaveOccurred())
				Expect(reading.Slot).To(Equal(presetSlot))
				Expect(reading.HasPosition()).To(BeTrue())
				Expect(reading.Occupied()).To(BeTrue())
				Expect(reading.PTZValues()).To(Equal(pixy.PTZValues{Pan: 90, Tilt: -46, Zoom: 120}))
			})

			It("reports an occupied slot without a position when the floats are missing", func() {
				// The parser gates the three floats on both the positioned
				// mode byte and a full-length payload, mirroring the official
				// SET-echo parser.
				head := pixy.V2GetMotorPresetPosMode
				payload := presetFullPayload(presetSlot, pixy.MotorPresetPositioned, panValue, tiltValue, zoomValue)[:presetPartialLen]
				reading, err := pixy.ParseMotorPresetPosResponse(head, frameV2Response(head, payload))
				Expect(err).NotTo(HaveOccurred())
				Expect(reading.Occupied()).To(BeTrue())
				Expect(reading.HasPosition()).To(BeFalse())
			})

			It("reports an unoccupied slot when the mode byte is not positioned", func() {
				head := pixy.V2GetMotorPresetPosMode
				payload := presetFullPayload(presetSlot, modeIdle, panValue, tiltValue, zoomValue)
				reading, err := pixy.ParseMotorPresetPosResponse(head, frameV2Response(head, payload))
				Expect(err).NotTo(HaveOccurred())
				Expect(reading.Occupied()).To(BeFalse())
				Expect(reading.HasPosition()).To(BeFalse())
			})
		})

		When("the response is malformed", func() {
			It("rejects an echo that does not match the request head", func() {
				head := pixy.V2GetMotorPresetPosMode
				_, err := pixy.ParseMotorPresetPosResponse(head, frameV2Response(pixy.V2GetMotorPos, []byte{modeEmpty}))
				Expect(err).To(MatchError(pixy.ErrV2ResponseHeadMismatch))
			})

			It("rejects a response too short to carry the mode byte", func() {
				head := pixy.V2GetMotorPresetPosMode
				_, err := pixy.ParseMotorPresetPosResponse(head, frameV2Response(head, nil))
				Expect(err).To(MatchError(pixy.ErrV2ResponseShort))
			})
		})
	})
})
