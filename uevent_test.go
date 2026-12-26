//go:build linux

package main

import (
	"testing"
)

func TestParseUevent(t *testing.T) {
	t.Parallel()
	// ueventOf returns a complete uevent, suppressing exhaustruct linter
	// warnings since test cases intentionally omit fields irrelevant to parseUevent.
	ueventOf := func(action, subsys, devpath string) uevent {
		return uevent{Action: action, Subsys: subsys, DevPath: devpath}
	}
	tests := []struct {
		name  string
		input string
		want  uevent
	}{
		{
			name:  "sysfs file shape: video add",
			input: "ACTION=add\nSUBSYSTEM=video4linux\nDEVPATH=/devices/pci0000:00/0000:00:14.0/usb1/1-1/1-1:1.0/video4linux/video0",
			want: ueventOf(
				"add",
				"video4linux",
				"/devices/pci0000:00/0000:00:14.0/usb1/1-1/1-1:1.0/video4linux/video0",
			),
		},
		{
			name:  "netlink wire shape: video add",
			input: "add@/devices/pci0000:00/0000:00:14.0/usb1/1-1/1-1:1.0/video4linux/video0\x00ACTION=add\x00DEVPATH=/devices/pci0000:00/0000:00:14.0/usb1/1-1/1-1:1.0/video4linux/video0\x00SUBSYSTEM=video4linux\x00MAJOR=81\x00MINOR=0\x00DEVNAME=video0\x00SEQNUM=117976\x00",
			want: ueventOf(
				"add",
				"video4linux",
				"/devices/pci0000:00/0000:00:14.0/usb1/1-1/1-1:1.0/video4linux/video0",
			),
		},
		{
			name:  "captured kernel frame (live probe 2026-12-11)",
			input: "add@/devices/virtual/mem/null\x00ACTION=add\x00DEVPATH=/devices/virtual/mem/null\x00SUBSYSTEM=mem\x00SYNTH_UUID=0\x00MAJOR=1\x00MINOR=3\x00DEVNAME=null\x00DEVMODE=0666\x00SEQNUM=117975\x00",
			want:  ueventOf("add", "mem", "/devices/virtual/mem/null"),
		},
		{
			name:  "netlink header only, no KEY=VALUE pairs",
			input: "remove@/devices/pci0000:00/hidraw/hidraw0\x00",
			want:  ueventOf("remove", "", "/devices/pci0000:00/hidraw/hidraw0"),
		},
		{
			name:  "netlink garbage without header or pairs",
			input: "GARBAGE\x00ANOTHER\x00",
			want:  uevent{},
		},
		{
			name:  "netlink NULs only",
			input: "\x00\x00\x00",
			want:  uevent{},
		},
		{
			name:  "mixed separators",
			input: "bind@/devices/x\nSUBSYSTEM=hidraw\x00",
			want:  ueventOf("bind", "hidraw", "/devices/x"),
		},
		{
			name:  "sysfs file shape: hidraw remove",
			input: "ACTION=remove\nSUBSYSTEM=hidraw\nDEVPATH=/devices/pci0000:00/hidraw/hidraw0",
			want:  ueventOf("remove", "hidraw", "/devices/pci0000:00/hidraw/hidraw0"),
		},
		{
			name:  "empty input",
			input: "",

			want: uevent{},
		},
		{
			name:  "no equals sign",
			input: "GARBAGE\nANOTHER",

			want: uevent{},
		},
		{
			name:  "header token without an at sign",
			input: "add/devices/video0\x00",

			want: uevent{},
		},
		{
			name:  "partial keys only",
			input: "ACTION=add\nMAJOR=81",
			want:  uevent{Action: ueventAdd},
		},
		{
			name:  "extra newlines",
			input: "\nACTION=add\n\nSUBSYSTEM=hidraw\n\n",
			want:  uevent{Action: ueventAdd, Subsys: "hidraw"},
		},
		{
			name:  "value contains equals",
			input: "ACTION=add\nDEVPATH=/path/with=equals",
			want:  uevent{Action: "add", DevPath: "/path/with=equals"},
		},
		{
			name:  "change action ignored",
			input: "ACTION=change\nSUBSYSTEM=video4linux\nDEVPATH=/dev/" + testVideoDev0,
			want:  ueventOf("change", "video4linux", "/dev/"+testVideoDev0),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := parseUevent(tt.input)
			if got != tt.want {
				t.Errorf("parseUevent(%q) = %+v, want %+v", tt.input, got, tt.want)
			}
		})
	}
}

func TestIsRelevantUevent(t *testing.T) {
	t.Parallel()
	// ueventCase returns a partial uevent: isRelevantUevent only inspects
	// Action and Subsys (exhaustruct_v5 is excluded in test files).
	ueventCase := func(action, subsys string) uevent {
		return uevent{Action: action, Subsys: subsys}
	}
	ueventCaseEmpty := func() uevent {
		return uevent{}
	}
	tests := []struct {
		name string
		evt  uevent
		want bool
	}{
		{name: "add video4linux", evt: ueventCase("add", "video4linux"), want: true},
		{name: "remove video4linux", evt: ueventCase("remove", "video4linux"), want: true},
		{name: "add hidraw", evt: ueventCase("add", "hidraw"), want: true},
		{name: "remove hidraw", evt: ueventCase("remove", "hidraw"), want: true},
		{name: "change action", evt: ueventCase("change", "video4linux"), want: false},
		{name: "wrong subsystem", evt: ueventCase("add", "net"), want: false},
		{name: "empty", evt: ueventCaseEmpty(), want: false},
		{name: "bind action", evt: ueventCase("bind", "hidraw"), want: false},
		{name: "add usb subsystem", evt: ueventCase("add", "usb"), want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := isRelevantUevent(tt.evt); got != tt.want {
				t.Errorf("isRelevantUevent(%+v) = %v, want %v", tt.evt, got, tt.want)
			}
		})
	}
}
