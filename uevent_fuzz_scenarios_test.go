//go:build linux

package main

import (
	"testing"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
)

// ueventScenario is one tracked uevent wire scenario: its frame data, the
// production call shape of pixyModelFromUevent for it, and the parse results
// it must yield.
type ueventScenario struct {
	name       string
	data       string
	prefix     string
	sep        string
	vendorIdx  int
	productIdx int

	wantAction string
	wantSubsys string

	// wantModel is the model pixyModelFromUevent must resolve in the
	// scenario's shape, or empty when the wire shape cannot carry a scannable
	// PIXY line (the netlink frames embed it mid-line and the scanner only
	// reads newline-separated lines).
	wantModel pixy.Model
}

// ueventScenarios is the tracked scenario table: one entry per production
// event (video4linux/hidraw add/remove) in each wire shape parseUevent
// accepts, using the registry field forms (PRODUCT=328f/00c0/100 and
// HID_ID=0003:0000328F:000000C0). It is the tracked counterpart of the
// gitignored corpus fixtures, so go test (and CI) always exercises the eight
// scenarios as seed corpus (TODO #273).
func ueventScenarios() []ueventScenario {
	return []ueventScenario{
		{
			name:       "netlink-video-add",
			data:       "add@/devices/pci0000:00/0000:00:14.0/usb1/1-1/1-1:1.0/video4linux/video0\x00ACTION=add\x00DEVPATH=/devices/pci0000:00/0000:00:14.0/usb1/1-1/1-1:1.0/video4linux/video0\x00SUBSYSTEM=video4linux\x00DEVNAME=video0\x00PRODUCT=328f/00c0/100\x00SEQNUM=117977\x00",
			prefix:     "PRODUCT=",
			sep:        "/",
			vendorIdx:  0,
			productIdx: 1,
			wantAction: ueventAdd,
			wantSubsys: "video4linux",
			wantModel:  "",
		},
		{
			name:       "netlink-hidraw-add",
			data:       "add@/devices/pci0000:00/0000:00:14.0/usb1/1-1/1-1:1.2/0003:0000328F:000000C0.000A/hidraw/hidraw0\x00ACTION=add\x00DEVPATH=/devices/pci0000:00/0000:00:14.0/usb1/1-1/1-1:1.2/0003:0000328F:000000C0.000A/hidraw/hidraw0\x00SUBSYSTEM=hidraw\x00DEVNAME=hidraw0\x00HID_ID=0003:0000328F:000000C0\x00HID_NAME=EMEET Pixy\x00SEQNUM=117978\x00",
			prefix:     "HID_ID=",
			sep:        ":",
			vendorIdx:  1,
			productIdx: 2,
			wantAction: ueventAdd,
			wantSubsys: "hidraw",
			wantModel:  "",
		},
		{
			name:       "netlink-video-remove",
			data:       "remove@/devices/pci0000:00/0000:00:14.0/usb1/1-1/1-1:1.0/video4linux/video0\x00ACTION=remove\x00DEVPATH=/devices/pci0000:00/0000:00:14.0/usb1/1-1/1-1:1.0/video4linux/video0\x00SUBSYSTEM=video4linux\x00DEVNAME=video0\x00PRODUCT=328f/00c0/100\x00SEQNUM=117979\x00",
			prefix:     "PRODUCT=",
			sep:        "/",
			vendorIdx:  0,
			productIdx: 1,
			wantAction: ueventRemove,
			wantSubsys: "video4linux",
			wantModel:  "",
		},
		{
			name:       "netlink-hidraw-remove",
			data:       "remove@/devices/pci0000:00/0000:00:14.0/usb1/1-1/1-1:1.2/0003:0000328F:000000C0.000A/hidraw/hidraw0\x00ACTION=remove\x00DEVPATH=/devices/pci0000:00/0000:00:14.0/usb1/1-1/1-1:1.2/0003:0000328F:000000C0.000A/hidraw/hidraw0\x00SUBSYSTEM=hidraw\x00DEVNAME=hidraw0\x00HID_ID=0003:0000328F:000000C0\x00HID_NAME=EMEET Pixy\x00SEQNUM=117980\x00",
			prefix:     "HID_ID=",
			sep:        ":",
			vendorIdx:  1,
			productIdx: 2,
			wantAction: ueventRemove,
			wantSubsys: "hidraw",
			wantModel:  "",
		},
		{
			name:       "sysfs-video-add",
			data:       "ACTION=add\nDEVPATH=/devices/pci0000:00/0000:00:14.0/usb1/1-1/1-1:1.0/video4linux/video0\nSUBSYSTEM=video4linux\nDEVNAME=video0\nPRODUCT=328f/00c0/100\n",
			prefix:     "PRODUCT=",
			sep:        "/",
			vendorIdx:  0,
			productIdx: 1,
			wantAction: ueventAdd,
			wantSubsys: "video4linux",
			wantModel:  pixy.ModelOriginal,
		},
		{
			name:       "sysfs-hidraw-add",
			data:       "ACTION=add\nDEVPATH=/devices/pci0000:00/0000:00:14.0/usb1/1-1/1-1:1.2/0003:0000328F:000000C0.000A/hidraw/hidraw0\nSUBSYSTEM=hidraw\nDEVNAME=hidraw0\nDRIVER=usbhid\nHID_ID=0003:0000328F:000000C0\nHID_NAME=EMEET Pixy\n",
			prefix:     "HID_ID=",
			sep:        ":",
			vendorIdx:  1,
			productIdx: 2,
			wantAction: ueventAdd,
			wantSubsys: "hidraw",
			wantModel:  pixy.ModelOriginal,
		},
		{
			name:       "sysfs-video-remove",
			data:       "ACTION=remove\nDEVPATH=/devices/pci0000:00/0000:00:14.0/usb1/1-1/1-1:1.0/video4linux/video0\nSUBSYSTEM=video4linux\nDEVNAME=video0\nPRODUCT=328f/00c0/100\n",
			prefix:     "PRODUCT=",
			sep:        "/",
			vendorIdx:  0,
			productIdx: 1,
			wantAction: ueventRemove,
			wantSubsys: "video4linux",
			wantModel:  pixy.ModelOriginal,
		},
		{
			name:       "sysfs-hidraw-remove",
			data:       "ACTION=remove\nDEVPATH=/devices/pci0000:00/0000:00:14.0/usb1/1-1/1-1:1.2/0003:0000328F:000000C0.000A/hidraw/hidraw0\nSUBSYSTEM=hidraw\nDEVNAME=hidraw0\nDRIVER=usbhid\nHID_ID=0003:0000328F:000000C0\nHID_NAME=EMEET Pixy\n",
			prefix:     "HID_ID=",
			sep:        ":",
			vendorIdx:  1,
			productIdx: 2,
			wantAction: ueventRemove,
			wantSubsys: "hidraw",
			wantModel:  pixy.ModelOriginal,
		},
	}
}

