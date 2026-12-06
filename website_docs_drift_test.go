package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// axisCommands are accepted by the command router through ptz.go.
var axisCommands = []string{
	"pan",
	"tilt",
	"zoom",
}

const (
	goModPath             = "go.mod"
	installationDocPath   = "website/src/content/docs/getting-started/installation.mdx"
	cliReferenceDocPath   = "website/src/content/docs/guides/cli-reference.mdx"
	commandsSourcePath    = "commands.go"
	goDirectivePrefix     = "go "
	commandConstantPrefix = "cmd"
	goVersionParts        = 2 // major and minor
	documentLiteralCount  = 2 // one value per listed name
	minorPart             = 1 // index of the minor version
)

// documentedBinaries are the binary names the CLI reference may use.
var documentedBinaries = []string{
	"emeet-pixyd",
	"emeet-pixy",
}

// nonLiteralCommands lists command constants whose value is not a plain
// string literal, so they cannot be read from the source by parsing.
var nonLiteralCommands = []string{
	cmdPrivacy,
}

func TestWebsiteDocs_GoVersionMatchesGoMod(t *testing.T) {
	t.Parallel()

	want := goModMinorVersion(t, goModPath)
	doc := readRegistryFile(t, installationDocPath)

	if !strings.Contains(doc, "Go "+want) {
		t.Errorf("%s does not mention the Go version required by %s: want %q in the docs, got no match",
			installationDocPath, goModPath, "Go "+want)
	}
}

func TestWebsiteDocs_CLIReferenceListsEveryCommand(t *testing.T) {
	t.Parallel()

	words := append(commandWords(t, commandsSourcePath), axisCommands...)
	requireDocumented(t, cliReferenceDocPath, words)
}

func goModMinorVersion(t *testing.T, path string) string {
	t.Helper()

	for line := range strings.Lines(readRegistryFile(t, path)) {
		if !strings.HasPrefix(line, goDirectivePrefix) {
			continue
		}

		version := strings.TrimSpace(strings.TrimPrefix(line, goDirectivePrefix))

		parts := strings.SplitN(version, ".", goVersionParts)
		if len(parts) < goVersionParts {
			t.Fatalf("%s: go directive %q has no minor version", path, version)
		}

		return parts[0] + "." + strings.SplitN(parts[1], ".", 2)[0]
	}

	t.Fatalf("%s: no %q directive found", path, goDirectivePrefix)

	return ""
}

func commandWords(t *testing.T, path string) []string {
	t.Helper()

	file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
	if err != nil {
		t.Fatalf("%s: parse: %v", path, err)
	}

	words := slices.Clone(nonLiteralCommands)

	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.CONST {
			continue
		}

		for _, spec := range gen.Specs {
			words = appendLiteralCommands(words, spec.(*ast.ValueSpec))
		}
	}

	return words
}

// appendLiteralCommands appends the unquoted value of every cmd* constant
// that is a plain string literal.
func appendLiteralCommands(words []string, spec *ast.ValueSpec) []string {
	for i, name := range spec.Names {
		if !strings.HasPrefix(name.Name, commandConstantPrefix) || i >= len(spec.Values) {
			continue
		}

		literal, ok := spec.Values[i].(*ast.BasicLit)
		if !ok || literal.Kind != token.STRING {
			continue
		}

		unquoted, err := strconv.Unquote(literal.Value)
		if err != nil {
			continue
		}

		words = append(words, unquoted)
	}

	return words
}

func requireDocumented(t *testing.T, path string, words []string) {
	t.Helper()

	doc := readRegistryFile(t, path)

	var missing []string

	for _, word := range words {
		if !isDocumentedCommand(doc, word) {
			missing = append(missing, word)
		}
	}

	if len(missing) > 0 {
		t.Errorf("%s does not document the command(s) %s as <%s>; edit %s and add them",
			path, strings.Join(missing, ", "), strings.Join(documentedBinaries, "> or <"), path)
	}
}

func isDocumentedCommand(doc, word string) bool {
	for _, binary := range documentedBinaries {
		if lineDocumentsCommand(doc, binary+" "+word) {
			return true
		}
	}

	return false
}

func lineDocumentsCommand(doc, phrase string) bool {
	for line := range strings.Lines(doc) {
		start := 0

		for {
			i := strings.Index(line[start:], phrase)
			if i < 0 {
				break
			}

			end := start + i + len(phrase)
			if end == len(line) || !isWordByte(line[end]) {
				return true
			}

			start += i + 1
		}
	}

	return false
}

func isWordByte(b byte) bool {
	return b == '_' || (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9')
}
