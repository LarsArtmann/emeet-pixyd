//go:build linux

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
)

// corpusHeader is the first line of every "go test fuzz v1" corpus file.
const corpusHeader = "go test fuzz v1"

// ueventCorpusDir is the corpus directory of the FuzzParseUevent target.
const ueventCorpusDir = "testdata/fuzz/FuzzParseUevent"

// ueventCorpusValueCount is the number of arguments FuzzParseUevent consumes
// from one corpus entry (data, prefix, sep, vendorIdx, productIdx).
const ueventCorpusValueCount = 5

// ueventCorpusEntry is one decoded FuzzParseUevent corpus file.
type ueventCorpusEntry struct {
	data       string
	prefix     string
	sep        string
	vendorIdx  int
	productIdx int
}

// readCorpusValueLines reads one corpus file and returns its value lines
// (everything after the header). It fails in tb, naming the file, when the
// file is not a well-formed corpus entry.
func readCorpusValueLines(tb testing.TB, path string) []string {
	tb.Helper()

	raw, readErr := os.ReadFile(path)
	if readErr != nil {
		tb.Fatalf("read corpus entry %s: %v", path, readErr)
	}

	content := string(raw)
	if !strings.HasPrefix(content, corpusHeader+"\n") {
		tb.Fatalf("corpus entry %s does not start with %q", path, corpusHeader)
	}

	valueLines := strings.Split(strings.TrimSuffix(content, "\n"), "\n")[1:]
	if len(valueLines) == 0 {
		tb.Fatalf("corpus entry %s carries no values", path)
	}

	return valueLines
}

// corpusString decodes one string("...") value line.
func corpusString(tb testing.TB, path, line string) string {
	tb.Helper()

	quoted, ok := strings.CutPrefix(line, "string(")
	if !ok || !strings.HasSuffix(quoted, ")") {
		tb.Fatalf("corpus entry %s carries non-string value line %q", path, line)
	}

	unquoted, unquoteErr := strconv.Unquote(strings.TrimSuffix(quoted, ")"))
	if unquoteErr != nil {
		tb.Fatalf("corpus entry %s carries unparseable string value %q: %v", path, line, unquoteErr)
	}

	return unquoted
}

// corpusInt decodes one int(...) value line.
func corpusInt(tb testing.TB, path, line string) int {
	tb.Helper()

	literal, ok := strings.CutPrefix(line, "int(")
	if !ok || !strings.HasSuffix(literal, ")") {
		tb.Fatalf("corpus entry %s carries non-int value line %q", path, line)
	}

	value, atoiErr := strconv.Atoi(strings.TrimSuffix(literal, ")"))
	if atoiErr != nil {
		tb.Fatalf("corpus entry %s carries unparseable int value %q: %v", path, line, atoiErr)
	}

	return value
}

// readUeventCorpus decodes every corpus file under ueventCorpusDir, checking
// the value count FuzzParseUevent consumes and failing, naming the file, on
// any malformed entry. It skips when the directory is absent or empty: the
// fuzz corpus is gitignored, so a fresh CI checkout carries none of the files.
func readUeventCorpus(tb testing.TB) map[string]ueventCorpusEntry {
	tb.Helper()

	dirEntries, readErr := os.ReadDir(ueventCorpusDir)
	if readErr != nil {
		if os.IsNotExist(readErr) {
			tb.Skipf("no fuzz corpus directory %s (the fuzz corpus is gitignored)", ueventCorpusDir)
		}

		tb.Fatalf("read fuzz corpus directory %s: %v", ueventCorpusDir, readErr)
	}

	entries := make(map[string]ueventCorpusEntry, len(dirEntries))

	for _, dirEntry := range dirEntries {
		if !dirEntry.Type().IsRegular() {
			continue
		}

		path := filepath.Join(ueventCorpusDir, dirEntry.Name())

		valueLines := readCorpusValueLines(tb, path)
		if len(valueLines) != ueventCorpusValueCount {
			tb.Errorf("corpus entry %s carries %d value lines, FuzzParseUevent consumes %d",
				path, len(valueLines), ueventCorpusValueCount)

			continue
		}

		entries[dirEntry.Name()] = ueventCorpusEntry{
			data:       corpusString(tb, path, valueLines[0]),
			prefix:     corpusString(tb, path, valueLines[1]),
			sep:        corpusString(tb, path, valueLines[2]),
			vendorIdx:  corpusInt(tb, path, valueLines[3]),
			productIdx: corpusInt(tb, path, valueLines[4]),
		}
	}

	if len(entries) == 0 {
		tb.Skipf("no fuzz corpus entries in %s (the fuzz corpus is gitignored)", ueventCorpusDir)
	}

	return entries
}

