package pixy_test

import (
	"encoding/json/v2"
	"fmt"
	"strings"

	pixy "github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// Preset fixture positions, named so specs and table entries carry no magic
// numbers.
const (
	panDesk  = 30
	tiltDesk = -10
	zoomDesk = 120
)

// Home and moved position fixtures for overwrite and round-trip specs.
const (
	panHome  = 0
	tiltHome = 0
	zoomHome = 100

	panMoved  = 99
	tiltMoved = -7
	zoomMoved = 140
)

// Counts derived from the exported limits so the specs track the domain rules.
const (
	// presetsBelowLimit fills the collection to one slot short of capacity.
	presetsBelowLimit = pixy.MaxPresets - 1
	// nameOneRuneOver exceeds the name limit by exactly one rune.
	nameOneRuneOver = pixy.MaxPresetNameLength + 1
)

// fillPresets stores count presets named "preset-00", "preset-01", … at the
// desk fixture position, so capacity specs start from a deterministic map.
func fillPresets(presets pixy.PresetMap, count int) {
	for i := range count {
		err := presets.Set(fmt.Sprintf("preset-%02d", i), pixy.PTZValues{Pan: panDesk, Tilt: tiltDesk, Zoom: zoomDesk})
		Expect(err).NotTo(HaveOccurred())
	}
}

var _ = Describe("Named PTZ presets", func() {
	Context("when validating a preset name", func() {
		DescribeTable("accepts a well-formed name",
			func(name string) {
				Expect(pixy.ValidatePresetName(name)).To(Succeed())
			},
			Entry("letters", "home"),
			Entry("letters and digits", "spot9"),
			Entry("digits and a hyphen", "seat-2"),
			Entry("an underscore", "under_score"),
			Entry("a multi-word name with spaces", "living room tv"),
			Entry("leading and trailing spaces", "  padded  "),
			Entry("the maximum rune count in multi-byte runes", strings.Repeat("é", pixy.MaxPresetNameLength)),
		)

		DescribeTable("rejects an ill-formed name",
			func(name string) {
				err := pixy.ValidatePresetName(name)
				Expect(err).To(MatchError(pixy.ErrInvalidPresetName))
			},
			Entry("empty", ""),
			Entry("only spaces", "   "),
			Entry("only a tab", "\t"),
			Entry("one rune over the limit", strings.Repeat("é", nameOneRuneOver)),
			Entry("a forward slash", "up/stairs"),
			Entry("a backslash", `up\stairs`),
			Entry("a newline control character", "multi\nline"),
			Entry("a non-printing control character", "bell\u0007room"),
		)
	})

	Context("when saving a preset", func() {
		It("stores the position so recall returns exactly the saved pan, tilt, and zoom", func() {
			presets := pixy.NewPresetMap()
			err := presets.Set("desk", pixy.PTZValues{Pan: panDesk, Tilt: tiltDesk, Zoom: zoomDesk})
			Expect(err).NotTo(HaveOccurred())

			saved, ok := presets.Get("desk")
			Expect(ok).To(BeTrue())
			Expect(saved).To(Equal(pixy.PTZValues{Pan: panDesk, Tilt: tiltDesk, Zoom: zoomDesk}))
		})

		It("trims surrounding spaces so a padded name resolves under its bare form", func() {
			presets := pixy.NewPresetMap()
			err := presets.Set("  desk  ", pixy.PTZValues{Pan: panDesk, Tilt: tiltDesk, Zoom: zoomDesk})
			Expect(err).NotTo(HaveOccurred())

			saved, ok := presets.Get("desk")
			Expect(ok).To(BeTrue())
			Expect(saved).To(Equal(pixy.PTZValues{Pan: panDesk, Tilt: tiltDesk, Zoom: zoomDesk}))

			names := presets.SortedNames()
			Expect(names).To(Equal([]string{"desk"}))
		})

		It("rejects a name that is empty after trimming, even with room to spare", func() {
			presets := pixy.NewPresetMap()
			err := presets.Set("   ", pixy.PTZValues{Pan: panDesk, Tilt: tiltDesk, Zoom: zoomDesk})
			Expect(err).To(MatchError(pixy.ErrInvalidPresetName))
			Expect(presets).To(BeEmpty())
		})

		It("stores nothing when the name is invalid, even with room to spare", func() {
			presets := pixy.NewPresetMap()
			err := presets.Set("", pixy.PTZValues{Pan: panDesk, Tilt: tiltDesk, Zoom: zoomDesk})
			Expect(err).To(MatchError(pixy.ErrInvalidPresetName))
			Expect(presets).To(BeEmpty())
		})
	})

	When("the collection is full", func() {
		It("rejects a new name with the capacity error and leaves the stored presets untouched", func() {
			presets := pixy.NewPresetMap()
			fillPresets(presets, pixy.MaxPresets)
			err := presets.Set("overflow", pixy.PTZValues{Pan: panMoved, Tilt: tiltMoved, Zoom: zoomMoved})
			Expect(err).To(MatchError(pixy.ErrPresetMapFull))
			Expect(presets).To(HaveLen(pixy.MaxPresets))
			kept, ok := presets.Get("preset-00")
			Expect(ok).To(BeTrue())
			Expect(kept).To(Equal(pixy.PTZValues{Pan: panDesk, Tilt: tiltDesk, Zoom: zoomDesk}))
		})

		It("still overwrites an existing name with a new position", func() {
			presets := pixy.NewPresetMap()
			fillPresets(presets, pixy.MaxPresets)
			err := presets.Set("preset-00", pixy.PTZValues{Pan: panMoved, Tilt: tiltMoved, Zoom: zoomMoved})
			Expect(err).NotTo(HaveOccurred())

			moved, ok := presets.Get("preset-00")
			Expect(ok).To(BeTrue())
			Expect(moved).To(Equal(pixy.PTZValues{Pan: panMoved, Tilt: tiltMoved, Zoom: zoomMoved}))
		})
	})

	Context("when reporting capacity", func() {
		It("is not full while one slot below the limit is still free", func() {
			presets := pixy.NewPresetMap()
			fillPresets(presets, presetsBelowLimit)
			Expect(presets.IsFull()).To(BeFalse())
		})

		It("is full exactly at the preset limit", func() {
			presets := pixy.NewPresetMap()
			fillPresets(presets, pixy.MaxPresets)
			Expect(presets.IsFull()).To(BeTrue())
		})
	})

	Context("when recalling a preset", func() {
		It("reports not-found for a name that was never saved", func() {
			missing, ok := pixy.NewPresetMap().Get("ghost")
			Expect(ok).To(BeFalse())
			Expect(missing).To(Equal(pixy.PTZValues{}))
		})
	})

	Context("when listing preset names", func() {
		It("returns the stored names sorted alphabetically", func() {
			presets := pixy.PresetMap{
				"window seat": pixy.PTZValues{Pan: panDesk, Tilt: tiltDesk, Zoom: zoomDesk},
				"alcove":      pixy.PTZValues{Pan: panHome, Tilt: tiltHome, Zoom: zoomHome},
				"mezzanine":   pixy.PTZValues{Pan: panMoved, Tilt: tiltMoved, Zoom: zoomMoved},
			}
			Expect(presets.SortedNames()).To(Equal([]string{"alcove", "mezzanine", "window seat"}))
		})

		It("returns an empty, non-nil list for an empty collection", func() {
			names := pixy.NewPresetMap().SortedNames()
			Expect(names).NotTo(BeNil())
			Expect(names).To(BeEmpty())
		})
	})

	Context("when round-tripping through JSON", func() {
		It("serializes as a plain object keyed by name and restores the stored positions", func() {
			saved := pixy.PresetMap{
				"desk": pixy.PTZValues{Pan: panDesk, Tilt: tiltDesk, Zoom: zoomDesk},
				"home": pixy.PTZValues{Pan: panHome, Tilt: tiltHome, Zoom: zoomHome},
			}
			data, err := json.Marshal(saved)
			Expect(err).NotTo(HaveOccurred())
			Expect(data).To(MatchJSON(`{"desk":{"pan":30,"tilt":-10,"zoom":120},"home":{"pan":0,"tilt":0,"zoom":100}}`))

			var restored pixy.PresetMap

			err = json.Unmarshal(data, &restored)
			Expect(err).NotTo(HaveOccurred())
			Expect(restored).To(Equal(saved))
		})
	})
})
