//go:build linux

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
)

// TestProbeHidraw_PIXYFamilyFound drives every registered PIXY-family
// product ID through the hidraw probe so a new registry entry is covered
// without a new test (mirrors TestResolveProductID_FixedUVCRegistry).
func TestProbeHidraw_PIXYFamilyFound(t *testing.T) {
	t.Parallel()

	// HID names are hardware-reported strings the registry does not carry;
	// models with a second EMEET prefix duplicate it in the HID_NAME literal.
	hidNames := map[pixy.Model]string{
		pixy.Model2K:       "EMEET EMEET PIXY 2K",   //nolint:dupword // literal hardware-reported HID_NAME
		pixy.ModelPikoDual: "EMEET EMEET Piko Dual", //nolint:dupword // literal hardware-reported HID_NAME
	}

	for _, id := range pixy.ProductIDs(pixy.FamilyPIXY) {
		profile, ok := pixy.ResolveProductID(id, nil)
		if !ok || profile.Family != pixy.FamilyPIXY {
			t.Fatalf("registry resolution for product ID 0x%04x failed", id)
		}

		hidName, named := hidNames[profile.Model]
		if !named {
			hidName = "EMEET " + string(profile.Model)
		}

		t.Run(string(profile.Model), func(t *testing.T) {
			t.Parallel()

			const hidrawName = "hidraw7"

			// probeHidraw composes "/dev/" + the sysfs entry name, so compose
			// the expectation the same way: no test literal may name a kernel
			// device node (testHIDDev itself is an impossible subdirectory path).
			root := t.TempDir()
			createFakeHidraw(t, root, []fakeHidrawDev{
				{
					name:    hidrawName,
					hidID:   fmt.Sprintf("0003:0000328F:%08X", id),
					hidName: hidName,
				},
			})

			result, model, _ := probeHidraw(root, nil)

			want := "/dev/" + hidrawName
			if result != want {
				t.Errorf("%s: probed device = %q, want %q", profile.Model, result, want)
			}

			if model != profile.Model {
				t.Errorf("%s: model = %q, want %q", profile.Model, model, profile.Model)
			}
		})
	}
}

func TestProbeHidraw_NoPIXY(t *testing.T) {
	t.Parallel()

	// Given a sysfs tree with only non-PIXY hidraw devices
	root := t.TempDir()
	createFakeHidraw(t, root, []fakeHidrawDev{
		{
			name:    "hidraw0",
			hidID:   "0003:00003151:0000402D",
			hidName: "2.4G Wireless Mouse",
		},
		{
			name:    "hidraw3",
			hidID:   "0003:00001A2C:00004852",
			hidName: "SEMICO USB Gaming Keyboard",
		},
	})

	// When probing
	result, _, _ := probeHidraw(root, nil)

	// Then nothing is found
	if result != "" {
		t.Errorf("expected empty, got %s", result)
	}
}

func TestProbeHidraw_EmptyDir(t *testing.T) {
	t.Parallel()

	// Given an empty hidraw sysfs directory
	root := t.TempDir()

	// When probing
	result, _, _ := probeHidraw(root, nil)

	// Then nothing is found
	if result != "" {
		t.Errorf("expected empty, got %s", result)
	}
}

func TestProbeHidraw_NonexistentDir(t *testing.T) {
	t.Parallel()

	// Given a nonexistent sysfs path
	result, _, _ := probeHidraw("/nonexistent/path/hidraw", nil)

	// Then nothing is found
	if result != "" {
		t.Errorf("expected empty, got %s", result)
	}
}

func TestProbeHidraw_MixedDevices(t *testing.T) {
	t.Parallel()

	// Given a sysfs tree with mouse, keyboard, and PIXY
	pixyHidrawName := "hidraw7"
	root := t.TempDir()
	createFakeHidraw(t, root, []fakeHidrawDev{
		{
			name:    "hidraw0",
			hidID:   "0003:00003151:0000402D",
			hidName: "2.4G Wireless Mouse",
		},
		{
			name:    "hidraw3",
			hidID:   "0003:00001A2C:00004852",
			hidName: "SEMICO USB Gaming Keyboard",
		},
		{
			name:    pixyHidrawName,
			hidID:   "0003:0000328F:000000C0",
			hidName: "EMEET PIXY",
		},
		{
			name:    "hidraw8",
			hidID:   "0003:0000043E:00009A39",
			hidName: "LG Electronics Inc. LG Monitor Controls",
		},
	})

	// When probing
	result, _, _ := probeHidraw(root, nil)

	// Then the PIXY is found
	if want := "/dev/" + pixyHidrawName; result != want {
		t.Errorf("expected %s, got %s", want, result)
	}
}

