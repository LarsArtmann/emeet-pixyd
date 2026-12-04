package pixy

import (
	"fmt"
	"slices"
)

// Model identifies an EMEET device known to emeet-pixyd.
type Model string

const (
	// ModelOriginal is the original EMEET PIXY (USB product ID 0x00c0).
	ModelOriginal Model = "PIXY"

	// Model2K is the PIXY 2K variant (USB product ID 0x0118, issue #6).
	Model2K Model = "PIXY 2K"

	// ModelPikoDual is the EMEET Piko Dual (USB product ID 0x0101, issue #26).
	// Classified as PIXY-family from the official EMEET STUDIO device matrix;
	// not yet hardware-verified (ADR 2026-12-04_piko-dual-pixy-family-classification).
	ModelPikoDual Model = "Piko Dual"

	// ModelS600 is the fixed-lens EMEET SmartCam S600.
	ModelS600 Model = "EMEET S600"

	// ModelC960 is the EMEET C960.
	ModelC960 Model = "EMEET C960"

	// ModelC950 is the EMEET C950.
	ModelC950 Model = "EMEET C950"

	// ModelC980Pro is the EMEET C980 Pro.
	ModelC980Pro Model = "EMEET C980 Pro"

	// ModelC60E4K is the fixed-lens EMEET SmartCam C60E 4K.
	ModelC60E4K Model = "EMEET C60E 4K"
)

// USBProductID is the idProduct half of a USB device identity
// (idVendor:idProduct, e.g. 328f:00c0). A distinct type keeps the ID spaces
// apart: a process PID (pixy.PID) and a USB product ID must never be
// interchangeable at a call site, and the compiler now rejects a swap.
type USBProductID int64

// USB product IDs of the supported PIXY models. All three expose the same HID
// control interface and V4L2 controls: PIXY and PIXY 2K are hardware-verified,
// Piko Dual is classified from the official app's device matrix (hardware
// verification pending, see ModelPikoDual).
const (
	ProductIDOriginal USBProductID = 0x00c0
	ProductID2K       USBProductID = 0x0118
	ProductIDPikoDual USBProductID = 0x0101
)

