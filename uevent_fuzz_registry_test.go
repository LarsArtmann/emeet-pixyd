//go:build linux

package main

import (
	"fmt"
	"testing"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
)

// TestUeventRegistrySeedsRoundTrip asserts that every registered
// PIXY-family product ID, in both production uevent shapes, is recognised
// by pixyModelFromUevent as exactly its registered model (TODO #324).
func TestUeventRegistrySeedsRoundTrip(t *testing.T) {
	t.Parallel()

	productIDs := pixy.ProductIDs(pixy.FamilyPIXY)

	tests := make([]struct {
		name      string
		data      string
		prefix    string
		sep       string
		wantModel pixy.Model
	}, 0, 2*len(productIDs))

	for _, id := range productIDs {
		profile, ok := pixy.ResolveProductID(id, nil)
		if !ok {
			t.Errorf("PID 0x%04x from pixy.ProductIDs(pixy.FamilyPIXY) resolves no profile", id)

			continue
		}

		tests = append(tests,
			struct {
				name      string
				data      string
				prefix    string
				sep       string
				wantModel pixy.Model
			}{
				name:      fmt.Sprintf("video4linux PID %04x", uint16(id)),
				data:      fmt.Sprintf("PRODUCT=328f/%04x/100", uint16(id)),
				prefix:    "PRODUCT=",
				sep:       "/",
				wantModel: profile.Model,
			},
			struct {
				name      string
				data      string
				prefix    string
				sep       string
				wantModel pixy.Model
			}{
				name:      fmt.Sprintf("hidraw PID %04x", uint16(id)),
				data:      fmt.Sprintf("HID_ID=0003:0000328F:%04X", uint16(id)),
				prefix:    "HID_ID=",
				sep:       ":",
				wantModel: profile.Model,
			},
		)
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			model, isPixy := pixyModelFromUevent([]byte(tt.data), tt.prefix, tt.sep, 0, 1, nil)
			if !isPixy {
				t.Fatalf("pixyModelFromUevent(%q) = isPixy=false, want %q", tt.data, tt.wantModel)
			}

			if model != tt.wantModel {
				t.Fatalf("pixyModelFromUevent(%q) = %q, want %q", tt.data, model, tt.wantModel)
			}
		})
	}
}
