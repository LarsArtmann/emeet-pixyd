// Package devicetables renders the device tables of the documentation from
// the USB product ID registry and manages the markers that surround them.
package devicetables

//go:generate go run ../../device_tables_gen.go -readme ../../README.md -docs ../../website/src/content/docs/getting-started/supported-devices.mdx

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	errorfamily "github.com/larsartmann/go-error-family"
)

// MarkerPrefix opens every generated-section marker comment.
const MarkerPrefix = "<!-- emeet-pixyd:"

// MarkerSuffix closes every generated-section marker comment.
const MarkerSuffix = "-->"

// commentPrefix is the part of MarkerPrefix that belongs to the HTML comment
// syntax rather than to the marker token.
const commentPrefix = "<!-- "

// startTokenSuffix ends the token that opens a generated section.
const startTokenSuffix = ":start "

// endTokenSuffix ends the token that closes a generated section.
const endTokenSuffix = ":end "

// ControlledSection names the generated section that lists controlled devices.
const ControlledSection = "controlled-devices"

// RecognizedSection names the generated section that lists recognized devices.
const RecognizedSection = "recognized-devices"

// row is one line of a device table. status is the first cell of the
// controlled table; in the recognized table it is the fixed USB ID cell of a
// row that collects no models.
type row struct {
	status  string
	display string
	models  []pixy.Model
}

// markerToken returns the token that identifies a marker of section name, the
// start marker with startTokenSuffix and the end marker with endTokenSuffix.
// A marker is any line containing the token, whatever comment syntax
// surrounds it.
func markerToken(name, suffix string) string {
	return strings.TrimPrefix(MarkerPrefix, commentPrefix) + name + suffix
}

// StartMarker returns the HTML comment that opens the generated section name.
// A marker is any line containing the token emeet-pixyd:<name>:start; this
// function returns the HTML comment form used in Markdown files, MDX files
// write the same token inside {/* ... */}.
func StartMarker(name string) string {
	return MarkerPrefix + name + startTokenSuffix + MarkerSuffix
}

// EndMarker returns the HTML comment that closes the generated section name.
// A marker is any line containing the token emeet-pixyd:<name>:end; this
// function returns the HTML comment form used in Markdown files, MDX files
// write the same token inside {/* ... */}.
func EndMarker(name string) string {
	return MarkerPrefix + name + endTokenSuffix + MarkerSuffix
}

// Controlled renders the Markdown table of the controlled PIXY-family devices.
func Controlled() string {
	return render([]string{"Status", "Device", "USB ID"}, controlledRows())
}

// controlledRows returns the rows of the controlled-device table.
func controlledRows() []row {
	return []row{
		{
			status:  "**Full support**: tracking, privacy, audio, PTZ, presets, battery",
			display: "EMEET " + string(pixy.ModelOriginal),
			models:  []pixy.Model{pixy.ModelOriginal},
		},
		{
			status:  "**Full support**: same protocol as the original PIXY",
			display: "EMEET " + string(pixy.Model2K),
			models:  []pixy.Model{pixy.Model2K},
		},
		{
			status:  "**Experimental**: same protocol class as the PIXY (official EMEET STUDIO device matrix); PID from #26, not hardware-verified",
			display: "EMEET " + string(pixy.ModelPikoDual),
			models:  []pixy.Model{pixy.ModelPikoDual},
		},
	}
}

// Recognized renders the Markdown table of the recognized, not controlled
// devices.
func Recognized() string {
	return render([]string{"Device", "USB ID"}, recognizedRows())
}

// recognizedRows returns the rows of the recognized-device table.
func recognizedRows() []row {
	return []row{
		{status: "", display: "EMEET C960<br />EMEET C960 2K", models: []pixy.Model{pixy.ModelC960, "EMEET C960 2K"}},
		{status: "", display: "EMEET C950<br />EMEET C970", models: []pixy.Model{pixy.ModelC950, "EMEET C970"}},
		{status: "", display: "EMEET S600L", models: []pixy.Model{"EMEET S600L"}},
		{status: "", display: "EMEET C960 4K", models: []pixy.Model{"EMEET C960 4K"}},
		{status: "", display: "EMEET C960 AF", models: []pixy.Model{"EMEET C960 AF"}},
		{status: "", display: "EMEET C950 4K", models: []pixy.Model{"EMEET C950 4K"}},
		{status: "", display: "EMEET C965", models: []pixy.Model{"EMEET C965"}},
		{status: "", display: "EMEET C970L", models: []pixy.Model{"EMEET C970L"}},
		{status: "", display: "EMEET S800", models: []pixy.Model{"EMEET S800"}},
		{status: "", display: "EMEET Nova", models: []pixy.Model{"EMEET Nova"}},
		{status: "", display: "EMEET Nova 4K", models: []pixy.Model{"EMEET Nova 4K"}},
		{status: "", display: string(pixy.ModelC60E4K), models: []pixy.Model{pixy.ModelC60E4K}},
		{status: "", display: string(pixy.ModelC980Pro), models: []pixy.Model{pixy.ModelC980Pro}},
		{status: "", display: string(pixy.ModelS600), models: []pixy.Model{pixy.ModelS600}},
		{
			display: "Other EMEET devices",
			models:  nil,
			status:  "`328f:*`: **detected**, logged as \"unknown EMEET device\" with the product ID and next steps",
		},
	}
}