// ueventDataCarriesLine reports whether data holds line as a complete
// newline-separated line, the shape pixyModelFromUevent actually scans.
func ueventDataCarriesLine(data, line string) bool {
	for candidate := range strings.SplitSeq(data, "\n") {
		if candidate == line {
			return true
		}
	}

	return false
}

// assertUeventCorpusAction checks that parseUevent reports the action the
// fixture carries, either as an ACTION= pair or as the netlink header.
func assertUeventCorpusAction(tb testing.TB, fixture, data string, parsed uevent) {
	tb.Helper()

	wantAction := ""

	if strings.Contains(data, "ACTION=add") || strings.HasPrefix(data, "add@") {
		wantAction = ueventAdd
	}

	if strings.Contains(data, "ACTION=remove") || strings.HasPrefix(data, "remove@") {
		wantAction = ueventRemove
	}

	if wantAction == "" || parsed.Action == wantAction {
		return
	}

	tb.Errorf("corpus entry %s: parseUevent().Action = %q, want %q", fixture, parsed.Action, wantAction)
}

// assertUeventCorpusShape checks that parseUevent reports the subsystem and
// devpath the fixture carries.
func assertUeventCorpusShape(tb testing.TB, fixture, data string, parsed uevent) {
	tb.Helper()

	wantSubsys := ""

	if strings.Contains(data, "SUBSYSTEM=video4linux") {
		wantSubsys = "video4linux"
	}

	if strings.Contains(data, "SUBSYSTEM=hidraw") {
		wantSubsys = "hidraw"
	}

	if wantSubsys != "" && parsed.Subsys != wantSubsys {
		tb.Errorf("corpus entry %s: parseUevent().Subsys = %q, want %q", fixture, parsed.Subsys, wantSubsys)
	}

	if strings.Contains(data, "DEVPATH=") && parsed.DevPath == "" {
		tb.Errorf("corpus entry %s: parseUevent() left DEVPATH empty", fixture)
	}
}

// assertUeventCorpusProductLine checks that a fixture carrying a PIXY product
// line in the shape the scanners read resolves to exactly the model its
// product ID is registered under.
func assertUeventCorpusProductLine(
	tb testing.TB,
	fixture string,
	entry ueventCorpusEntry,
	prefix, line string,
	model pixy.Model,
	isPixy bool,
	profile pixy.DeviceProfile,
) {
	tb.Helper()

	if !ueventDataCarriesLine(entry.data, line) || entry.prefix != prefix {
		return
	}

	if !isPixy || model != profile.Model {
		tb.Errorf("corpus entry %s: carries %q but pixyModelFromUevent = (%q, %t), want (%q, true)",
			fixture, line, model, isPixy, profile.Model)
	}
}

// assertUeventCorpusModel checks the pixyModelFromUevent result of one corpus
// entry against the PIXY registry.
func assertUeventCorpusModel(
	tb testing.TB,
	fixture string,
	entry ueventCorpusEntry,
	model pixy.Model,
	isPixy bool,
) {
	tb.Helper()

	if !isPixy && model != "" {
		tb.Errorf("corpus entry %s: model %q reported with isPixy=false", fixture, model)
	}

	if isPixy && !knownPixyRegistryModel(model) {
		tb.Errorf("corpus entry %s: isPixy=true with unregistered model %q", fixture, model)
	}

	for _, productID := range pixy.ProductIDs(pixy.FamilyPIXY) {
		profile, known := pixy.ResolveProductID(productID, nil)
		if !known || profile.Family != pixy.FamilyPIXY {
			tb.Fatalf("PID 0x%04x from pixy.ProductIDs(pixy.FamilyPIXY) resolves no PIXY-family profile", productID)
		}

		assertUeventCorpusProductLine(tb, fixture, entry, "PRODUCT=",
			fmt.Sprintf("PRODUCT=328f/%04x/100", uint16(productID)), model, isPixy, profile)
		assertUeventCorpusProductLine(tb, fixture, entry, "HID_ID=",
			fmt.Sprintf("HID_ID=0003:0000328F:%08X", uint16(productID)), model, isPixy, profile)
	}
}

