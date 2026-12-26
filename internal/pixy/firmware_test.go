package pixy_test

import (
	"encoding/json/v2"

	pixy "github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("FirmwareVersion", func() {
	Describe("ParseFirmwareVersion", func() {
		It("parses the vendor's three-component form", func() {
			parsed, err := pixy.ParseFirmwareVersion("2.0.5")

			Expect(err).NotTo(HaveOccurred())
			Expect(parsed).To(Equal(pixy.FirmwareVersion{Major: 2, Minor: 0, Patch: 5}))
		})

		It("pads short forms with zeros", func() {
			parsed, err := pixy.ParseFirmwareVersion("2.1")

			Expect(err).NotTo(HaveOccurred())
			Expect(parsed).To(Equal(pixy.FirmwareVersion{Major: 2, Minor: 1, Patch: 0}))
		})

		It("rejects non-numeric components", func() {
			_, err := pixy.ParseFirmwareVersion("2.0.rc1")

			Expect(err).To(HaveOccurred())
		})

		It("rejects negative components", func() {
			_, err := pixy.ParseFirmwareVersion("2.-1.0")

			Expect(err).To(HaveOccurred())
		})

		It("rejects forms wider than three components", func() {
			_, err := pixy.ParseFirmwareVersion("2.0.4.1")

			Expect(err).To(HaveOccurred())
		})
	})

	Describe("String", func() {
		It("renders the dotted form", func() {
			Expect(pixy.FirmwareVersion{Major: 2, Minor: 0, Patch: 4}.String()).To(Equal("2.0.4"))
		})
	})

	Describe("Compare", func() {
		It("ranks a version equal to itself as equal", func() {
			version := pixy.FirmwareVersion{Major: 2, Minor: 0, Patch: 4}
			same := pixy.FirmwareVersion{Major: 2, Minor: 0, Patch: 4}

			Expect(version.Compare(same)).To(Equal(0))
		})

		DescribeTable(
			"orders numerically, not lexicographically",
			func(lesser, greater pixy.FirmwareVersion) {
				Expect(lesser.Compare(greater)).To(Equal(-1))
				Expect(greater.Compare(lesser)).To(Equal(1))
			},
			Entry("a patch apart",
				pixy.FirmwareVersion{Major: 2, Minor: 0, Patch: 4},
				pixy.FirmwareVersion{Major: 2, Minor: 0, Patch: 5},
			),
			Entry("a minor apart",
				pixy.FirmwareVersion{Major: 2, Minor: 0, Patch: 9},
				pixy.FirmwareVersion{Major: 2, Minor: 1, Patch: 0},
			),
			Entry("a major apart",
				pixy.FirmwareVersion{Major: 2, Minor: 9, Patch: 9},
				pixy.FirmwareVersion{Major: 3, Minor: 0, Patch: 0},
			),
			Entry("two-digit patches outrank one-digit ones",
				pixy.FirmwareVersion{Major: 2, Minor: 0, Patch: 9},
				pixy.FirmwareVersion{Major: 2, Minor: 0, Patch: 10},
			),
		)
	})

	Describe("IsZero", func() {
		It("is true only for the zero value", func() {
			Expect(pixy.FirmwareVersion{}.IsZero()).To(BeTrue())
			Expect(pixy.FirmwareVersion{Major: 2}.IsZero()).To(BeFalse())
		})
	})
})

var _ = Describe("FirmwareWordToVersion", func() {
	It("decodes the hardware-verified PIXY 4K word", func() {
		// HID head 09 01 00 04 answered 0x2004 on 2026-12-22, equal to the
		// USB bcdDevice, and the camera runs 2.0.4.
		Expect(pixy.FirmwareWordToVersion(0x2004)).
			To(Equal(pixy.FirmwareVersion{Major: 2, Minor: 0, Patch: 4}))
	})

	It("decodes a word shaped like the PIXY 2K product ID without nonsense", func() {
		// 0x0118-shaped words are exactly the shape the split must survive:
		// every nibble finds a component instead of the decode breaking.
		Expect(pixy.FirmwareWordToVersion(0x0118)).
			To(Equal(pixy.FirmwareVersion{Major: 0, Minor: 1, Patch: 0x18}))
	})
})

