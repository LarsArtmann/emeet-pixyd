package pixy_test

import (
	"bytes"
	"testing"

	pixy "github.com/LarsArtmann/emeet-pixyd/internal/pixy"
)

// TestGestureReports_MatchTheHardwareVerifiedFrames pins the gesture write
// and read frames to the bytes the wired PIXY honours (hardware-verified
// 2026-12-29, NNTin/emeet-pixyd#8): head, the payload length twice as a
// big-endian u16, then the payload.
func TestGestureReports_MatchTheHardwareVerifiedFrames(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		got  []byte
		want []byte
	}{
		{
			"set on",
			pixy.GestureRecogSetReport(true),
			[]byte{0x09, 0x04, 0x02, 0x00, 0x00, 0x02, 0x00, 0x02, 0x02, 0x01},
		},
		{
			"set off",
			pixy.GestureRecogSetReport(false),
			[]byte{0x09, 0x04, 0x02, 0x00, 0x00, 0x02, 0x00, 0x02, 0x02, 0x00},
		},
		{
			"read",
			pixy.V2FramedReport(pixy.V2GetGestureRecogSta, []byte{pixy.GestureTypePalm}),
			[]byte{0x09, 0x04, 0x02, 0x01, 0x00, 0x01, 0x00, 0x01, 0x02},
		},
		{
			"empty payload",
			pixy.V2FramedReport(pixy.V2SetGestureRecogSta, nil),
			[]byte{0x09, 0x04, 0x02, 0x00, 0, 0, 0, 0},
		},
	}

	for _, tc := range cases {
		if !bytes.Equal(tc.got, tc.want) {
			t.Errorf("%s:\n got: % x\nwant: % x", tc.name, tc.got, tc.want)
		}
	}
}
