//go:build linux

package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"
)

// TestTestFilesNeverWriteGlobalFuncSeams pins the fix for the 2026-12-28 CI
// data race: the package-level `var hidrawOpen = os.OpenFile` seam was
// WRITTEN by parallel Ginkgo spec helpers (save/restore around each spec)
// while production code and other parallel tests READ it, and a parallel test
// could even be handed another spec's fake opener. The hidraw opener is
// per-daemon state now (Daemon.hidrawOpenFn, injected via withHIDRawOpener).
// This pin fails when any _test.go file of the root package assigns to a
// package-level variable that a non-test file declares with a function type
// (the seam shape), so the global-seam pattern cannot return in a disguise.
func TestTestFilesNeverWriteGlobalFuncSeams(t *testing.T) {
	t.Parallel()

	files := parseRootPackageFiles(t)
	seamVars := collectSeamVars(files, collectFuncTypeNames(files))

	var offenders []string

	for _, parsed := range files {
		if parsed.isTest {
			offenders = append(offenders, findSeamAssignments(parsed, seamVars)...)
		}
	}

	if len(offenders) > 0 {
		t.Fatalf(
			"%d test-file assignments to package-level function-type globals "+
				"(the seam shape behind the 2026-12-28 hidrawOpen data race); "+
				"the opener is per-daemon state (Daemon.hidrawOpenFn / withHIDRawOpener):\n%s",
			len(offenders),
			strings.Join(offenders, "\n"),
		)
	}
}

type parsedRootFile struct {
	name   string
	isTest bool
	fset   *token.FileSet
	file   *ast.File
}

// parseRootPackageFiles parses every .go file of the flat root package.
func parseRootPackageFiles(t *testing.T) []parsedRootFile {
	t.Helper()

	entries, readErr := os.ReadDir(".")
	if readErr != nil {
		t.Fatalf("reading the package directory failed: %v", readErr)
	}

	var files []parsedRootFile

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") {
			continue
		}

		fset := token.NewFileSet()

		file, parseErr := parser.ParseFile(fset, entry.Name(), nil, 0)
		if parseErr != nil {
			t.Fatalf("parsing %s failed: %v", entry.Name(), parseErr)
		}

		files = append(files, parsedRootFile{
			name:   entry.Name(),
			isTest: strings.HasSuffix(entry.Name(), "_test.go"),
			fset:   fset,
			file:   file,
		})
	}

	return files
}

// collectFuncTypeNames gathers the names of the function types declared by
// non-test files, so a var typed with one (`var opener hidrawOpenFunc`) is
// recognized as seam-shaped.
func collectFuncTypeNames(files []parsedRootFile) map[string]bool {
	funcTypeNames := make(map[string]bool)

	for _, parsed := range files {
		if parsed.isTest {
			continue
		}

		for _, decl := range parsed.file.Decls {
			genDecl, ok := decl.(*ast.GenDecl)
			if !ok || genDecl.Tok != token.TYPE {
				continue
			}

			for _, spec := range genDecl.Specs {
				typeSpec, ok := spec.(*ast.TypeSpec)
				if !ok {
					continue
				}

				if _, isFunc := unwrapParen(typeSpec.Type).(*ast.FuncType); isFunc {
					funcTypeNames[typeSpec.Name.Name] = true
				}
			}
		}
	}

	return funcTypeNames
}

// collectSeamVars gathers the package-level vars of non-test files whose type
// is a function type (the seam shape): an explicit FuncType, a named
// in-package func type, a function-literal initializer, or a bare function
// reference such as the deleted `var hidrawOpen = os.OpenFile`.
func collectSeamVars(files []parsedRootFile, funcTypeNames map[string]bool) map[string]string {
	seamVars := make(map[string]string)

	for _, parsed := range files {
		if parsed.isTest {
			continue
		}

		collectFileSeamVars(parsed.file, parsed.name, funcTypeNames, seamVars)
	}

	return seamVars
}

// collectFileSeamVars adds the seam-shaped package vars of one non-test file.
func collectFileSeamVars(
	file *ast.File,
	declFile string,
	funcTypeNames map[string]bool,
	seamVars map[string]string,
) {
	for _, decl := range file.Decls {
		genDecl, ok := decl.(*ast.GenDecl)
		if !ok || genDecl.Tok != token.VAR {
			continue
		}

		for _, spec := range genDecl.Specs {
			collectSpecSeamVars(spec, declFile, funcTypeNames, seamVars)
		}
	}
}

func collectSpecSeamVars(
	spec ast.Spec,
	declFile string,
	funcTypeNames map[string]bool,
	seamVars map[string]string,
) {
	valueSpec, ok := spec.(*ast.ValueSpec)
	if !ok {
		return
	}

	for _, name := range valueSpec.Names {
		if name.Name != "_" && seamShapedVar(valueSpec, funcTypeNames) {
			seamVars[name.Name] = declFile
		}
	}
}

// findSeamAssignments walks one test file for assignments to seam-shaped
// package vars; := is skipped because it declares a shadowing local, not a
// global write.
func findSeamAssignments(parsed parsedRootFile, seamVars map[string]string) []string {
	var offenders []string

	ast.Inspect(parsed.file, func(node ast.Node) bool {
		switch stmt := node.(type) {
		case *ast.AssignStmt:
			if stmt.Tok != token.DEFINE {
				line := parsed.fset.Position(stmt.Pos()).Line

				offenders = append(offenders, seamAssignments(stmt.Lhs, seamVars, parsed.name, line)...)
			}
		case *ast.IncDecStmt:
			line := parsed.fset.Position(stmt.Pos()).Line

			offenders = append(offenders, seamAssignments([]ast.Expr{stmt.X}, seamVars, parsed.name, line)...)
		}

		return true
	})

	return offenders
}

func seamAssignments(
	lhs []ast.Expr,
	seamVars map[string]string,
	file string,
	line int,
) []string {
	var found []string

	for _, expr := range lhs {
		ident, ok := expr.(*ast.Ident)
		if !ok {
			continue
		}

		if declFile, isSeam := seamVars[ident.Name]; isSeam {
			found = append(found, fmt.Sprintf(
				"%s:%d: assigns package-level func-typed var %q (declared in %s)",
				file, line, ident.Name, declFile,
			))
		}
	}

	return found
}

func unwrapParen(expr ast.Expr) ast.Expr {
	for {
		paren, ok := expr.(*ast.ParenExpr)
		if !ok {
			return expr
		}

		expr = paren.X
	}
}

// seamShapedVar reports whether a package-level var declaration has a
// function type: an explicit FuncType, a named func type declared in this
// package, a function-literal value, or a bare function reference
// (`var hidrawOpen = os.OpenFile` declares no type at all).
func seamShapedVar(spec *ast.ValueSpec, funcTypeNames map[string]bool) bool {
	if len(spec.Values) == 1 {
		switch unwrapParen(spec.Values[0]).(type) {
		case *ast.FuncLit, *ast.Ident, *ast.SelectorExpr:
			return true
		}
	}

	if spec.Type != nil {
		switch typ := unwrapParen(spec.Type).(type) {
		case *ast.FuncType:
			return true
		case *ast.Ident:
			return funcTypeNames[typ.Name]
		}
	}

	return false
}