// assertUeventEntry runs the seed assertions over one decoded entry: the
// action and subsystem it carries must parse, and a PIXY line in the entry's
// scan shape must resolve to its registered model.
func assertUeventEntry(tb testing.TB, fixture string, entry ueventCorpusEntry) {
	tb.Helper()

	parsed := parseUevent(entry.data)

	assertUeventCorpusAction(tb, fixture, entry.data, parsed)
	assertUeventCorpusShape(tb, fixture, entry.data, parsed)

	model, isPixy := pixyModelFromUevent(
		[]byte(entry.data), entry.prefix, entry.sep, entry.vendorIdx, entry.productIdx, nil,
	)

	assertUeventCorpusModel(tb, fixture, entry, model, isPixy)
}

// TestFuzzParseUeventCorpusParses feeds every corpus file of FuzzParseUevent
// and every tracked in-code scenario seed through the entry points the fuzz
// target uses (parseUevent, then pixyModelFromUevent in the shape the entry
// carries). PIXY-shaped entries must still resolve their registered model and
// every well-formed uevent must parse to the action and subsystem it carries,
// so a stale or malformed entry fails here naming the offending file instead
// of only during a fuzzing run.
func TestFuzzParseUeventCorpusParses(t *testing.T) {
	t.Parallel()

	for fixture, entry := range readUeventCorpus(t) {
		t.Run(fixture, func(t *testing.T) {
			t.Parallel()

			assertUeventEntry(t, fixture, entry)
		})
	}

	for _, scenario := range ueventScenarios() {
		t.Run(scenario.name, func(t *testing.T) {
			t.Parallel()

			assertUeventEntry(t, scenario.name, ueventCorpusEntry{
				data:       scenario.data,
				prefix:     scenario.prefix,
				sep:        scenario.sep,
				vendorIdx:  scenario.vendorIdx,
				productIdx: scenario.productIdx,
			})
		})
	}
}

// checkFuzzCorpusArity asserts every corpus file of target carries exactly
// wantValues value lines, the number of arguments its fuzz function parses
// from the file: a file with fewer or more lines silently drops or shifts
// values at seed-corpus load time. It skips when the target has no corpus
// directory yet, so the pin activates with the first fixture or crasher.
func checkFuzzCorpusArity(tb testing.TB, target string, wantValues int) {
	tb.Helper()

	dirEntries, readErr := os.ReadDir(filepath.Join("testdata", "fuzz", target))
	if readErr != nil {
		if os.IsNotExist(readErr) {
			tb.Skipf("no fuzz corpus directory for %s yet (the fuzz corpus is gitignored)", target)
		}

		tb.Fatalf("read fuzz corpus directory for %s: %v", target, readErr)
	}

	for _, dirEntry := range dirEntries {
		if !dirEntry.Type().IsRegular() {
			continue
		}

		path := filepath.Join("testdata", "fuzz", target, dirEntry.Name())

		if valueLines := readCorpusValueLines(tb, path); len(valueLines) != wantValues {
			tb.Errorf("corpus entry %s carries %d value lines, %s consumes %d",
				path, len(valueLines), target, wantValues)
		}
	}
}

// TestFuzzCorpusArityReadSignals pins that every corpus file of
// FuzzReadSignals carries exactly the two values its fuzz function parses
// (body, method).
func TestFuzzCorpusArityReadSignals(t *testing.T) {
	t.Parallel()

	checkFuzzCorpusArity(t, "FuzzReadSignals", 2)
}

// TestFuzzCorpusArityHandleConfigAndCommit pins that every corpus file of
// FuzzHandleConfigAndCommit carries exactly the one value its fuzz function
// parses (data).
func TestFuzzCorpusArityHandleConfigAndCommit(t *testing.T) {
	t.Parallel()

	checkFuzzCorpusArity(t, "FuzzHandleConfigAndCommit", 1)
}

// TestFuzzCorpusArityParseHIDResponse pins that every corpus file of
// FuzzParseHIDResponse carries exactly the one value its fuzz function parses
// (data).
func TestFuzzCorpusArityParseHIDResponse(t *testing.T) {
	t.Parallel()

	checkFuzzCorpusArity(t, "FuzzParseHIDResponse", 1)
}

// TestFuzzCorpusArityParsePTZValue pins that every corpus file of
// FuzzParsePTZValue carries exactly the one value its fuzz function parses
// (input).
func TestFuzzCorpusArityParsePTZValue(t *testing.T) {
	t.Parallel()

	checkFuzzCorpusArity(t, "FuzzParsePTZValue", 1)
}
