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

// TestTestFilesNeverWritePackageVariables pins the per-daemon state doctrine.
// Test files used to write package-level variables (the ldflags version, the
// feed HTTP clients, the privacy-trap delay, the warn limiter, the old
// hidrawOpen seam) while parallel tests and background goroutines read them —
// the 2026-12-28 CI data races. Package variables declared by non-test files
// are now write-once defaults or ldflags targets, and every daemon-owned knob
// is a Daemon field injected through with* options. This pin fails when any
// _test.go file of the root package assigns to, increments, or takes the
// address of such a variable (directly, or through a selector, index or
// pointer rooted at it), so the global-swap pattern cannot return.
func TestTestFilesNeverWritePackageVariables(t *testing.T) {
	t.Parallel()

	files := parseRootPackageFiles(t)
	packageVars := collectPackageVars(files)

	var offenders []string

	for _, parsed := range files {
		if parsed.isTest {
			offenders = append(offenders, findPackageVarWrites(parsed, packageVars)...)
		}
	}

	if len(offenders) > 0 {
		t.Fatalf(
			"%d writes to package-level variables from test files; package vars are write-once defaults "+
				"(ldflags targets), daemon-owned knobs are Daemon fields injected via with* options:\n%s",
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

// collectPackageVars gathers the package-level variable names declared by
// non-test files (the blank identifier excluded), mapped to their file.
func collectPackageVars(files []parsedRootFile) map[string]string {
	packageVars := make(map[string]string)

	for _, parsed := range files {
		if parsed.isTest {
			continue
		}

		collectFilePackageVars(parsed.file, parsed.name, packageVars)
	}

	return packageVars
}

func collectFilePackageVars(file *ast.File, declFile string, packageVars map[string]string) {
	for _, decl := range file.Decls {
		genDecl, ok := decl.(*ast.GenDecl)
		if !ok || genDecl.Tok != token.VAR {
			continue
		}

		for _, spec := range genDecl.Specs {
			valueSpec, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}

			for _, name := range valueSpec.Names {
				if name.Name != "_" {
					packageVars[name.Name] = declFile
				}
			}
		}
	}
}

// findPackageVarWrites walks one test file for writes to package variables:
// assignments and increments whose target is such a variable (directly, or
// through a selector, index or pointer rooted at it) and unary & taking its
// address. := is skipped because it declares a shadowing local, not a
// global write.
func findPackageVarWrites(parsed parsedRootFile, packageVars map[string]string) []string {
	var offenders []string

	record := func(expr ast.Expr, line int) {
		if varName, declFile, isVar := packageVarRoot(expr, packageVars); isVar {
			offenders = append(offenders, fmt.Sprintf(
				"%s:%d: writes package-level var %q (declared in %s)",
				parsed.name, line, varName, declFile,
			))
		}
	}

	ast.Inspect(parsed.file, func(node ast.Node) bool {
		switch stmt := node.(type) {
		case *ast.AssignStmt:
			if stmt.Tok != token.DEFINE {
				line := parsed.fset.Position(stmt.Pos()).Line

				for _, lhs := range stmt.Lhs {
					record(lhs, line)
				}
			}
		case *ast.IncDecStmt:
			record(stmt.X, parsed.fset.Position(stmt.Pos()).Line)
		case *ast.UnaryExpr:
			if stmt.Op == token.AND {
				record(stmt.X, parsed.fset.Position(stmt.Pos()).Line)
			}
		}

		return true
	})

	return offenders
}

// packageVarRoot reports the package variable an expression is rooted at:
// an identifier, or the base of a selector, index, pointer or parenthesized
// chain ending in one. ok is false for locals, calls and literals.
func packageVarRoot(expr ast.Expr, packageVars map[string]string) (string, string, bool) {
	for {
		switch typed := expr.(type) {
		case *ast.ParenExpr:
			expr = typed.X
		case *ast.Ident:
			declFile, ok := packageVars[typed.Name]

			return typed.Name, declFile, ok
		case *ast.SelectorExpr:
			expr = typed.X
		case *ast.IndexExpr:
			expr = typed.X
		case *ast.StarExpr:
			expr = typed.X
		default:
			return "", "", false
		}
	}
}