// VerifyCoverage returns nil when every model of both registries appears in
// exactly one row, otherwise a Rejection error naming the offending models.
func VerifyCoverage() error {
	counts := map[pixy.Model]int{}

	for _, r := range slices.Concat(controlledRows(), recognizedRows()) {
		for _, m := range r.models {
			counts[m]++
		}
	}

	var bad []string

	for _, family := range registries() {
		for _, id := range pixy.ProductIDs(family) {
			profile, _ := pixy.ResolveProductID(id, nil)
			if counts[profile.Model] == 1 || slices.Contains(bad, string(profile.Model)) {
				continue
			}

			bad = append(bad, string(profile.Model))
		}
	}

	slices.Sort(bad)

	if len(bad) == 0 {
		return nil
	}

	return errorfamily.NewRejection("devicetables.model_uncovered",
		"models not covered by exactly one device table row: "+strings.Join(bad, ", "))
}

// ExtractSection returns the text between the markers of section name: a
// marker is any line containing the token emeet-pixyd:<name>:start or
// emeet-pixyd:<name>:end, as an HTML comment in Markdown or inside
// {/* ... */} in MDX. The result is everything after the start marker line up
// to the end marker line, with exactly one blank line after the start marker
// and no trailing whitespace before the end marker. For a generated section
// it equals "\n\n" plus the rendering plus "\n".
func ExtractSection(document, name string) (string, error) {
	lines := splitLines(document)

	start, end, err := findSection(lines, name)
	if err != nil {
		return "", err
	}

	inner := lines[start+1 : end]
	for len(inner) > 0 && strings.TrimSpace(inner[0]) == "" {
		inner = inner[1:]
	}

	for len(inner) > 0 && strings.TrimSpace(inner[len(inner)-1]) == "" {
		inner = inner[:len(inner)-1]
	}

	if len(inner) == 0 {
		return "", nil
	}

	return "\n\n" + strings.Join(inner, "\n") + "\n", nil
}

// ReplaceSection returns document with the text between the markers of
// section name replaced by body. A marker is any line containing the token
// emeet-pixyd:<name>:start or emeet-pixyd:<name>:end, as an HTML comment in
// Markdown or inside {/* ... */} in MDX; the marker lines are kept as they
// are. The result keeps exactly one blank line after the start marker line
// and one blank line before the end marker line. Surrounding blank lines of
// body are ignored, so a rendering and an ExtractSection result both
// round-trip.
func ReplaceSection(document, name, body string) (string, error) {
	lines := splitLines(document)

	start, end, err := findSection(lines, name)
	if err != nil {
		return "", err
	}

	replacement := []string{lines[start], ""}
	if trimmed := strings.Trim(body, "\n"); trimmed != "" {
		replacement = append(replacement, strings.Split(trimmed, "\n")...)
		replacement = append(replacement, "")
	}

	replacement = append(replacement, lines[end])

	result := slices.Concat(lines[:start], replacement, lines[end+1:])

	out := strings.Join(result, "\n")
	if strings.HasSuffix(document, "\n") {
		out += "\n"
	}

	return out, nil
}

// registries returns the device families whose product IDs the tables render.
func registries() []pixy.Family {
	return []pixy.Family{pixy.FamilyPIXY, pixy.FamilyFixedUVC}
}

// splitLines splits document into lines, dropping the final empty element
// produced by a trailing newline.
func splitLines(document string) []string {
	lines := strings.Split(document, "\n")
	if len(lines) > 1 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}

	return lines
}