// ueventScenarioSeeds returns the frame data of every scenario for
// FuzzParseUevent's seed corpus.
func ueventScenarioSeeds() []string {
	scenarios := ueventScenarios()

	seeds := make([]string, 0, len(scenarios))
	for _, scenario := range scenarios {
		seeds = append(seeds, scenario.data)
	}

	return seeds
}

// TestUeventScenarioSeeds pins the tracked scenario table: every seed parses
// to the action and subsystem it names, and the PIXY add/remove scenarios in
// the sysfs shape resolve pixy.ModelOriginal through the production call
// shape they carry.
func TestUeventScenarioSeeds(t *testing.T) {
	t.Parallel()

	for _, scenario := range ueventScenarios() {
		t.Run(scenario.name, func(t *testing.T) {
			t.Parallel()

			parsed := parseUevent(scenario.data)
			if parsed.Action != scenario.wantAction || parsed.Subsys != scenario.wantSubsys {
				t.Errorf("scenario %s: parseUevent() = action %q subsystem %q, want action %q subsystem %q",
					scenario.name, parsed.Action, parsed.Subsys, scenario.wantAction, scenario.wantSubsys)
			}

			if scenario.wantModel == "" {
				return
			}

			model, isPixy := pixyModelFromUevent(
				[]byte(scenario.data), scenario.prefix, scenario.sep, scenario.vendorIdx, scenario.productIdx, nil,
			)
			if !isPixy || model != scenario.wantModel {
				t.Errorf("scenario %s: pixyModelFromUevent = (%q, %t), want (%q, true)",
					scenario.name, model, isPixy, scenario.wantModel)
			}
		})
	}
}
