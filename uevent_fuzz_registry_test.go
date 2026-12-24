//go:build linux

package main

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
)

// ueventShape is one production call shape of pixyModelFromUevent.
type ueventShape struct {
	name       string
	prefix     string
	sep        string
	vendorIdx  int
	productIdx int
}

// video4linuxShape reads a PRODUCT=vendor/product/version uevent line.
var video4linuxShape = ueventShape{ //nolint:gochecknoglobals // read-only table value
	name:       "video4linux",
	prefix:     "PRODUCT=",
	sep:        "/",
	vendorIdx:  0,
	productIdx: 1,
}

// hidrawShape reads a HID_ID=bus:vendor:product uevent line.
var hidrawShape = ueventShape{ //nolint:gochecknoglobals // read-only table value
	name:       "hidraw",
	prefix:     "HID_ID=",
	sep:        ":",
	vendorIdx:  1,
	productIdx: 2,
}

// shapeOfSeed reports the production shape a registry seed was built for.
func shapeOfSeed(seed string) ueventShape {
	if strings.HasPrefix(seed, hidrawShape.prefix) {
		return hidrawShape
	}

	return video4linuxShape
}

// TestUeventRegistrySeedsRoundTrip asserts that every registry-derived seed
// is recognised by pixyModelFromUevent, in its own production call shape, as
// exactly the model its product ID is registered under (TODO #324).
func TestUeventRegistrySeedsRoundTrip(t *testing.T) {
	t.Parallel()

	productIDs := pixy.ProductIDs(pixy.FamilyPIXY)

	seeds := pixyRegistryUeventSeeds(t)
	if len(seeds) != 2*len(productIDs) {
		t.Fatalf("pixyRegistryUeventSeeds built %d seeds for %d registered product IDs, want %d",
			len(seeds), len(productIDs), 2*len(productIDs))
	}

	for _, seed := range seeds {
		shape := shapeOfSeed(seed)

		fields := strings.Split(strings.TrimPrefix(seed, shape.prefix), shape.sep)
		if len(fields) <= shape.productIdx {
			t.Fatalf("seed %q has no field %d for shape %s", seed, shape.productIdx, shape.name)
		}

		raw, parseErr := strconv.ParseUint(fields[shape.productIdx], 16, 16)
		if parseErr != nil {
			t.Fatalf("seed %q carries no hex product ID: %v", seed, parseErr)
		}

		id := pixy.USBProductID(raw)

		profile, known := pixy.ResolveProductID(id, nil)
		if !known || profile.Family != pixy.FamilyPIXY {
			t.Fatalf("seed %q carries PID 0x%04x, which is no registered PIXY-family product", seed, id)
		}

		t.Run(fmt.Sprintf("%s PID %04x", shape.name, id), func(t *testing.T) {
			t.Parallel()

			model, isPixy := pixyModelFromUevent([]byte(seed), shape.prefix, shape.sep, shape.vendorIdx, shape.productIdx, nil)
			if !isPixy || model != profile.Model {
				t.Fatalf("pixyModelFromUevent(%q, %s) = (%q, %t), want (%q, true)",
					seed, shape.name, model, isPixy, profile.Model)
			}
		})
	}
}

// TestUeventRegistrySeedsCoverEveryRegisteredModel asserts the fuzz seed
// builder derives its seeds from the registry: no registered PIXY-family
// model may be absent from the seeds.
func TestUeventRegistrySeedsCoverEveryRegisteredModel(t *testing.T) {
	t.Parallel()

	seen := make(map[pixy.Model]bool)

	for _, seed := range pixyRegistryUeventSeeds(t) {
		shape := shapeOfSeed(seed)

		model, isPixy := pixyModelFromUevent([]byte(seed), shape.prefix, shape.sep, shape.vendorIdx, shape.productIdx, nil)
		if isPixy {
			seen[model] = true
		}
	}

	for _, id := range pixy.ProductIDs(pixy.FamilyPIXY) {
		profile, known := pixy.ResolveProductID(id, nil)
		if known && profile.Family == pixy.FamilyPIXY && !seen[profile.Model] {
			t.Errorf("registered model %q (PID 0x%04x) has no registry-derived fuzz seed", profile.Model, id)
		}
	}
}
