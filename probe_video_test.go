//go:build linux

package main

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
)

// TestProbeVideo4linux_PIXYFamilyFound drives every registered PIXY-family
// product ID through the video probe so a new registry entry is covered
// without a new test (mirrors TestResolveProductID_FixedUVCRegistry).
func TestProbeVideo4linux_PIXYFamilyFound(t *testing.T) {
	t.Parallel()

	for _, id := range pixy.ProductIDs(pixy.FamilyPIXY) {
		profile, ok := pixy.ResolveProductID(id, nil)
		if !ok || profile.Family != pixy.FamilyPIXY {
			t.Fatalf("registry resolution for product ID 0x%04x failed", id)
		}

		t.Run(string(profile.Model), func(t *testing.T) {
			t.Parallel()

			// Kernel compact hex product form (e.g. 328f/118/0100 for the 2K).
			product := fmt.Sprintf("%s/%x/0100", pixyVendor, id)
			root := t.TempDir()
			createFakeVideo4linux(t, root, []fakeVideoDev{
				{name: testVideoDev0, product: product, index: "0"},
				{name: testVideoDev2, product: product, index: "1"},
			})

			result, model, unsupported, gotWord := probeVideo4linux(root, nil, nil)

			want := "/dev/" + testVideoDev0
			if result != want {
				t.Errorf("%s: probed device = %q, want %q", profile.Model, result, want)
			}

			if model != profile.Model {
				t.Errorf("%s: model = %q, want %q", profile.Model, model, profile.Model)
			}

			if unsupported != "" {
				t.Errorf("%s: unexpected unsupported-device hint: %q", profile.Model, unsupported)
			}

			// The fixture carries no bcdDevice file, so the word stays unknown.
			if gotWord != 0 {
				t.Errorf("%s: firmware word = 0x%04x, want 0 without a bcdDevice file", profile.Model, gotWord)
			}
		})
	}
}

func TestProbeVideo4linux_PIXYOnlyCaptureNode(t *testing.T) {
	t.Parallel()

	testV4L2ProbesPIXY(t, []fakeVideoDev{
		{name: testVideoDev0, product: pixyUeventProduct, index: "0"},
	})
}

func TestProbeVideo4linux_PIXYNoIndexFile(t *testing.T) {
	t.Parallel()

	testV4L2ProbesPIXY(t, []fakeVideoDev{
		{name: testVideoDev0, product: pixyUeventProduct, index: ""},
	})
}

func TestProbeVideo4linux_NonPIXYSources(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		devices []fakeVideoDev
	}{
		{
			"NoPIXY",
			[]fakeVideoDev{
				{
					name:    "video1",
					product: "1511/402d/0100",
					index:   "0",
				},
			},
		},
		{
			"WrongVendorProduct",
			[]fakeVideoDev{
				{
					name:    testVideoDev0,
					product: "1234/5678/0001",
					index:   "0",
				},
			},
		},
		{"EmptyDir", nil},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			testV4L2ProbesNothing(t, tc.devices)
		})
	}
}

func TestProbeVideo4linux_NonexistentDir(t *testing.T) {
	t.Parallel()

	result, _, _, gotWord := probeVideo4linux("/nonexistent/path/video4linux", nil, nil)
	if result != "" {
		t.Errorf("expected empty, got %s", result)
	}

	if gotWord != 0 {
		t.Errorf("firmware word = 0x%04x, want 0 for a nonexistent dir", gotWord)
	}
}

func TestProbeVideo4linux_FixedEMEETRecognizedNotControllable(t *testing.T) {
	t.Parallel()

	// Given a sysfs tree with a fixed EMEET C960 (328f:003f, linux-hardware.org)
	root := t.TempDir()
	createFakeVideo4linux(t, root, []fakeVideoDev{
		{name: testVideoDev0, product: "328f/003f/100", index: "0"},
	})

	// When probing
	result, model, unsupported, _ := probeVideo4linux(root, nil, nil)

	// Then the C960 is NOT treated as a controllable device
	if result != "" {
		t.Errorf("expected no video device, got %s", result)
	}

	if model != "" {
		t.Errorf("expected no model, got %s", model)
	}

	// But it IS recognized with an actionable hint.
	for _, want := range []string{"EMEET C960", "0x003f", "/dev/" + testVideoDev0} {
		if !strings.Contains(unsupported, want) {
			t.Errorf("hint %q missing %q", unsupported, want)
		}
	}
}

func TestProbeVideo4linux_UnknownEMEETVendorHint(t *testing.T) {
	t.Parallel()

	// Given a sysfs tree with an EMEET-vendor device the registry does not know
	root := t.TempDir()
	createFakeVideo4linux(t, root, []fakeVideoDev{
		{name: testVideoDev0, product: "328f/0abc/100", index: "0"},
	})

	// When probing
	_, _, unsupported, gotWord := probeVideo4linux(root, nil, nil)

	// An unknown-variant device yields no firmware word.
	if gotWord != 0 {
		t.Errorf("firmware word = 0x%04x, want 0 for an unknown EMEET device", gotWord)
	}

	// Then the hint names the vendor, the PID, and the opt-in env var
	for _, want := range []string{"unknown EMEET device", "0x0abc", "EMEET_PIXYD_EXTRA_PRODUCT_IDS"} {
		if !strings.Contains(unsupported, want) {
			t.Errorf("hint %q missing %q", unsupported, want)
		}
	}
}

