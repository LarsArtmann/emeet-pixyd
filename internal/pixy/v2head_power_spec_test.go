package pixy_test

import (
	"encoding/binary"

	pixy "github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// Byte-level fixtures; named so the specs read as protocol facts instead of
// bare literals.
const (
	batteryPercent    byte = 0x57 // plausible level percent.
	chargeUnknownByte byte = 0x03 // first byte past ChargeChargingAlt.
	chargeFarByte     byte = 0x7f // arbitrary invalid charge-status byte.
	trackUnknownByte  byte = 0x04 // first byte past TrackFullBody.
	trackFarByte      byte = 0xff // arbitrary invalid track-mode byte.
	nulByte           byte = 0x00 // string terminator on the wire.
)

// Wire bytes of the official tracking UI enum: it registers 1-based with
// 0 = None (static, Beta.25 x64 UI enum decode @0x14027c820), and the mode
// byte is transmitted verbatim per this table.
const (
	wireTrackNone     byte = 0x00
	wireTrackFace     byte = 0x01
	wireTrackHalfBody byte = 0x02
	wireTrackFullBody byte = 0x03
)

// trackPayloadLen is the SetTargetTrack payload byte count, [mode:u8][f32×3];
// the three floats ride as zeros until their semantics are decoded.
const trackPayloadLen = 13

// trackModeByteLen is the leading mode byte inside a SetTargetTrack payload.
const trackModeByteLen = 1

// Numeric fixtures for the little-endian version and capability parsers.
const (
	firmwareValue   uint16 = 0x1234
	capabilityValue uint32 = 0xdeadbeef
)

// framePowerResponse frames a V2 GET response the way the official parsers
// read one: the 4-byte request-head echo, the reserved dword (bytes 4..7),
// then the payload at pixy.V2ResponsePayloadOffset.
func framePowerResponse(head pixy.V2Head, payload []byte) []byte {
	frame := head.Bytes()
	frame = append(frame, make([]byte, pixy.V2ResponsePayloadOffset-len(head))...)
	frame = append(frame, payload...)

	return frame
}

var _ = Describe("Power, tracking and identity response parsing", func() {
	Context("when parsing battery level responses", func() {
		It("returns the raw payload byte as the level percent", func() {
			head := pixy.V2GetBatteryLevel
			payload := []byte{batteryPercent}
			parsed, err := pixy.ParseBatteryLevel(head, framePowerResponse(head, payload))
			Expect(err).NotTo(HaveOccurred())
			Expect(parsed).To(Equal(int(batteryPercent)))
		})

		It("rejects a response that echoes a different head", func() {
			head := pixy.V2GetBatteryLevel
			payload := []byte{batteryPercent}
			_, err := pixy.ParseBatteryLevel(head, framePowerResponse(pixy.V2GetChargeSta, payload))
			Expect(err).To(MatchError(pixy.ErrV2ResponseHeadMismatch))
		})

		It("rejects a response too short to carry the level byte", func() {
			head := pixy.V2GetBatteryLevel
			_, err := pixy.ParseBatteryLevel(head, framePowerResponse(head, nil))
			Expect(err).To(MatchError(pixy.ErrV2ResponseShort))
		})
	})

	Context("when classifying charge status bytes", func() {
		// What distinguishes 1 from 2 is undecoded; the official consumer
		// predicate isCharging = (sta-1) <= 1 counts both as charging.
		DescribeTable("reports every charging state as charging",
			func(status pixy.ChargeStatus, want bool) {
				Expect(status.Charging()).To(Equal(want))
			},
			Entry("the discharging state", pixy.ChargeDischarging, false),
			Entry("the charging state", pixy.ChargeCharging, true),
			Entry("the alternate charging state", pixy.ChargeChargingAlt, true),
		)

		DescribeTable("accepts the known status bytes and rejects the rest",
			func(status pixy.ChargeStatus, want bool) {
				Expect(status.Valid()).To(Equal(want))
			},
			Entry("the discharging state", pixy.ChargeDischarging, true),
			Entry("the charging state", pixy.ChargeCharging, true),
			Entry("the alternate charging state", pixy.ChargeChargingAlt, true),
			Entry("the first byte past the alternate state", pixy.ChargeStatus(chargeUnknownByte), false),
			Entry("a far out-of-range byte", pixy.ChargeStatus(chargeFarByte), false),
		)

		DescribeTable("names each status for logs, falling back to the raw byte",
			func(status pixy.ChargeStatus, want string) {
				Expect(status.String()).To(Equal(want))
			},
			Entry("the discharging state", pixy.ChargeDischarging, "discharging"),
			Entry("the charging state", pixy.ChargeCharging, "charging"),
			Entry("the alternate charging state", pixy.ChargeChargingAlt, "charging-alt"),
			Entry("an unknown byte by its decimal value", pixy.ChargeStatus(chargeUnknownByte), "charge(3)"),
		)
	})

	Context("when parsing charge status responses", func() {
		DescribeTable("returns the status byte for every known value",
			func(status pixy.ChargeStatus) {
				head := pixy.V2GetChargeSta
				payload := []byte{byte(status)}
				parsed, err := pixy.ParseChargeStatus(head, framePowerResponse(head, payload))
				Expect(err).NotTo(HaveOccurred())
				Expect(parsed).To(Equal(status))
			},
			Entry("the discharging state", pixy.ChargeDischarging),
			Entry("the charging state", pixy.ChargeCharging),
			Entry("the alternate charging state", pixy.ChargeChargingAlt),
		)

		DescribeTable("rejects an unknown status byte with the enum sentinel",
			func(payload []byte) {
				head := pixy.V2GetChargeSta
				_, err := pixy.ParseChargeStatus(head, framePowerResponse(head, payload))
				Expect(err).To(MatchError(pixy.ErrInvalidChargeStatus))
			},
			Entry("the first byte past the alternate state", []byte{chargeUnknownByte}),
			Entry("a far out-of-range byte", []byte{chargeFarByte}),
		)

		When("the response is malformed", func() {
			DescribeTable("rejects the frame with the matching sentinel",
				func(resp []byte, want error) {
					_, err := pixy.ParseChargeStatus(pixy.V2GetChargeSta, resp)
					Expect(err).To(MatchError(want))
				},
				Entry("a response that echoes a different head",
					framePowerResponse(pixy.V2GetBatteryLevel, []byte{byte(pixy.ChargeCharging)}),
					pixy.ErrV2ResponseHeadMismatch,
				),
				Entry("a response too short to carry the status byte",
					framePowerResponse(pixy.V2GetChargeSta, nil),
					pixy.ErrV2ResponseShort,
				),
			)
		})
	})

	Context("when interpreting target track modes", func() {
		DescribeTable("uses the documented 1-based wire table",
			func(mode pixy.TargetTrackMode, want byte) {
				Expect(byte(mode)).To(Equal(want))
			},
			Entry("none", pixy.TrackNone, wireTrackNone),
			Entry("face", pixy.TrackFace, wireTrackFace),
			Entry("half body", pixy.TrackHalfBody, wireTrackHalfBody),
			Entry("full body", pixy.TrackFullBody, wireTrackFullBody),
		)

		DescribeTable("accepts the documented modes and rejects the rest",
			func(mode pixy.TargetTrackMode, want bool) {
				Expect(mode.Valid()).To(Equal(want))
			},
			Entry("none", pixy.TrackNone, true),
			Entry("face", pixy.TrackFace, true),
			Entry("half body", pixy.TrackHalfBody, true),
			Entry("full body", pixy.TrackFullBody, true),
			Entry("the first byte past full body", pixy.TargetTrackMode(trackUnknownByte), false),
			Entry("a far out-of-range byte", pixy.TargetTrackMode(trackFarByte), false),
		)

		DescribeTable("names each mode for logs, falling back to the raw byte",
			func(mode pixy.TargetTrackMode, want string) {
				Expect(mode.String()).To(Equal(want))
			},
			Entry("none", pixy.TrackNone, "none"),
			Entry("face", pixy.TrackFace, "face"),
			Entry("half body", pixy.TrackHalfBody, "halfbody"),
			Entry("full body", pixy.TrackFullBody, "fullbody"),
			Entry("an unknown byte by its decimal value", pixy.TargetTrackMode(trackFarByte), "track(255)"),
		)
	})

	Context("when resolving target track aliases", func() {
		DescribeTable("accepts every documented alias",
			func(input string, want pixy.TargetTrackMode) {
				mode, ok := pixy.ParseTargetTrackMode(input)
				Expect(ok).To(BeTrue())
				Expect(mode).To(Equal(want))
			},
			Entry("none", "none", pixy.TrackNone),
			Entry("off", "off", pixy.TrackNone),
			Entry("face", "face", pixy.TrackFace),
			Entry("half body", "halfbody", pixy.TrackHalfBody),
			Entry("the short half-body form", "half", pixy.TrackHalfBody),
			Entry("full body", "fullbody", pixy.TrackFullBody),
			Entry("the short full-body form", "full", pixy.TrackFullBody),
		)

		It("rejects unknown input", func() {
			_, ok := pixy.ParseTargetTrackMode("sideways")
			Expect(ok).To(BeFalse())
		})

		// Numeric aliases are deliberately absent: they encoded the disproved
		// 0-based mapping, and remapping them would silently change their
		// meaning.
		DescribeTable("rejects numeric aliases",
			func(input string) {
				_, ok := pixy.ParseTargetTrackMode(input)
				Expect(ok).To(BeFalse())
			},
			Entry("zero", "0"),
			Entry("one", "1"),
			Entry("two", "2"),
			Entry("three", "3"),
		)
	})

	Context("when building the target track payload", func() {
		DescribeTable("lays out the mode byte followed by three zero floats",
			func(mode pixy.TargetTrackMode) {
				payload := pixy.TargetTrackPayload(mode)
				Expect(payload).To(HaveLen(trackPayloadLen))
				Expect(payload[0]).To(Equal(byte(mode)))
				Expect(payload[trackModeByteLen:]).To(Equal(make([]byte, trackPayloadLen-trackModeByteLen)))
			},
			Entry("none", pixy.TrackNone),
			Entry("face", pixy.TrackFace),
			Entry("half body", pixy.TrackHalfBody),
			Entry("full body", pixy.TrackFullBody),
		)
	})

	Context("when parsing version responses", func() {
		It("decodes the little-endian u16 payload", func() {
			head := pixy.V2GetVer
			payload := binary.LittleEndian.AppendUint16(nil, firmwareValue)
			parsed, err := pixy.ParseU16(head, framePowerResponse(head, payload))
			Expect(err).NotTo(HaveOccurred())
			Expect(parsed).To(Equal(firmwareValue))
		})

		When("the response is malformed", func() {
			DescribeTable("rejects the frame with the matching sentinel",
				func(resp []byte, want error) {
					_, err := pixy.ParseU16(pixy.V2GetVer, resp)
					Expect(err).To(MatchError(want))
				},
				Entry("a response that echoes a different head",
					framePowerResponse(pixy.V2GetDeviceVer, binary.LittleEndian.AppendUint16(nil, firmwareValue)),
					pixy.ErrV2ResponseHeadMismatch,
				),
				Entry("a response too short to carry the u16",
					framePowerResponse(pixy.V2GetVer, nil),
					pixy.ErrV2ResponseShort,
				),
			)
		})
	})

	Context("when parsing capability responses", func() {
		It("decodes the little-endian u32 payload", func() {
			head := pixy.V2GetFuncSta
			payload := binary.LittleEndian.AppendUint32(nil, capabilityValue)
			parsed, err := pixy.ParseU32(head, framePowerResponse(head, payload))
			Expect(err).NotTo(HaveOccurred())
			Expect(parsed).To(Equal(capabilityValue))
		})

		When("the response is malformed", func() {
			DescribeTable("rejects the frame with the matching sentinel",
				func(resp []byte, want error) {
					_, err := pixy.ParseU32(pixy.V2GetFuncSta, resp)
					Expect(err).To(MatchError(want))
				},
				Entry("a response that echoes a different head",
					framePowerResponse(pixy.V2GetSN, binary.LittleEndian.AppendUint32(nil, capabilityValue)),
					pixy.ErrV2ResponseHeadMismatch,
				),
				Entry("a response too short to carry the u32",
					framePowerResponse(pixy.V2GetFuncSta, nil),
					pixy.ErrV2ResponseShort,
				),
			)
		})
	})

	Context("when parsing string responses", func() {
		DescribeTable("returns the printable prefix of the payload",
			func(payload []byte, want string) {
				head := pixy.V2GetSN
				serial, err := pixy.ParseString(head, framePowerResponse(head, payload))
				Expect(err).NotTo(HaveOccurred())
				Expect(serial).To(Equal(want))
			},
			Entry("a plain serial", []byte("EMEET0000"), "EMEET0000"),
			Entry("a serial stopped by a NUL terminator", []byte("EMEET\x00trailing"), "EMEET"),
			Entry("a serial truncated at the first control byte", []byte("EMEET\x01rest"), "EMEET"),
			Entry("a serial truncated at DEL", []byte("EMEET\x7frest"), "EMEET"),
			Entry("a serial that keeps interior spaces", []byte("SN 42"), "SN 42"),
		)

		It("reports an empty printable payload as too short", func() {
			head := pixy.V2GetSN
			payload := []byte{nulByte}
			_, err := pixy.ParseString(head, framePowerResponse(head, payload))
			Expect(err).To(MatchError(pixy.ErrV2ResponseShort))
		})

		When("the response is malformed", func() {
			DescribeTable("rejects the frame with the matching sentinel",
				func(resp []byte, want error) {
					_, err := pixy.ParseString(pixy.V2GetSN, resp)
					Expect(err).To(MatchError(want))
				},
				Entry("a response that echoes a different head",
					framePowerResponse(pixy.V2GetVer, []byte("EMEET0000")),
					pixy.ErrV2ResponseHeadMismatch,
				),
				Entry("a response too short to carry the serial",
					framePowerResponse(pixy.V2GetSN, nil),
					pixy.ErrV2ResponseShort,
				),
			)
		})
	})
})
