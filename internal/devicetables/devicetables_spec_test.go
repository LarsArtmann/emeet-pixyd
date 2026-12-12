package devicetables_test

import (
	"fmt"
	"strings"

	devicetables "github.com/LarsArtmann/emeet-pixyd/internal/devicetables"
	pixy "github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// Fixture texts and marker positions the extract and replace specs build
// documents from.
const (
	// specSection names the generated section the extract and replace specs use.
	specSection = "spec-section"
	// introLine stands for the text a document holds before the generated section.
	introLine = "intro text"
	// outroLine stands for the text a document holds after the generated section.
	outroLine = "outro text"
	// sectionBody is the body the extract specs expect between the markers.
	sectionBody = "generated line one\ngenerated line two"
	// replacementBody is the body the replace specs write into a section.
	replacementBody = "replaced line one\nreplaced line two"
)

// Comment syntaxes a marker line may use: HTML comments in Markdown files and
// expression comments in MDX files.
const (
	htmlCommentOpen  = "<!-- "
	htmlCommentClose = " -->"
	mdxCommentOpen   = "{/* "
	mdxCommentClose  = " */}"
)

// Line positions and column positions inside a rendered pipe table.
const (
	tableHeaderLine         = 0
	tableSeparatorLine      = 1
	tableFirstRowLine       = 2
	controlledDisplayColumn = 1
	// minPipeTableLines is a header line plus a separator line plus one row.
	minPipeTableLines = 3
)

// Marker fixture lines of both supported comment syntaxes for the spec section.
var (
	markdownStart = devicetables.StartMarker(specSection)
	markdownEnd   = devicetables.EndMarker(specSection)
	mdxStart      = mdxMarker(markdownStart)
	mdxEnd        = mdxMarker(markdownEnd)
	// specStartToken and specEndToken are the bare marker tokens the section
	// functions match marker lines against, whatever comment syntax surrounds
	// them; the trailing space pins the suffix to the token end.
	specStartToken = strings.TrimPrefix(devicetables.MarkerPrefix, htmlCommentOpen) + specSection + ":start "
	specEndToken   = strings.TrimPrefix(devicetables.MarkerPrefix, htmlCommentOpen) + specSection + ":end "
	// unpairedMarkersMessage is the distinctive part of the error both section
	// functions reject a document without one start followed by one end marker
	// with. It names the bare tokens, so a stale document shows which markers
	// it needs.
	unpairedMarkersMessage = "needs one " + specStartToken + " line followed by one " + specEndToken + " line"
	// duplicatedMarkerMessage is the distinctive part of the error a document
	// with a repeated marker is rejected with.
	duplicatedMarkerMessage = "appears more than once"
)

var _ = Describe("Generated device tables", func() {
	Context("when marking section boundaries", func() {
		DescribeTable("brackets a section with HTML comments differing only in suffix",
			func(section string) {
				start := devicetables.StartMarker(section)
				end := devicetables.EndMarker(section)

				Expect(
					start,
				).To(Equal(devicetables.MarkerPrefix + section + ":start " + devicetables.MarkerSuffix))
				Expect(
					end,
				).To(Equal(devicetables.MarkerPrefix + section + ":end " + devicetables.MarkerSuffix))

				Expect(strings.Replace(end, ":end", ":start", 1)).To(Equal(start))
			},
			Entry("for the controlled section", devicetables.ControlledSection),
			Entry("for the recognized section", devicetables.RecognizedSection),
			Entry("for an arbitrary section name", "custom-table"),
		)
	})

	Context("when rendering the controlled-device table", func() {
		It("leads the table with a Status, Device, and USB ID header row", func() {
			headerRow, _, _ := strings.Cut(devicetables.Controlled(), "\n")

			Expect(pipeTableCells(headerRow)).To(Equal([]string{"Status", "Device", "USB ID"}))
		})

		It("renders exactly one row per controllable PIXY-family model", func() {
			bodyRows := pipeTableBody(devicetables.Controlled())

			Expect(bodyRows).To(HaveLen(len(registeredModels(pixy.FamilyPIXY))))
			Expect(displayCells(bodyRows)).To(ConsistOf(expectedDisplays()))
		})

		It("shows the hexadecimal USB ID of every controllable product", func() {
			table := devicetables.Controlled()

			for _, id := range pixy.ProductIDs(pixy.FamilyPIXY) {
				Expect(table).To(ContainSubstring(usbID(id)))
			}
		})
	})

	Context("when rendering the recognized-device table", func() {
		It("leads the table with a Device and USB ID header row", func() {
			headerRow, _, _ := strings.Cut(devicetables.Recognized(), "\n")

			Expect(pipeTableCells(headerRow)).To(Equal([]string{"Device", "USB ID"}))
		})

		It("contains every registered fixed-UVC model", func() {
			table := devicetables.Recognized()

			for _, model := range registeredModels(pixy.FamilyFixedUVC) {
				Expect(table).To(ContainSubstring(model))
			}
		})

		It("shows the hexadecimal USB ID of every recognized product", func() {
			table := devicetables.Recognized()

			for _, id := range pixy.ProductIDs(pixy.FamilyFixedUVC) {
				Expect(table).To(ContainSubstring(usbID(id)))
			}
		})

		It("contains no controllable PIXY-family model", func() {
			table := devicetables.Recognized()

			for _, model := range registeredModels(pixy.FamilyPIXY) {
				Expect(table).NotTo(ContainSubstring(model))
			}
		})
	})

	Context("when rendering either table", func() {
		DescribeTable("pads every line with pipes behind a dashed separator row",
			func(table string) {
				lines := strings.Split(table, "\n")

				Expect(lines).NotTo(BeEmpty())
				Expect(lines[tableSeparatorLine]).To(MatchRegexp(`^[-| ]+$`))
				Expect(lines[tableSeparatorLine]).To(ContainSubstring("---"))

				for lineIndex, line := range lines {
					if lineIndex == tableSeparatorLine {
						continue
					}

					Expect(line).To(HavePrefix("|"))
					Expect(line).To(HaveSuffix("|"))
					Expect(
						strings.Count(line, "|"),
					).To(Equal(strings.Count(lines[tableHeaderLine], "|")))
				}
			},
			Entry("the controlled-device table", devicetables.Controlled()),
			Entry("the recognized-device table", devicetables.Recognized()),
		)
	})

	Context("when verifying coverage of the device registry", func() {
		It(
			"accepts the shipped tables because every registered model appears in exactly one row",
			func() {
				Expect(devicetables.VerifyCoverage()).To(Succeed())
			},
		)
	})

	Context("when extracting a section", func() {
		DescribeTable(
			"returns the body framed by one blank line after the start marker and none before the end marker",
			func(document string) {
				extracted, err := devicetables.ExtractSection(document, specSection)

				Expect(err).NotTo(HaveOccurred())
				Expect(extracted).To(Equal(framedBody(sectionBody)))
			},
			Entry(
				"from an HTML comment document",
				sectionDocument(markdownStart, markdownEnd, sectionBody),
			),
			Entry(
				"from an MDX expression comment document",
				sectionDocument(mdxStart, mdxEnd, sectionBody),
			),
		)

		It("returns an empty string without error for a section without body lines", func() {
			document := sectionDocument(markdownStart, markdownEnd, "")
			extracted, err := devicetables.ExtractSection(document, specSection)

			Expect(err).NotTo(HaveOccurred())
			Expect(extracted).To(BeEmpty())
		})

		DescribeTable(
			"rejects a document without one start marker line followed by one end marker line",
			func(document string) {
				extracted, extractErr := devicetables.ExtractSection(document, specSection)
				replaced, replaceErr := devicetables.ReplaceSection(
					document,
					specSection,
					replacementBody,
				)

				Expect(extractErr).To(MatchError(ContainSubstring(unpairedMarkersMessage)))
				Expect(extracted).To(BeEmpty())
				Expect(replaceErr).To(MatchError(ContainSubstring(unpairedMarkersMessage)))
				Expect(replaced).To(BeEmpty())
			},
			Entry("when the start marker is missing", markdownEnd+"\n"+outroLine+"\n"),
			Entry(
				"when the end marker is missing",
				introLine+"\n"+markdownStart+"\n\n"+sectionBody+"\n",
			),
			Entry(
				"when the end marker precedes the start marker",
				markdownEnd+"\n\n"+sectionBody+"\n\n"+markdownStart+"\n",
			),
		)

		It("rejects a document with a duplicated start marker", func() {
			document := markdownStart + "\n" + markdownStart + "\n" + markdownEnd
			_, err := devicetables.ExtractSection(document, specSection)

			Expect(err).To(MatchError(ContainSubstring(duplicatedMarkerMessage)))
		})
	})

	Context("when replacing a section", func() {
		It("keeps the marker lines and the text outside the section byte for byte", func() {
			document := sectionDocument(markdownStart, markdownEnd, sectionBody)
			replaced, err := devicetables.ReplaceSection(document, specSection, replacementBody)

			Expect(err).NotTo(HaveOccurred())
			Expect(replaced).To(HavePrefix(introLine + "\n" + markdownStart + "\n"))
			Expect(replaced).To(HaveSuffix("\n" + markdownEnd + "\n" + outroLine + "\n"))
		})

		It(
			"normalizes the blank lines around the body to one after the start marker and one before the end marker",
			func() {
				cramped := introLine + "\n" + markdownStart + "\n" + markdownEnd + "\n" + outroLine + "\n"
				replaced, err := devicetables.ReplaceSection(cramped, specSection, sectionBody)

				Expect(err).NotTo(HaveOccurred())
				Expect(replaced).To(Equal(sectionDocument(markdownStart, markdownEnd, sectionBody)))
			},
		)

		It("ignores blank lines surrounding the body", func() {
			document := sectionDocument(markdownStart, markdownEnd, replacementBody)

			clean, err := devicetables.ReplaceSection(document, specSection, sectionBody)
			Expect(err).NotTo(HaveOccurred())

			padded, err := devicetables.ReplaceSection(
				document,
				specSection,
				"\n\n"+sectionBody+"\n\n",
			)
			Expect(err).NotTo(HaveOccurred())

			Expect(padded).To(Equal(clean))
		})

		It("yields the same document when replacing again with the same body", func() {
			document := markersDocument(markdownStart, markdownEnd)
			replaced, err := devicetables.ReplaceSection(document, specSection, sectionBody)
			Expect(err).NotTo(HaveOccurred())

			again, err := devicetables.ReplaceSection(replaced, specSection, sectionBody)
			Expect(err).NotTo(HaveOccurred())

			Expect(again).To(Equal(replaced))
		})

		DescribeTable("re-extracts the replaced body exactly",
			func(document string) {
				replaced, err := devicetables.ReplaceSection(document, specSection, replacementBody)
				Expect(err).NotTo(HaveOccurred())

				extracted, err := devicetables.ExtractSection(replaced, specSection)
				Expect(err).NotTo(HaveOccurred())

				Expect(extracted).To(Equal(framedBody(replacementBody)))
			},
			Entry("in an HTML comment document", markersDocument(markdownStart, markdownEnd)),
			Entry("in an MDX expression comment document", markersDocument(mdxStart, mdxEnd)),
		)

		DescribeTable(
			"round-trips a generated table through a minimal document and stays stable",
			func(section string, table string) {
				start := devicetables.StartMarker(section)
				end := devicetables.EndMarker(section)

				replaced, err := devicetables.ReplaceSection(
					markersDocument(start, end),
					section,
					table,
				)
				Expect(err).NotTo(HaveOccurred())

				extracted, err := devicetables.ExtractSection(replaced, section)
				Expect(err).NotTo(HaveOccurred())
				Expect(extracted).To(Equal(framedBody(table)))

				stable, err := devicetables.ReplaceSection(replaced, section, table)
				Expect(err).NotTo(HaveOccurred())

				Expect(stable).To(Equal(replaced))
			},
			Entry(
				"for the controlled devices",
				devicetables.ControlledSection,
				devicetables.Controlled(),
			),
			Entry(
				"for the recognized devices",
				devicetables.RecognizedSection,
				devicetables.Recognized(),
			),
		)
	})
})

// registeredModels returns the distinct model names the device registry of
// family resolves to, skipping product IDs with an unknown profile.
func registeredModels(family pixy.Family) []string {
	productIDs := pixy.ProductIDs(family)
	models := make([]string, 0, len(productIDs))
	known := map[pixy.Model]bool{}

	for _, id := range productIDs {
		profile, ok := pixy.ResolveProductID(id, nil)
		if !ok || known[profile.Model] {
			continue
		}

		known[profile.Model] = true
		models = append(models, string(profile.Model))
	}

	return models
}

// expectedDisplays returns the Device cell the controlled table shows per
// model, which prefixes every model name with the vendor name.
func expectedDisplays() []string {
	models := registeredModels(pixy.FamilyPIXY)
	displays := make([]string, 0, len(models))

	for _, model := range models {
		displays = append(displays, "EMEET "+model)
	}

	return displays
}

// usbID renders the vendor-prefixed lowercase hexadecimal USB ID a table cell
// shows for id, for example 328f:00c0.
func usbID(id pixy.USBProductID) string {
	return fmt.Sprintf("328f:%04x", int64(id))
}

// mdxMarker renders the MDX expression comment form of an HTML comment marker.
func mdxMarker(htmlMarker string) string {
	token := strings.TrimSpace(
		strings.TrimSuffix(strings.TrimPrefix(htmlMarker, htmlCommentOpen), htmlCommentClose),
	)

	return mdxCommentOpen + token + mdxCommentClose
}

// sectionDocument wraps body between the two marker lines with text before
// and after the generated section.
func sectionDocument(startLine, endLine, body string) string {
	return introLine + "\n" + startLine + "\n\n" + body + "\n\n" + endLine + "\n" + outroLine + "\n"
}

// markersDocument is the minimal document holding only the two marker lines.
func markersDocument(startLine, endLine string) string {
	return startLine + "\n" + endLine
}

// framedBody renders body the way ExtractSection frames a non-empty section.
func framedBody(body string) string {
	return "\n\n" + body + "\n"
}

// pipeTableCells splits a rendered pipe-table line into its trimmed cells.
func pipeTableCells(line string) []string {
	parts := strings.Split(strings.Trim(line, "|"), "|")
	cells := make([]string, 0, len(parts))

	for _, cell := range parts {
		cells = append(cells, strings.TrimSpace(cell))
	}

	return cells
}

// pipeTableBody returns the rows of a rendered pipe table below the separator.
func pipeTableBody(table string) []string {
	return strings.Split(table, "\n")[tableFirstRowLine:]
}

// displayCells returns the Device cells of the given pipe-table rows.
func displayCells(rows []string) []string {
	displays := make([]string, 0, len(rows))

	for _, tableRow := range rows {
		displays = append(displays, pipeTableCells(tableRow)[controlledDisplayColumn])
	}

	return displays
}