// findSection returns the indexes of the start and end marker lines of
// section name, rejecting missing or duplicated markers. The start marker is
// the line containing the section's start token, the end marker is the line
// containing the section's end token.
func findSection(lines []string, name string) (int, int, error) {
	startToken, endToken := markerToken(name, startTokenSuffix), markerToken(name, endTokenSuffix)
	start, end := -1, -1

	for i, line := range lines {
		switch {
		case strings.Contains(line, startToken):
			if start != -1 {
				return 0, 0, errorfamily.NewRejection("devicetables.marker_duplicate",
					"start marker of section "+name+" appears more than once")
			}

			start = i
		case strings.Contains(line, endToken):
			if end != -1 {
				return 0, 0, errorfamily.NewRejection("devicetables.marker_duplicate",
					"end marker of section "+name+" appears more than once")
			}

			end = i
		}
	}

	if start == -1 || end == -1 || end < start {
		return 0, 0, errorfamily.NewRejection("devicetables.marker_missing",
			"section "+name+" needs one start marker line followed by one end marker line")
	}

	return start, end, nil
}

// controlledTableColumns is the number of columns of the controlled-device
// table, the only table whose rows lead with a status cell.
const controlledTableColumns = 3

// render returns header followed by rows as a pipe-padded Markdown table
// without a trailing newline. Every row has the same number of cells as
// header; a row with a status leads with it.
func render(header []string, rows []row) string {
	table := make([][]string, 0, len(rows)+2)
	table = append(table, header)

	separator := make([]string, len(header))
	for i := range separator {
		separator[i] = "---"
	}

	table = append(table, separator)

	for _, r := range rows {
		ids := idsFor(r.models)
		if r.models == nil {
			ids = r.status
		}

		if len(header) == controlledTableColumns {
			table = append(table, []string{r.status, r.display, ids})

			continue
		}

		table = append(table, []string{r.display, ids})
	}

	widths := make([]int, len(header))

	for _, cells := range table {
		for i, c := range cells {
			widths[i] = max(widths[i], len(c))
		}
	}

	var b strings.Builder
	for _, cells := range table {
		b.WriteString("|")

		for i, c := range cells {
			b.WriteString(" " + c + strings.Repeat(" ", widths[i]-len(c)) + " |")
		}

		b.WriteString("\n")
	}

	return strings.TrimSuffix(b.String(), "\n")
}

// scriptHeader are the lines IDsScript writes before the product ID entries.
var scriptHeader = []string{
	"// Generated by device_tables_gen.go; run go generate ./internal/devicetables. Do not edit.",
	"",
	"window.emeetDeviceIds = {",
}

// IDsScript returns the complete content of the generated file
// website/public/js/device-ids.js, which device_tables_gen.go writes when
// `go generate ./internal/devicetables` runs. The script assigns to
// window.emeetDeviceIds an object with one entry per registered USB product ID
// of both families, keyed by "<vendor>:<id>" such as "328f:00c0" in ascending
// numeric order and holding the model and the family ("pixy" or "fixed-uvc")
// of that ID.
func IDsScript() string {
	type entry struct {
		id     pixy.USBProductID
		model  string
		family string
	}

	var entries []entry

	for _, family := range registries() {
		for _, id := range pixy.ProductIDs(family) {
			profile, _ := pixy.ResolveProductID(id, nil)
			entries = append(entries, entry{id: id, model: string(profile.Model), family: string(profile.Family)})
		}
	}

	slices.SortFunc(entries, func(a, b entry) int { return int(a.id) - int(b.id) })

	lines := make([]string, 0, len(entries)+len(scriptHeader)+1)
	lines = append(lines, scriptHeader...)

	for _, e := range entries {
		lines = append(lines, fmt.Sprintf(`  %s: { "model": %s, "family": %s },`,
			jsString(productID(e.id)), jsString(e.model), jsString(e.family)))
	}

	lines = append(lines, "};")

	return strings.Join(lines, "\n") + "\n"
}

// jsString returns s as a JSON string literal.
func jsString(s string) string {
	var b strings.Builder

	b.WriteByte('"')

	for _, r := range s {
		switch {
		case r == '"' || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r < utf8.RuneSelf && unicode.IsControl(r):
			fmt.Fprintf(&b, `\u%04x`, r)
		default:
			b.WriteRune(r)
		}
	}

	b.WriteByte('"')

	return b.String()
}

// productID returns id as the vendor-prefixed lowercase hexadecimal USB ID the
// tables show, for example 328f:00c0.
func productID(id pixy.USBProductID) string {
	return fmt.Sprintf("328f:%04x", int64(id))
}

// idsFor returns the backticked, ascending, slash-separated product IDs of
// the models, or an empty string when no registered ID belongs to them.
func idsFor(models []pixy.Model) string {
	var ids []string

	for _, family := range registries() {
		for _, id := range pixy.ProductIDs(family) {
			profile, _ := pixy.ResolveProductID(id, nil)
			if slices.Contains(models, profile.Model) {
				ids = append(ids, "`"+productID(id)+"`")
			}
		}
	}

	return strings.Join(ids, " / ")
}