func TestProbeHidraw_NoUeventFile(t *testing.T) {
	t.Parallel()

	// Given a sysfs tree with a directory but no uevent file
	root := t.TempDir()

	dirErr := os.MkdirAll(filepath.Join(root, "hidraw0", "device"), 0o755)
	if dirErr != nil {
		t.Fatalf("mkdir: %v", dirErr)
	}

	// When probing
	result, _, _ := probeHidraw(root, nil)

	// Then nothing is found (graceful skip)
	if result != "" {
		t.Errorf("expected empty, got %s", result)
	}
}

func TestHasPixyProduct(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		uevent  string
		matches bool
	}{
		{
			"compact hex (kernel format)",
			"DEVTYPE=usb_interface\nPRODUCT=328f/c0/2004\n",
			true,
		},
		{
			"PIXY 2K compact hex",
			"DEVTYPE=usb_interface\nPRODUCT=328f/118/2004\n",
			true,
		},
		{
			"Piko Dual leading zeros",
			"DEVTYPE=usb_interface\nPRODUCT=328f/0101/0100\n",
			true,
		},
		{
			"PIXY 2K leading zeros",
			"DEVTYPE=usb_interface\nPRODUCT=328f/0118/2004\n",
			true,
		},
		{
			"leading zeros",
			"DEVTYPE=usb_interface\nPRODUCT=328f/00c0/2004\n",
			true,
		},
		{
			"uppercase hex",
			"DEVTYPE=usb_interface\nPRODUCT=328F/C0/2004\n",
			true,
		},
		{
			"PIXY 2K uppercase hex",
			"DEVTYPE=usb_interface\nPRODUCT=328F/118/2004\n",
			true,
		},
		{
			"wrong vendor",
			"DEVTYPE=usb_interface\nPRODUCT=1234/c0/2004\n",
			false,
		},
		{
			"wrong product",
			"DEVTYPE=usb_interface\nPRODUCT=328f/00c1/2004\n",
			false,
		},
		{
			"no PRODUCT line",
			"DEVTYPE=usb_interface\nDRIVER=uvcvideo\n",
			false,
		},
		{
			"empty uevent",
			"",
			false,
		},
		{
			"malformed PRODUCT (one field)",
			"PRODUCT=328f\n",
			false,
		},
		{
			// The malformed first PRODUCT line used to make matchesPixyID
			// return false immediately. A valid PRODUCT line later in the
			// file should still be honored.
			"malformed PRODUCT followed by valid one",
			"PRODUCT=328f\nPRODUCT=328f/00c0/2004\n",
			true,
		},
		{
			// Reverse order: valid first, malformed second — must still
			// match on the first valid line.
			"valid PRODUCT followed by malformed",
			"PRODUCT=328f/00c0/2004\nPRODUCT=328f\n",
			true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, ok := pixyModelFromUevent([]byte(tc.uevent), "PRODUCT=", "/", 0, 1, nil)
			if ok != tc.matches {
				t.Errorf("pixyModelFromUevent(%q) = (%q, %v), want match %v", tc.uevent, got, ok, tc.matches)
			}
		})
	}
}

// TestProbeDevices_PreservesIntent pins the connectivity-vs-intent split: a
// probe (hit or miss) updates device presence only. It must never rewrite the
// desired camera mode, so a transient probe miss cannot clobber the user's
// choice (Finding 1).
func TestProbeDevices_PreservesIntent(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name          string
		initialCamera pixy.DesiredCameraMode
	}{
		{"from privacy state", pixy.DesiredPrivacy},
		{"from tracking state", pixy.DesiredTracking},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			d := newTestDaemon(t, tc.initialCamera, "", "")

			// A hit with the impossible test paths, never the real sysfs
			// probe: applyProbeResultLocked re-opens the probed hidraw node,
			// so the real probe would install a real-opener handle for
			// whatever camera is attached on this host.
			d.mu.Lock()
			d.applyProbeResultLocked(probeResult{VideoDev: testVideoDev, HidrawDev: testHIDDev})
			d.mu.Unlock()

			if d.state.Camera != tc.initialCamera {
				t.Errorf("probe result changed intent: got %s, want %s", d.state.Camera, tc.initialCamera)
			}

			if got, want := d.presence().Online, d.videoDev != ""; got != want {
				t.Errorf("presence().Online = %v, want %v (videoDev=%q)", got, want, d.videoDev)
			}
		})
	}
}