// USB product IDs of recognized fixed-lens EMEET webcams. Sourced from
// public Linux hardware probes (linux-hardware.org device pages, raw-fetched
// 2026-09-28) and the rakhbari/emeet-control README (S600L).
const (
	ProductIDC960       USBProductID = 0x003f // HD Webcam eMeet C960 (31 probes)
	ProductIDC960Old    USBProductID = 0x2013 // HD Webcam eMeet C960, older enumeration (33 probes)
	ProductIDC960B      USBProductID = 0x006d // HD Webcam eMeet C960, third enumeration (63 probes, linux-hardware.org 2026-12-04)
	ProductIDC960C      USBProductID = 0x008b // HD Webcam C960, fourth enumeration (1 probe)
	ProductIDC960D      USBProductID = 0x00e2 // EMEET SmartCam C960, fifth enumeration (1 probe)
	ProductIDC960E      USBProductID = 0x0121 // EMEET SmartCam C960, sixth enumeration (1 probe)
	ProductIDC9602K     USBProductID = 0x007c // EMEET SmartCam C960 2K (5 probes)
	ProductIDC9602KB    USBProductID = 0x00a3 // EMEET SmartCam C960 2K, second enumeration (1 probe, linux-hardware.org 2026-12-04)
	ProductIDC9604K     USBProductID = 0x0093 // EMEET SmartCam C960 4K (7 probes, linux-hardware.org 2026-12-04)
	ProductIDC9604KB    USBProductID = 0x00b6 // EMEET SmartCam C960 4K, second enumeration (5 probes)
	ProductIDC9604KC    USBProductID = 0x00ec // EMEET SmartCam C960 4K, third enumeration (2 probes)
	ProductIDC960AF     USBProductID = 0x00a7 // EMEET SmartCam C960 AF (1 probe, linux-hardware.org 2026-12-04)
	ProductIDC960AFB    USBProductID = 0x00ed // EMEET SmartCam C960 AF, second enumeration (1 probe)
	ProductIDC950       USBProductID = 0x0073 // HD Webcam eMeet C950 (23 probes, enumerates as "USB 2.0 Camera")
	ProductIDC950B      USBProductID = 0x002c // eMeet HD Webcam C950, second enumeration (3 probes, linux-hardware.org 2026-12-04)
	ProductIDC950Old    USBProductID = 0x00ba // EMEET SmartCam C950, third enumeration (1 probe)
	ProductIDC9504K     USBProductID = 0x00b4 // EMEET SmartCam C950 4K (4 probes, linux-hardware.org 2026-12-04)
	ProductIDC965       USBProductID = 0x003c // EMEET SmartCam C965 (1 probe, linux-hardware.org 2026-12-04)
	ProductIDC970       USBProductID = 0x002d // HD Webcam C970 (3 probes)
	ProductIDC970L      USBProductID = 0x0034 // eMeet HD Webcam C970L (10 probes, linux-hardware.org 2026-12-04)
	ProductIDS600L      USBProductID = 0x00ef // EMEET SmartCam S600L (rakhbari/emeet-control)
	ProductIDS600       USBProductID = 0x0050 // EMEET SmartCam S600 (2 probes, linux-hardware.org 2026-12-04)
	ProductIDS600B      USBProductID = 0x006e // EMEET SmartCam S600, second enumeration (2 probes)
	ProductIDS600C      USBProductID = 0x00ad // EMEET SmartCam S600, third enumeration (6 probes)
	ProductIDS600D      USBProductID = 0x00d2 // EMEET SmartCam S600, fourth enumeration (4 probes)
	ProductIDS600E      USBProductID = 0x00e6 // EMEET SmartCam S600, fifth enumeration (4 probes)
	ProductIDS800       USBProductID = 0x009b // EMEET SmartCam S800 (2 probes, linux-hardware.org 2026-12-04)
	ProductIDNova       USBProductID = 0x0078 // eMeet Nova (2 probes, linux-hardware.org 2026-12-04)
	ProductIDNovaOld    USBProductID = 0x2015 // eMeet Nova, older enumeration (20 probes)
	ProductIDC980Pro    USBProductID = 0x00b7 // EMEET SmartCam C980Pro (1 probe, linux-hardware.org 2026-12-04)
	ProductIDC980Pro4K  USBProductID = 0x00b3 // EMEET SmartCam C980 Pro 4K (1 probe)
	ProductIDC980ProOld USBProductID = 0x1912 // HD Webcam eMeet C980 Pro, older enumeration (5 probes)
	ProductIDNova4K     USBProductID = 0x00af // EMEET SmartCam Nova 4K (9 probes, linux-hardware.org 2026-12-04)
	ProductIDNova4KB    USBProductID = 0x00eb // EMEET SmartCam Nova 4K, second enumeration (2 probes)
	ProductIDC60E4K     USBProductID = 0x00a5 // EMEET SmartCam C60E 4K (2 probes, linux-hardware.org 2026-12-04)
	ProductIDC60E4KB    USBProductID = 0x00e5 // EMEET SmartCam C60E 4K, second enumeration (1 probe)
	ProductIDC60E4KC    USBProductID = 0x00f3 // EMEET SmartCam C60E 4K, third enumeration (2 probes)
)

// Family classifies what emeet-pixyd can do with a device line.
type Family string

const (
	// FamilyPIXY devices speak the reverse-engineered PIXY HID protocol:
	// tracking, privacy, audio, gesture, PTZ, presets, battery. These get
	// full daemon support.
	FamilyPIXY Family = "pixy"

	// FamilyFixedUVC devices are fixed-lens EMEET webcams driven entirely by
	// the kernel's standard UVC driver. They have no vendor control surface
	// the daemon could automate, so emeet-pixyd recognizes them (for clear
	// user messaging) but never sends them vendor HID bytes.
	FamilyFixedUVC Family = "fixed-uvc"
)

