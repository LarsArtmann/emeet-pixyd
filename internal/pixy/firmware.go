package pixy

import (
	"fmt"
	"strconv"
	"strings"

	errorfamily "github.com/larsartmann/go-error-family"
)

// FirmwareVersion is a dotted camera-firmware version ("2.0.4"). The vendor
// publishes component versions (AP, CP, resource, MCU) in this shape, and the
// camera reports its main-firmware word in the encoding decoded by
// FirmwareWordToVersion.
type FirmwareVersion struct {
	Major int
	Minor int
	Patch int
}

const (
	// firmwareVersionComponents is the widest dotted form the parser accepts
	// (major.minor.patch); shorter forms zero-pad.
	firmwareVersionComponents = 3

	// firmwareWordMajorShift and firmwareWordMinorShift plus the two masks
	// are the assumed nibble split of the 16-bit version word decoded by
	// FirmwareWordToVersion (top nibble major, second nibble minor, low byte
	// patch); the decode itself is hardware-verified for the single word
	// 0x2004 only.
	firmwareWordMajorShift = 12
	firmwareWordMinorShift = 8
	firmwareWordMinorMask  = 0xF
	firmwareWordPatchMask  = 0xFF
)

// ParseFirmwareVersion parses a dotted version ("2.0.4"). Short forms pad
// with zeros ("2" is 2.0.0); anything non-numeric, negative, or wider than
// three components is a rejection.
func ParseFirmwareVersion(version string) (FirmwareVersion, error) {
	parts := strings.Split(version, ".")
	if len(parts) > firmwareVersionComponents {
		return FirmwareVersion{}, errorfamily.NewRejection(
			"firmware.version_parse",
			fmt.Sprintf("cannot parse %q as a firmware version (major.minor.patch)", version),
		)
	}

	numbers := [3]int{}

	for index, part := range parts {
		parsed, parseErr := strconv.Atoi(part)
		if parseErr != nil || parsed < 0 {
			return FirmwareVersion{}, errorfamily.NewRejection(
				"firmware.version_parse",
				fmt.Sprintf("cannot parse %q as a firmware version (major.minor.patch)", version),
			)
		}

		numbers[index] = parsed
	}

	return FirmwareVersion{Major: numbers[0], Minor: numbers[1], Patch: numbers[2]}, nil
}

// String renders the dotted form the vendor publishes ("2.0.4").
func (v FirmwareVersion) String() string {
	return fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch)
}

// Compare compares two versions numerically: -1 (v older), 0 (equal), 1
// (v newer). Components compare as integers, so 2.0.10 outranks 2.0.9.
func (v FirmwareVersion) Compare(other FirmwareVersion) int {
	for _, pair := range [3][2]int{
		{v.Major, other.Major},
		{v.Minor, other.Minor},
		{v.Patch, other.Patch},
	} {
		switch {
		case pair[0] < pair[1]:
			return -1
		case pair[0] > pair[1]:
			return 1
		}
	}

	return 0
}

// IsZero reports whether the version carries no component at all — the zero
// value, meaning "unknown", never a real firmware release.
func (v FirmwareVersion) IsZero() bool {
	return v.Major == 0 && v.Minor == 0 && v.Patch == 0
}

// FirmwareWordToVersion decodes the camera's 16-bit main-firmware version
// word into its dotted version. EVIDENCE: the word itself is
// hardware-verified — the PIXY 4K on this desk answered HID head
// `09 01 00 04` with 0x2004 on 2026-12-22, equal to the USB bcdDevice, and
// that camera runs firmware 2.0.4 (map doc §3.5a). The nibble split BEYOND
// that one word is assumed: major from the top nibble, minor from the
// second nibble, patch from the low byte. No second word has been observed
// to confirm the split, so a surprising future word (say a BCD-packed one)
// must be re-checked against the vendor version string before trusting it.
func FirmwareWordToVersion(word uint16) FirmwareVersion {
	return FirmwareVersion{
		Major: int(word >> firmwareWordMajorShift),
		Minor: int((word >> firmwareWordMinorShift) & firmwareWordMinorMask),
		Patch: int(word & firmwareWordPatchMask),
	}
}

// FirmwareManifest is the flat JSON object the vendor publishes per model
// (teardown 2026-12-22, report docs/reviews/2026-12-22_pixy-firmware-teardown.html).
// For PIXY 2K it is public at www.emeet.ai under device_software/EMEET_STUDIO;
// the PIXY 4K sits behind the app-only fw.emeet.ai API and is unavailable.
// The daemon never flashes firmware (that stays with the EMEET STUDIO app);
// it only reads the manifest to compare versions. Field order mirrors the
// vendor file; the JSON keys are the vendor's and must not be renamed.
//
//nolint:tagliatelle // vendor keys are snake_case plus two camelCase outliers; the wire contract wins
type FirmwareManifest struct {
	APVersion                string   `json:"ap_version"`
	APURL                    string   `json:"ap_url"`
	APMD5                    string   `json:"ap_md5"`
	APVersionNotAllowUpgrade []string `json:"ap_version_not_allow_upgrade"`

	CPVersion                string   `json:"cp_version"`
	CPURL                    string   `json:"cp_url"`
	CPMD5                    string   `json:"cp_md5"`
	CPVersionNotAllowUpgrade []string `json:"cp_version_not_allow_upgrade"`

	RESVersion                string   `json:"res_version"`
	RESURL                    string   `json:"res_url"`
	RESMD5                    string   `json:"res_md5"`
	RESVersionNotAllowUpgrade []string `json:"res_version_not_allow_upgrade"`

	MCUVersion                string   `json:"mcu_version"`
	MCUURL                    string   `json:"mcu_url"`
	MCUMD5                    string   `json:"mcu_md5"`
	MCUVersionNotAllowUpgrade []string `json:"mcu_version_not_allow_upgrade"`

	FICVersion                string   `json:"fic760x_version"`
	FICURL                    string   `json:"fic760x_url"`
	FICMD5                    string   `json:"fic760x_md5"`
	FICVersionNotAllowUpgrade []string `json:"fic760x_version_not_allow_upgrade"`

	ConfigURL    string `json:"config_url"`
	ConfigMD5    string `json:"config_md5"`
	MCUConfigURL string `json:"mcuConfig_url"`
	MCUConfigMD5 string `json:"mcuConfig_md5"`

	WindowsAppVersionNotAllowUpgrade []string `json:"windows_app_version_not_allow_upgrade"`
	MacOSAppVersionNotAllowUpgrade   []string `json:"macOS_app_version_not_allow_upgrade"`

	IsAllowAllVersionUpgradeOnly bool   `json:"isAllowAllVersionUpgradeOnly"`
	DevicePID                    string `json:"device_pid"`
	Type                         string `json:"type"`
}

// LatestFirmware returns the AP (HID server) version the manifest publishes,
// the component that owns the camera's main-firmware version word. ok is
// false when the manifest lacks a parseable ap_version.
func (m FirmwareManifest) LatestFirmware() (FirmwareVersion, bool) {
	version, err := ParseFirmwareVersion(m.APVersion)

	return version, err == nil
}

// AppliesTo reports whether the manifest names the given USB product ID in
// its device_pid field ("0x0118" in the published PIXY 2K file). A manifest
// for another model must never produce a verdict for this device, even when
// the fetch answered 200.
func (m FirmwareManifest) AppliesTo(pid USBProductID) bool {
	manifestPID, err := ParseUSBProductID(m.DevicePID)

	return err == nil && manifestPID == pid
}
