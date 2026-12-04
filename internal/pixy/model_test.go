package pixy

import (
	"slices"
	"strings"
	"testing"
)

func TestModelFromProductID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		product USBProductID
		want    Model
		wantOK  bool
	}{
		{"original", ProductIDOriginal, ModelOriginal, true},
		{"2K", ProductID2K, Model2K, true},
		{"Piko Dual", ProductIDPikoDual, ModelPikoDual, true},
		{"fixed C960 is not a supported model", ProductIDC960, "", false},
		{"unknown", 0x1234, "", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, ok := ModelFromProductID(tc.product)
			if ok != tc.wantOK || got != tc.want {
				t.Errorf(
					"ModelFromProductID(0x%04x) = (%q, %v), want (%q, %v)",
					tc.product,
					got,
					ok,
					tc.want,
					tc.wantOK,
				)
			}
		})
	}
}

func TestResolveProductID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		product   USBProductID
		extra     []USBProductID
		want      DeviceProfile
		wantKnown bool
	}{
		{
			name:      "static PIXY wins over extra list",
			product:   ProductIDOriginal,
			extra:     []USBProductID{ProductIDOriginal},
			want:      DeviceProfile{Model: ModelOriginal, Family: FamilyPIXY},
			wantKnown: true,
		},
		{
			name:      "Piko Dual is PIXY-family",
			product:   ProductIDPikoDual,
			want:      DeviceProfile{Model: ModelPikoDual, Family: FamilyPIXY},
			wantKnown: true,
		},
		{
			name:      "extra PID becomes PIXY-family",
			product:   0x0119,
			extra:     []USBProductID{0x0119, 0x0120},
			want:      DeviceProfile{Model: "PIXY (PID 0x0119)", Family: FamilyPIXY},
			wantKnown: true,
		},
		{
			name:      "extra PID outranks fixed-UVC classification",
			product:   ProductIDC960,
			extra:     []USBProductID{ProductIDC960},
			want:      DeviceProfile{Model: "PIXY (PID 0x003f)", Family: FamilyPIXY},
			wantKnown: true,
		},
		{
			name:      "fixed C960",
			product:   ProductIDC960,
			want:      DeviceProfile{Model: "EMEET C960", Family: FamilyFixedUVC},
			wantKnown: true,
		},
		{
			name:      "fixed C960 older enumeration",
			product:   ProductIDC960Old,
			want:      DeviceProfile{Model: "EMEET C960", Family: FamilyFixedUVC},
			wantKnown: true,
		},
		{
			name:      "fixed C960 2K",
			product:   ProductIDC9602K,
			want:      DeviceProfile{Model: "EMEET C960 2K", Family: FamilyFixedUVC},
			wantKnown: true,
		},
		{
			name:      "fixed C960 4K",
			product:   ProductIDC9604K,
			want:      DeviceProfile{Model: "EMEET C960 4K", Family: FamilyFixedUVC},
			wantKnown: true,
		},
		{
			name:      "fixed C960 4K second enumeration",
			product:   ProductIDC9604KB,
			want:      DeviceProfile{Model: "EMEET C960 4K", Family: FamilyFixedUVC},
			wantKnown: true,
		},
		{
			name:      "fixed C960 4K third enumeration",
			product:   ProductIDC9604KC,
			want:      DeviceProfile{Model: "EMEET C960 4K", Family: FamilyFixedUVC},
			wantKnown: true,
		},
		{
			name:      "fixed C960 AF",
			product:   ProductIDC960AF,
			want:      DeviceProfile{Model: "EMEET C960 AF", Family: FamilyFixedUVC},
			wantKnown: true,
		},
		{
			name:      "fixed C960 AF second enumeration",
			product:   ProductIDC960AFB,
			want:      DeviceProfile{Model: "EMEET C960 AF", Family: FamilyFixedUVC},
			wantKnown: true,
		},
		{
			name:      "fixed C950 4K",
			product:   ProductIDC9504K,
			want:      DeviceProfile{Model: "EMEET C950 4K", Family: FamilyFixedUVC},
			wantKnown: true,
		},
		{
			name:      "fixed C965",
			product:   ProductIDC965,
			want:      DeviceProfile{Model: "EMEET C965", Family: FamilyFixedUVC},
			wantKnown: true,
		},
		{
			name:      "fixed C970L",
			product:   ProductIDC970L,
			want:      DeviceProfile{Model: "EMEET C970L", Family: FamilyFixedUVC},
			wantKnown: true,
		},
		{
			name:      "fixed S800",
			product:   ProductIDS800,
			want:      DeviceProfile{Model: "EMEET S800", Family: FamilyFixedUVC},
			wantKnown: true,
		},
		{
			name:      "fixed S600",
			product:   ProductIDS600,
			want:      DeviceProfile{Model: "EMEET S600", Family: FamilyFixedUVC},
			wantKnown: true,
		},
		{
			name:      "fixed S600 second enumeration",
			product:   ProductIDS600B,
			want:      DeviceProfile{Model: "EMEET S600", Family: FamilyFixedUVC},
			wantKnown: true,
		},
		{
			name:      "fixed S600 third enumeration",
			product:   ProductIDS600C,
			want:      DeviceProfile{Model: "EMEET S600", Family: FamilyFixedUVC},
			wantKnown: true,
		},
		{
			name:      "fixed S600 fourth enumeration",
			product:   ProductIDS600D,
			want:      DeviceProfile{Model: "EMEET S600", Family: FamilyFixedUVC},
			wantKnown: true,
		},
		{
			name:      "fixed S600 fifth enumeration",
			product:   ProductIDS600E,
			want:      DeviceProfile{Model: "EMEET S600", Family: FamilyFixedUVC},
			wantKnown: true,
		},
		{
			name:      "fixed Nova",
			product:   ProductIDNova,
			want:      DeviceProfile{Model: "EMEET Nova", Family: FamilyFixedUVC},
			wantKnown: true,
		},
		{
			name:      "fixed Nova older enumeration",
			product:   ProductIDNovaOld,
			want:      DeviceProfile{Model: "EMEET Nova", Family: FamilyFixedUVC},
			wantKnown: true,
		},
		{
			name:      "fixed C980 Pro",
			product:   ProductIDC980Pro,
			want:      DeviceProfile{Model: ModelC980Pro, Family: FamilyFixedUVC},
			wantKnown: true,
		},
		{
			name:      "fixed C980 Pro 4K",
			product:   ProductIDC980Pro4K,
			want:      DeviceProfile{Model: ModelC980Pro, Family: FamilyFixedUVC},
			wantKnown: true,
		},
		{
			name:      "fixed C980 Pro older enumeration",
			product:   ProductIDC980ProOld,
			want:      DeviceProfile{Model: ModelC980Pro, Family: FamilyFixedUVC},
			wantKnown: true,
		},
		{
			name:      "fixed Nova 4K",
			product:   ProductIDNova4K,
			want:      DeviceProfile{Model: "EMEET Nova 4K", Family: FamilyFixedUVC},
			wantKnown: true,
		},
		{
			name:      "fixed Nova 4K second enumeration",
			product:   ProductIDNova4KB,
			want:      DeviceProfile{Model: "EMEET Nova 4K", Family: FamilyFixedUVC},
			wantKnown: true,
		},
		{
			name:      "fixed C60E 4K",
			product:   ProductIDC60E4K,
			want:      DeviceProfile{Model: ModelC60E4K, Family: FamilyFixedUVC},
			wantKnown: true,
		},
		{
			name:      "fixed C60E 4K second enumeration",
			product:   ProductIDC60E4KB,
			want:      DeviceProfile{Model: ModelC60E4K, Family: FamilyFixedUVC},
			wantKnown: true,
		},
		{
			name:      "fixed C60E 4K third enumeration",
			product:   ProductIDC60E4KC,
			want:      DeviceProfile{Model: ModelC60E4K, Family: FamilyFixedUVC},
			wantKnown: true,
		},
		{
			name:      "fixed C950",
			product:   ProductIDC950,
			want:      DeviceProfile{Model: ModelC950, Family: FamilyFixedUVC},
			wantKnown: true,
		},
		{
			name:      "fixed C950 second enumeration",
			product:   ProductIDC950B,
			want:      DeviceProfile{Model: ModelC950, Family: FamilyFixedUVC},
			wantKnown: true,
		},
		{
			name:      "fixed C950 third enumeration",
			product:   ProductIDC950Old,
			want:      DeviceProfile{Model: ModelC950, Family: FamilyFixedUVC},
			wantKnown: true,
		},
		{
			name:      "fixed C970",
			product:   ProductIDC970,
			want:      DeviceProfile{Model: "EMEET C970", Family: FamilyFixedUVC},
			wantKnown: true,
		},
		{
			name:      "fixed S600L",
			product:   ProductIDS600L,
			want:      DeviceProfile{Model: "EMEET S600L", Family: FamilyFixedUVC},
			wantKnown: true,
		},
		{
			name:      "unknown PID",
			product:   0x0abc,
			wantKnown: false,
		},
		{
			name:      "unknown PID with unrelated extra list",
			product:   0x0abc,
			extra:     []USBProductID{0x0119},
			wantKnown: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, known := ResolveProductID(tc.product, tc.extra)
			if known != tc.wantKnown {
				t.Fatalf("ResolveProductID(0x%04x) known = %v, want %v", tc.product, known, tc.wantKnown)
			}

			if known && got != tc.want {
				t.Errorf("ResolveProductID(0x%04x) = %+v, want %+v", tc.product, got, tc.want)
			}
		})
	}
}