// DeviceProfile is everything the daemon knows about an EMEET product.
type DeviceProfile struct {
	Model  Model
	Family Family
}

// pixyFamilyProfiles are the controllable PIXY-family products.
//
//nolint:gochecknoglobals // static device registry
var pixyFamilyProfiles = map[USBProductID]DeviceProfile{
	ProductIDOriginal: {Model: ModelOriginal, Family: FamilyPIXY},
	ProductID2K:       {Model: Model2K, Family: FamilyPIXY},
	ProductIDPikoDual: {Model: ModelPikoDual, Family: FamilyPIXY},
}

// fixedUVCProfiles are recognized fixed-lens EMEET webcams.
//
//nolint:gochecknoglobals // static device registry
var fixedUVCProfiles = map[USBProductID]DeviceProfile{
	ProductIDC960:       {Model: ModelC960, Family: FamilyFixedUVC},
	ProductIDC960Old:    {Model: ModelC960, Family: FamilyFixedUVC},
	ProductIDC960B:      {Model: ModelC960, Family: FamilyFixedUVC},
	ProductIDC960C:      {Model: ModelC960, Family: FamilyFixedUVC},
	ProductIDC960D:      {Model: ModelC960, Family: FamilyFixedUVC},
	ProductIDC960E:      {Model: ModelC960, Family: FamilyFixedUVC},
	ProductIDC9602K:     {Model: "EMEET C960 2K", Family: FamilyFixedUVC},
	ProductIDC9602KB:    {Model: "EMEET C960 2K", Family: FamilyFixedUVC},
	ProductIDC9604K:     {Model: "EMEET C960 4K", Family: FamilyFixedUVC},
	ProductIDC9604KB:    {Model: "EMEET C960 4K", Family: FamilyFixedUVC},
	ProductIDC9604KC:    {Model: "EMEET C960 4K", Family: FamilyFixedUVC},
	ProductIDC960AF:     {Model: "EMEET C960 AF", Family: FamilyFixedUVC},
	ProductIDC960AFB:    {Model: "EMEET C960 AF", Family: FamilyFixedUVC},
	ProductIDC950:       {Model: ModelC950, Family: FamilyFixedUVC},
	ProductIDC950B:      {Model: ModelC950, Family: FamilyFixedUVC},
	ProductIDC950Old:    {Model: ModelC950, Family: FamilyFixedUVC},
	ProductIDC9504K:     {Model: "EMEET C950 4K", Family: FamilyFixedUVC},
	ProductIDC965:       {Model: "EMEET C965", Family: FamilyFixedUVC},
	ProductIDC970:       {Model: "EMEET C970", Family: FamilyFixedUVC},
	ProductIDC970L:      {Model: "EMEET C970L", Family: FamilyFixedUVC},
	ProductIDS600L:      {Model: "EMEET S600L", Family: FamilyFixedUVC},
	ProductIDS600:       {Model: ModelS600, Family: FamilyFixedUVC},
	ProductIDS600B:      {Model: ModelS600, Family: FamilyFixedUVC},
	ProductIDS600C:      {Model: ModelS600, Family: FamilyFixedUVC},
	ProductIDS600D:      {Model: ModelS600, Family: FamilyFixedUVC},
	ProductIDS600E:      {Model: ModelS600, Family: FamilyFixedUVC},
	ProductIDS800:       {Model: "EMEET S800", Family: FamilyFixedUVC},
	ProductIDNova:       {Model: "EMEET Nova", Family: FamilyFixedUVC},
	ProductIDNovaOld:    {Model: "EMEET Nova", Family: FamilyFixedUVC},
	ProductIDC980Pro:    {Model: ModelC980Pro, Family: FamilyFixedUVC},
	ProductIDC980Pro4K:  {Model: ModelC980Pro, Family: FamilyFixedUVC},
	ProductIDC980ProOld: {Model: ModelC980Pro, Family: FamilyFixedUVC},
	ProductIDNova4K:     {Model: "EMEET Nova 4K", Family: FamilyFixedUVC},
	ProductIDNova4KB:    {Model: "EMEET Nova 4K", Family: FamilyFixedUVC},
	ProductIDC60E4K:     {Model: ModelC60E4K, Family: FamilyFixedUVC},
	ProductIDC60E4KB:    {Model: ModelC60E4K, Family: FamilyFixedUVC},
	ProductIDC60E4KC:    {Model: ModelC60E4K, Family: FamilyFixedUVC},
}

