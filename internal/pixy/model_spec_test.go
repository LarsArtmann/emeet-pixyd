package pixy_test

import (
	"fmt"

	pixy "github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// Synthetic product IDs stand in for hardware no registry lists, so no raw
// hex leaks into the specs.
const (
	// unknownProductID is absent from every registry.
	unknownProductID = pixy.USBProductID(0xffff)

	// extraProductID and otherExtraProductID are unregistered opt-in IDs.
	extraProductID      = pixy.USBProductID(0x00ff)
	otherExtraProductID = pixy.USBProductID(0x00aa)
)

var _ = Describe("Device classification by USB product ID", func() {
	Context("when the product ID is a registered PIXY-family ID", func() {
		DescribeTable("resolves to the PIXY family under the model's own name",
			func(product pixy.USBProductID, want pixy.Model) {
				profile, ok := pixy.ResolveProductID(product, nil)

				Expect(ok).To(BeTrue())
				Expect(profile.Family).To(Equal(pixy.FamilyPIXY))
				Expect(profile.Model).To(Equal(want))
			},
			Entry("the original PIXY", pixy.ProductIDOriginal, pixy.ModelOriginal),
			Entry("the PIXY 2K", pixy.ProductID2K, pixy.Model2K),
			Entry("the Piko Dual", pixy.ProductIDPikoDual, pixy.ModelPikoDual),
		)
	})

	Context("when the product ID is a registered fixed-UVC ID", func() {
		DescribeTable("resolves to the fixed-UVC family under its documented model",
			func(product pixy.USBProductID, want pixy.Model) {
				profile, ok := pixy.ResolveProductID(product, nil)

				Expect(ok).To(BeTrue())
				Expect(profile.Family).To(Equal(pixy.FamilyFixedUVC))
				Expect(profile.Model).To(Equal(want))
			},
			Entry("the C960's first enumeration", pixy.ProductIDC960, pixy.ModelC960),
			Entry("the C960's second enumeration", pixy.ProductIDC960Old, pixy.ModelC960),
			Entry("the C960's third enumeration", pixy.ProductIDC960B, pixy.ModelC960),
			Entry("the C960's fourth enumeration", pixy.ProductIDC960C, pixy.ModelC960),
			Entry("the C960's fifth enumeration", pixy.ProductIDC960D, pixy.ModelC960),
			Entry("the C960's sixth enumeration", pixy.ProductIDC960E, pixy.ModelC960),
			Entry("the C960 2K's first enumeration", pixy.ProductIDC9602K, pixy.Model("EMEET C960 2K")),
			Entry("the C960 2K's second enumeration", pixy.ProductIDC9602KB, pixy.Model("EMEET C960 2K")),
			Entry("the C960 4K's first enumeration", pixy.ProductIDC9604K, pixy.Model("EMEET C960 4K")),
			Entry("the C960 4K's second enumeration", pixy.ProductIDC9604KB, pixy.Model("EMEET C960 4K")),
			Entry("the C960 4K's third enumeration", pixy.ProductIDC9604KC, pixy.Model("EMEET C960 4K")),
			Entry("the C960 AF's first enumeration", pixy.ProductIDC960AF, pixy.Model("EMEET C960 AF")),
			Entry("the C960 AF's second enumeration", pixy.ProductIDC960AFB, pixy.Model("EMEET C960 AF")),
			Entry("the C950's first enumeration", pixy.ProductIDC950, pixy.ModelC950),
			Entry("the C950's second enumeration", pixy.ProductIDC950B, pixy.ModelC950),
			Entry("the C950's third enumeration", pixy.ProductIDC950Old, pixy.ModelC950),
			Entry("the C950 4K", pixy.ProductIDC9504K, pixy.Model("EMEET C950 4K")),
			Entry("the C965", pixy.ProductIDC965, pixy.Model("EMEET C965")),
			Entry("the C970", pixy.ProductIDC970, pixy.Model("EMEET C970")),
			Entry("the C970L", pixy.ProductIDC970L, pixy.Model("EMEET C970L")),
			Entry("the S600L", pixy.ProductIDS600L, pixy.Model("EMEET S600L")),
			Entry("the S600's first enumeration", pixy.ProductIDS600, pixy.ModelS600),
			Entry("the S600's second enumeration", pixy.ProductIDS600B, pixy.ModelS600),
			Entry("the S600's third enumeration", pixy.ProductIDS600C, pixy.ModelS600),
			Entry("the S600's fourth enumeration", pixy.ProductIDS600D, pixy.ModelS600),
			Entry("the S600's fifth enumeration", pixy.ProductIDS600E, pixy.ModelS600),
			Entry("the S800", pixy.ProductIDS800, pixy.Model("EMEET S800")),
			Entry("the Nova's first enumeration", pixy.ProductIDNova, pixy.Model("EMEET Nova")),
			Entry("the Nova's second enumeration", pixy.ProductIDNovaOld, pixy.Model("EMEET Nova")),
			Entry("the C980 Pro's first enumeration", pixy.ProductIDC980Pro, pixy.ModelC980Pro),
			Entry("the C980 Pro's second enumeration", pixy.ProductIDC980Pro4K, pixy.ModelC980Pro),
			Entry("the C980 Pro's third enumeration", pixy.ProductIDC980ProOld, pixy.ModelC980Pro),
			Entry("the Nova 4K's first enumeration", pixy.ProductIDNova4K, pixy.Model("EMEET Nova 4K")),
			Entry("the Nova 4K's second enumeration", pixy.ProductIDNova4KB, pixy.Model("EMEET Nova 4K")),
			Entry("the C60E 4K's first enumeration", pixy.ProductIDC60E4K, pixy.ModelC60E4K),
			Entry("the C60E 4K's second enumeration", pixy.ProductIDC60E4KB, pixy.ModelC60E4K),
			Entry("the C60E 4K's third enumeration", pixy.ProductIDC60E4KC, pixy.ModelC60E4K),
		)
	})

	Context("when the product ID is registered nowhere", func() {
		It("resolves to nothing", func() {
			profile, ok := pixy.ResolveProductID(unknownProductID, nil)

			Expect(ok).To(BeFalse())
			Expect(profile).To(Equal(pixy.DeviceProfile{}))
		})
	})

	Context("when the user opted extra product IDs in", func() {
		When("the extra ID collides with a fixed-UVC registry entry", func() {
			It("outranks the fixed-UVC classification with the PIXY family", func() {
				profile, ok := pixy.ResolveProductID(pixy.ProductIDS600, []pixy.USBProductID{pixy.ProductIDS600})

				Expect(ok).To(BeTrue())
				Expect(profile.Family).To(Equal(pixy.FamilyPIXY))
				Expect(profile.Model).To(Equal(pixy.ExtraModelName(pixy.ProductIDS600)))
			})
		})

		When("the extra ID is unknown to every registry", func() {
			It("classifies the device as a PIXY named after its product ID", func() {
				profile, ok := pixy.ResolveProductID(extraProductID, []pixy.USBProductID{extraProductID})
				spelling := fmt.Sprintf("0x%04x", extraProductID)

				Expect(ok).To(BeTrue())
				Expect(profile.Family).To(Equal(pixy.FamilyPIXY))
				Expect(profile.Model).To(Equal(pixy.ExtraModelName(extraProductID)))
				Expect(string(profile.Model)).To(ContainSubstring(spelling))
			})
		})

		It("leaves PIXY-family registry IDs classified exactly as without extras", func() {
			plain, plainOK := pixy.ResolveProductID(pixy.ProductIDPikoDual, nil)
			opted, optedOK := pixy.ResolveProductID(
				pixy.ProductIDPikoDual,
				[]pixy.USBProductID{extraProductID, otherExtraProductID},
			)

			Expect(opted).To(Equal(plain))
			Expect(optedOK).To(Equal(plainOK))
		})

		It("resolves an empty extra list exactly like a nil one", func() {
			empty, emptyOK := pixy.ResolveProductID(pixy.ProductIDS600, []pixy.USBProductID{})
			nilList, nilOK := pixy.ResolveProductID(pixy.ProductIDS600, nil)

			Expect(empty).To(Equal(nilList))
			Expect(emptyOK).To(Equal(nilOK))
		})
	})

	Context("when an extra product ID gets its display name", func() {
		It("distinguishes two different extra IDs", func() {
			first := pixy.ExtraModelName(extraProductID)
			second := pixy.ExtraModelName(otherExtraProductID)

			Expect(first).NotTo(Equal(second))
		})
	})

	Context("when a model name is looked up by product ID", func() {
		DescribeTable("names the PIXY model behind a PIXY-family ID",
			func(product pixy.USBProductID, want pixy.Model) {
				model, ok := pixy.ModelFromProductID(product)

				Expect(ok).To(BeTrue())
				Expect(model).To(Equal(want))
			},
			Entry("the original PIXY", pixy.ProductIDOriginal, pixy.ModelOriginal),
			Entry("the PIXY 2K", pixy.ProductID2K, pixy.Model2K),
			Entry("the Piko Dual", pixy.ProductIDPikoDual, pixy.ModelPikoDual),
		)

		DescribeTable("reports no model for an ID outside the PIXY registry",
			func(product pixy.USBProductID) {
				model, ok := pixy.ModelFromProductID(product)

				Expect(ok).To(BeFalse())
				Expect(model).To(BeEmpty())
			},
			Entry("a fixed-UVC enumeration", pixy.ProductIDS600),
			// Extras are not considered here; only the PIXY registry answers.
			Entry("a user-opted extra ID", extraProductID),
			Entry("an ID unknown to every registry", unknownProductID),
		)
	})

	Context("when the registered product IDs are listed", func() {
		It("lists every PIXY-family ID and nothing else", func() {
			Expect(pixy.ProductIDs(pixy.FamilyPIXY)).To(ConsistOf(pixyFamilyIDs()))
		})

		It("lists every fixed-UVC ID and nothing else", func() {
			Expect(pixy.ProductIDs(pixy.FamilyFixedUVC)).To(ConsistOf(fixedUVCIDs()))
		})

		It("registers no product ID in both families", func() {
			pixyIDs := pixy.ProductIDs(pixy.FamilyPIXY)
			fixedIDs := pixy.ProductIDs(pixy.FamilyFixedUVC)

			Expect(pixyIDs).NotTo(ContainElements(fixedIDs))
			Expect(fixedIDs).NotTo(ContainElements(pixyIDs))
		})

		It("returns nothing for a family outside the two registries", func() {
			Expect(pixy.ProductIDs(pixy.Family("grabber"))).To(BeNil())
		})
	})

	Context("when every registered device is checked", func() {
		It("gives every registered product ID a named model", func() {
			for _, family := range []pixy.Family{pixy.FamilyPIXY, pixy.FamilyFixedUVC} {
				for _, product := range pixy.ProductIDs(family) {
					profile, ok := pixy.ResolveProductID(product, nil)

					Expect(ok).To(BeTrue())
					Expect(profile.Model).NotTo(BeEmpty())
				}
			}
		})
	})

	Context("when the daemon explains an unsupported device", func() {
		It("tells a fixed-UVC owner the camera needs no daemon control", func() {
			hint := pixy.UnsupportedDeviceHint(string(pixy.ModelS600), pixy.ProductIDS600)

			Expect(hint).To(ContainSubstring(string(pixy.ModelS600)))
			Expect(hint).To(ContainSubstring("recognized but not controllable"))
			Expect(hint).To(ContainSubstring("standard Linux UVC driver"))
			Expect(hint).NotTo(ContainSubstring("EMEET_PIXYD_EXTRA_PRODUCT_IDS"))
		})

		It("offers the extra-ID opt-in and the reporting path for an unknown EMEET product ID", func() {
			hint := pixy.UnsupportedDeviceHint("", unknownProductID)
			spelling := fmt.Sprintf("0x%04x", unknownProductID)

			Expect(hint).To(ContainSubstring(spelling))
			Expect(hint).To(ContainSubstring("EMEET_PIXYD_EXTRA_PRODUCT_IDS"))
			Expect(hint).To(ContainSubstring("open an issue"))
		})
	})
})

// pixyFamilyIDs collects the PIXY-family product IDs from the source registry.
func pixyFamilyIDs() []pixy.USBProductID {
	return []pixy.USBProductID{
		pixy.ProductIDOriginal,
		pixy.ProductID2K,
		pixy.ProductIDPikoDual,
	}
}

// fixedUVCIDs collects the fixed-UVC product IDs from the source registry.
func fixedUVCIDs() []pixy.USBProductID {
	return []pixy.USBProductID{
		pixy.ProductIDC960,
		pixy.ProductIDC960Old,
		pixy.ProductIDC960B,
		pixy.ProductIDC960C,
		pixy.ProductIDC960D,
		pixy.ProductIDC960E,
		pixy.ProductIDC9602K,
		pixy.ProductIDC9602KB,
		pixy.ProductIDC9604K,
		pixy.ProductIDC9604KB,
		pixy.ProductIDC9604KC,
		pixy.ProductIDC960AF,
		pixy.ProductIDC960AFB,
		pixy.ProductIDC950,
		pixy.ProductIDC950B,
		pixy.ProductIDC950Old,
		pixy.ProductIDC9504K,
		pixy.ProductIDC965,
		pixy.ProductIDC970,
		pixy.ProductIDC970L,
		pixy.ProductIDS600L,
		pixy.ProductIDS600,
		pixy.ProductIDS600B,
		pixy.ProductIDS600C,
		pixy.ProductIDS600D,
		pixy.ProductIDS600E,
		pixy.ProductIDS800,
		pixy.ProductIDNova,
		pixy.ProductIDNovaOld,
		pixy.ProductIDC980Pro,
		pixy.ProductIDC980Pro4K,
		pixy.ProductIDC980ProOld,
		pixy.ProductIDNova4K,
		pixy.ProductIDNova4KB,
		pixy.ProductIDC60E4K,
		pixy.ProductIDC60E4KB,
		pixy.ProductIDC60E4KC,
	}
}