var _ = Describe("FirmwareManifest", func() {
	// firmwareManifestFixture is the vendor's flat shape (copied from the
	// published PIXY 2K file, digests made up); the real file carries
	// uppercase hex MD5s and two camelCase outliers among the keys.
	const firmwareManifestFixture = `{
		"ap_version": "2.0.5",
		"ap_url": "https://www.emeet.ai/device_software/EMEET_STUDIO/pixy_2k/yuntai_ap.bin",
		"ap_md5": "A1B2C3D4E5F60718293A4B5C6D7E8F90",
		"ap_version_not_allow_upgrade": [],
		"cp_version": "2.0.5",
		"cp_url": "https://www.emeet.ai/device_software/EMEET_STUDIO/pixy_2k/yuntai_cp.bin",
		"cp_md5": "0F1E2D3C4B5A69788796A5B4C3D2E1F0",
		"cp_version_not_allow_upgrade": [],
		"res_version": "2.0.5",
		"res_url": "https://www.emeet.ai/device_software/EMEET_STUDIO/pixy_2k/yuntai_res.bin",
		"res_md5": "11223344556677889900AABBCCDDEEFF",
		"res_version_not_allow_upgrade": [],
		"mcu_version": "2.0.7",
		"mcu_url": "https://www.emeet.ai/device_software/EMEET_STUDIO/pixy_2k/project.bin",
		"mcu_md5": "F00DCAFEBABEDEADF00DCAFEBABEDEAD",
		"mcu_version_not_allow_upgrade": [],
		"fic760x_version": "1.0.0",
		"fic760x_url": "https://www.emeet.ai/device_software/EMEET_STUDIO/pixy_2k/fic760x.bin",
		"fic760x_md5": "5A5A5A5A5A5A5A5A5A5A5A5A5A5A5A5A",
		"fic760x_version_not_allow_upgrade": [],
		"config_url": "https://www.emeet.ai/device_software/EMEET_STUDIO/pixy_2k/config.json",
		"config_md5": "6B6B6B6B6B6B6B6B6B6B6B6B6B6B6B6B",
		"mcuConfig_url": "https://www.emeet.ai/device_software/EMEET_STUDIO/pixy_2k/mcu_config.json",
		"mcuConfig_md5": "7C7C7C7C7C7C7C7C7C7C7C7C7C7C7C7C",
		"windows_app_version_not_allow_upgrade": [],
		"macOS_app_version_not_allow_upgrade": [],
		"isAllowAllVersionUpgradeOnly": true,
		"device_pid": "0x0118",
		"type": "Pixy 2k"
	}`

	decode := func(body string) pixy.FirmwareManifest {
		var manifest pixy.FirmwareManifest

		Expect(json.Unmarshal([]byte(body), &manifest)).NotTo(HaveOccurred())

		return manifest
	}

	It("decodes the vendor key shape", func() {
		manifest := decode(firmwareManifestFixture)

		Expect(manifest.APVersion).To(Equal("2.0.5"))
		Expect(manifest.APURL).
			To(Equal("https://www.emeet.ai/device_software/EMEET_STUDIO/pixy_2k/yuntai_ap.bin"))
		Expect(manifest.APMD5).To(Equal("A1B2C3D4E5F60718293A4B5C6D7E8F90"))
		Expect(manifest.MCUVersion).To(Equal("2.0.7"))
		Expect(manifest.MCUConfigURL).To(ContainSubstring("mcu_config.json"))
		Expect(manifest.IsAllowAllVersionUpgradeOnly).To(BeTrue())
		Expect(manifest.DevicePID).To(Equal("0x0118"))
		Expect(manifest.Type).To(Equal("Pixy 2k"))
	})

	It("LatestFirmware returns the AP version", func() {
		manifest := decode(firmwareManifestFixture)

		latest, ok := manifest.LatestFirmware()
		Expect(ok).To(BeTrue())
		Expect(latest).To(Equal(pixy.FirmwareVersion{Major: 2, Minor: 0, Patch: 5}))
	})

	It("LatestFirmware reports not-ok without a parseable ap_version", func() {
		manifest := decode(`{"ap_url": "https://example.com/yuntai_ap.bin"}`)

		_, ok := manifest.LatestFirmware()
		Expect(ok).To(BeFalse())
	})

	Describe("AppliesTo", func() {
		It("matches the device_pid product", func() {
			manifest := decode(firmwareManifestFixture)

			Expect(manifest.AppliesTo(pixy.ProductID2K)).To(BeTrue())
		})

		It("rejects another product ID", func() {
			manifest := decode(firmwareManifestFixture)

			Expect(manifest.AppliesTo(pixy.ProductIDOriginal)).To(BeFalse())
			Expect(manifest.AppliesTo(pixy.ProductIDPikoDual)).To(BeFalse())
		})

		It("rejects a manifest without a usable device_pid", func() {
			manifest := decode(`{"ap_version": "2.0.5"}`)

			Expect(manifest.AppliesTo(pixy.ProductID2K)).To(BeFalse())
		})
	})
})