func TestProductIDs(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		family Family
		want   []USBProductID
	}{
		{
			name:   "PIXY family",
			family: FamilyPIXY,
			want:   []USBProductID{0x00c0, 0x0101, 0x0118},
		},
		{
			name:   "fixed-UVC family",
			family: FamilyFixedUVC,
			want: []USBProductID{
				0x002c, 0x002d, 0x0034, 0x003c, 0x003f, 0x0050, 0x006e, 0x0073, 0x0078, 0x007c, 0x0093, 0x009b,
				0x00a5, 0x00a7, 0x00ad, 0x00af, 0x00b3, 0x00b4, 0x00b6, 0x00b7, 0x00ba, 0x00d2, 0x00e5, 0x00e6,
				0x00eb, 0x00ec, 0x00ed, 0x00ef, 0x00f3, 0x1912, 0x2013, 0x2015,
			},
		},
		{
			name:   "unknown family",
			family: Family("nope"),
			want:   nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := ProductIDs(tc.family)
			if !slices.Equal(got, tc.want) {
				t.Errorf("ProductIDs(%q) = %v, want %v", tc.family, got, tc.want)
			}
		})
	}
}

func TestUnsupportedDeviceHint(t *testing.T) {
	t.Parallel()

	t.Run("known fixed model names the device and the reason", func(t *testing.T) {
		t.Parallel()

		hint := UnsupportedDeviceHint("EMEET C960", ProductIDC960)
		for _, want := range []string{"EMEET C960", "0x003f", "not controllable", "UVC", "PIXY"} {
			if !strings.Contains(hint, want) {
				t.Errorf("hint %q missing %q", hint, want)
			}
		}
	})

	t.Run("unknown vendor product asks for opt-in or report", func(t *testing.T) {
		t.Parallel()

		hint := UnsupportedDeviceHint("", 0x0abc)
		for _, want := range []string{"unknown EMEET device", "0x0abc", "EMEET_PIXYD_EXTRA_PRODUCT_IDS", "issue"} {
			if !strings.Contains(hint, want) {
				t.Errorf("hint %q missing %q", hint, want)
			}
		}
	})
}