func TestProbeVideo4linux_ExtraProductIDTreatedAsPIXY(t *testing.T) {
	t.Parallel()

	// Given a sysfs tree with an unregistered PIXY-family variant
	root := t.TempDir()
	createFakeVideo4linux(t, root, []fakeVideoDev{
		{name: testVideoDev0, product: "328f/0119/100", index: "0"},
	})

	// When probing with the PID explicitly opted in
	result, model, unsupported, _ := probeVideo4linux(root, []pixy.USBProductID{0x0119}, nil)

	// Then the device is controllable under a visible custom model name
	if result != "/dev/"+testVideoDev0 {
		t.Errorf("expected /dev/%s, got %s", testVideoDev0, result)
	}

	if model != pixy.Model("PIXY (PID 0x0119)") {
		t.Errorf("model = %q, want %q", model, "PIXY (PID 0x0119)")
	}

	if unsupported != "" {
		t.Errorf("expected no unsupported hint, got %q", unsupported)
	}
}

func TestProbeVideo4linux_PIXYWinsOverFixedEMEET(t *testing.T) {
	t.Parallel()

	// Given a sysfs tree with both a fixed C960 and a controllable PIXY
	root := t.TempDir()
	createFakeVideo4linux(t, root, []fakeVideoDev{
		{name: testVideoDev0, product: "328f/003f/100", index: "0"},
		{name: testVideoDev2, product: pixyUeventProduct, index: "0"},
	})

	// When probing
	result, model, unsupported, _ := probeVideo4linux(root, nil, nil)

	// Then the PIXY wins and no unsupported hint leaks
	if result != "/dev/"+testVideoDev2 {
		t.Errorf("expected /dev/%s, got %s", testVideoDev2, result)
	}

	if model != pixy.ModelOriginal {
		t.Errorf("model = %q, want %q", model, pixy.ModelOriginal)
	}

	if unsupported != "" {
		t.Errorf("expected no unsupported hint, got %q", unsupported)
	}
}

func TestUnsupportedEMEETFromUevent_ControllableDeviceYieldsEmpty(t *testing.T) {
	t.Parallel()

	uevent := []byte("PRODUCT=328f/00c0/2004\n")
	if hint := unsupportedEMEETFromUevent(uevent, "PRODUCT=", "/", 0, 1, "/dev/"+testVideoDev0); hint != "" {
		t.Errorf("expected empty hint for controllable PIXY, got %q", hint)
	}
}

func TestProbeVideo4linux_OBSCamIgnored(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	obsDir := filepath.Join(root, "video1")
	writeFakeFile(t, filepath.Join(obsDir, "name"), "OBS Cam")
	writeFakeFile(t, filepath.Join(obsDir, "index"), "0")

	testV4L2ProbesPIXY(t, []fakeVideoDev{
		{name: testVideoDev0, product: pixyUeventProduct, index: "0"},
	})
}

func TestProbeVideo4linux_MetadataNodeSkipped(t *testing.T) {
	t.Parallel()

	testV4L2ProbesNothing(t, []fakeVideoDev{
		{name: testVideoDev2, product: pixyUeventProduct, index: "1"},
	})
}

func TestProbeVideo4linux_MultipleCamerasPIXYSecond(t *testing.T) {
	t.Parallel()

	// Given a sysfs tree with another camera first, then PIXY
	root := t.TempDir()

	otherDir := filepath.Join(root, testVideoDev0)
	writeFakeFile(
		t,
		filepath.Join(otherDir, "device/modalias"),
		"usb:v1234p5678d0100dcEFdsc02dp01ic0Eisc01ip00in00",
	)
	writeFakeFile(t, filepath.Join(otherDir, "index"), "0")
	writeFakeFile(t, filepath.Join(otherDir, "name"), "Other Camera")

	createFakeVideo4linux(t, root, []fakeVideoDev{
		{
			name:    testVideoDev2,
			product: pixyUeventProduct,
			index:   "0",
		},
	})

	// When probing
	result, _, _, gotWord := probeVideo4linux(root, nil, nil)

	// Then the PIXY is found even though it's not the first device
	if result != "/dev/"+testVideoDev2 {
		t.Errorf("expected /dev/%s, got %s", testVideoDev2, result)
	}

	// The fixture carries no bcdDevice file, so the word stays unknown.
	if gotWord != 0 {
		t.Errorf("firmware word = 0x%04x, want 0 without a bcdDevice file", gotWord)
	}
}

func TestSetDeviceState_CircuitBreaker(t *testing.T) {
	t.Parallel()

	d := newTestDaemon(t, pixy.DesiredIdle, testVideoDev, testHIDDev)

	setHIDDev(d, &failingHID{err: errors.New("device busy")})
	setHIDFailCount(d, hidCircuitBreakerThreshold)

	err := d.setDeviceState(
		context.Background(),
		[]byte{0},
		[]byte{0},
		func(_ *Daemon) {},
	)
	if err == nil {
		t.Fatal("expected circuit-open error")
	}

	if !errors.Is(err, pixy.ErrPIXYNotConnected) {
		t.Errorf("circuit-open error should wrap ErrPIXYNotConnected, got: %v", err)
	}
}
