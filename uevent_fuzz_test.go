//go:build linux

package main

import (
	"fmt"
	"testing"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
)

// pixyRegistryUeventSeeds builds one video4linux PRODUCT= and one hidraw
// HID_ID= seed per registered PIXY-family product ID, so a newly registered
// PID can never be missing from the fuzz corpus (TODO #324).
func pixyRegistryUeventSeeds(tb testing.TB) []string {
	tb.Helper()

	productIDs := pixy.ProductIDs(pixy.FamilyPIXY)
	seeds := make([]string, 0, 2*len(productIDs))

	for _, id := range productIDs {
		if _, ok := pixy.ResolveProductID(id, nil); !ok {
			tb.Fatalf("PID 0x%04x from pixy.ProductIDs(pixy.FamilyPIXY) resolves no profile", id)
		}

		seeds = append(seeds,
			fmt.Sprintf("PRODUCT=328f/%04x/100", uint16(id)),
			fmt.Sprintf("HID_ID=0003:0000328F:%08X", uint16(id)),
		)
	}

	return seeds
}

// knownPixyRegistryModel reports whether model is registered for a
// PIXY-family product ID.
func knownPixyRegistryModel(model pixy.Model) bool {
	for _, id := range pixy.ProductIDs(pixy.FamilyPIXY) {
		if profile, ok := pixy.ResolveProductID(id, nil); ok && profile.Model == model {
			return true
		}
	}

	return false
}

// FuzzParseUevent fuzzes the uevent-driven probe parsing: the generic
// key=value parser and pixyModelFromUevent with the two production call
// shapes (video4linux PRODUCT= and hidraw HID_ID=). It closes the gap where
// the model-aware probing shipped without a 0118 fuzz seed corpus (TODO #165).
//
// Invariants: parsing never panics, and a model is only reported together
// with isPixy=true.
func FuzzParseUevent(f *testing.F) {
	seeds := append([]string{
		// Real-world shapes: original PIXY (00c0) and PIXY 2K (0118).
		"ACTION=add\nSUBSYSTEM=video4linux\nPRODUCT=328f/11c0/100",
		"PRODUCT=328f/00c0",
		"DRIVER=usbhid\nHID_ID=0003:0000328F:00000118\nHID_NAME=EMEET Pixy",
		// Recognized-but-uncontrolled EMEET hardware: fixed C960 and an
		// unknown EMEET-vendor product (both must NOT report a PIXY model).
		"PRODUCT=328f/003f/100",
		"PRODUCT=328f/0abc/100",
		// Degenerate shapes: zeros, truncations, no separator, huge indices.
		"PRODUCT=0000/0000/0000",
		"PRODUCT=328f",
		"PRODUCT=",
		"HID_ID=",
		"HID_ID=:",
		"HID_ID=::",
		"\n\n\n",
		"garbage",
		// Kernel netlink datagram shapes (NUL-separated, action@devpath
		// header): the frame captured live from a NETLINK_KOBJECT_UEVENT
		// socket on 2026-12-11 and a PIXY video-node add in the same shape.
		capturedKernelUeventFrame,
		"add@/devices/pci0000:00/0000:00:14.0/usb1/1-1/1-1:1.0/video4linux/video0\x00ACTION=add\x00DEVPATH=/devices/pci0000:00/0000:00:14.0/usb1/1-1/1-1:1.0/video4linux/video0\x00SUBSYSTEM=video4linux\x00PRODUCT=328f/11c0/100\x00SEQNUM=117976\x00",
		"\x00\x00\x00",
	}, pixyRegistryUeventSeeds(f)...)

	// Tracked scenario frames: the four production events in both wire
	// shapes, in code because testdata/fuzz is gitignored (TODO #273).
	seeds = append(seeds, ueventScenarioSeeds()...)

	for _, seed := range seeds {
		f.Add(seed, "PRODUCT=", "/", 0, 1)
		f.Add(seed, "HID_ID=", ":", 1, 2)
	}

	f.Fuzz(func(t *testing.T, data, prefix, sep string, vendorIdx, productIdx int) {
		parsed := parseUevent(data)
		_ = parsed

		model, isPixy := pixyModelFromUevent([]byte(data), prefix, sep, vendorIdx, productIdx, nil)
		if !isPixy && model != "" {
			t.Fatalf("model %q reported with isPixy=false for %q", model, data)
		}

		if isPixy && !knownPixyRegistryModel(model) {
			t.Fatalf("isPixy=true with unregistered model %q for %q", model, data)
		}
	})
}