// ModelFromProductID maps a parsed USB product ID to its Model. The second
// return value reports whether the product ID belongs to a supported
// (PIXY-family) model.
func ModelFromProductID(product USBProductID) (Model, bool) {
	profile, ok := pixyFamilyProfiles[product]
	if !ok {
		return "", false
	}

	return profile.Model, true
}

// ProductIDs returns every registered USB product ID for family, ascending.
func ProductIDs(family Family) []USBProductID {
	var registry map[USBProductID]DeviceProfile

	switch family {
	case FamilyPIXY:
		registry = pixyFamilyProfiles
	case FamilyFixedUVC:
		registry = fixedUVCProfiles
	default:
		return nil
	}

	ids := make([]USBProductID, 0, len(registry))
	for id := range registry {
		ids = append(ids, id)
	}

	slices.Sort(ids)

	return ids
}

// ResolveProductID classifies a USB product ID. PIXY-family products win,
// then user-configured extra IDs (EMEET_PIXYD_EXTRA_PRODUCT_IDS, treated as
// PIXY-family variants — an explicit user opt-in outranks the fixed-UVC
// classification), then the fixed-UVC registry. The second return value
// reports whether the product ID is known at all.
func ResolveProductID(product USBProductID, extraProductIDs []USBProductID) (DeviceProfile, bool) {
	if profile, ok := pixyFamilyProfiles[product]; ok {
		return profile, true
	}

	if slices.Contains(extraProductIDs, product) {
		return DeviceProfile{Model: ExtraModelName(product), Family: FamilyPIXY}, true
	}

	if profile, ok := fixedUVCProfiles[product]; ok {
		return profile, true
	}

	var zero DeviceProfile

	return zero, false
}

// ExtraModelName is the display model for a user-configured extra product
// ID. It keeps the custom PID visible in logs and the UI so misclassified
// devices are easy to spot.
func ExtraModelName(product USBProductID) Model {
	return Model(fmt.Sprintf("PIXY (PID 0x%04x)", product))
}

// UnsupportedDeviceHint explains an EMEET device the daemon found but cannot
// control. An empty model means the EMEET vendor was recognized but the
// product ID is unknown; the hint then offers the explicit opt-in (PIXY-family
// variants) or asks for a report so the device can be classified.
func UnsupportedDeviceHint(model string, product USBProductID) string {
	if model == "" {
		return fmt.Sprintf(
			"unknown EMEET device (USB product ID 0x%04x) is not supported yet: "+
				"if it is a PIXY-family variant, set EMEET_PIXYD_EXTRA_PRODUCT_IDS=0x%04x to control it as a PIXY, "+
				"otherwise open an issue with this ID so the device can be classified",
			product, product,
		)
	}

	return fmt.Sprintf(
		"%s (USB product ID 0x%04x) is recognized but not controllable: fixed EMEET webcams "+
			"are fully driven by the standard Linux UVC driver, and emeet-pixyd automates only "+
			"the PIXY family's vendor features (tracking, privacy shutter, audio)",
		model, product,
	)
}
