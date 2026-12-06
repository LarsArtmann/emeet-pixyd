//go:build ignore

// Command device_tables_gen rewrites the generated device tables in the README
// and the docs page from the product registry, and writes the JavaScript data
// file with the device IDs that the Supported Devices page reads. Run it with:
// go generate ./internal/devicetables
package main

import (
	"flag"
	"fmt"
	"log/slog"
	"os"

	"github.com/LarsArtmann/emeet-pixyd/internal/devicetables"
)

func main() {
	readme := flag.String("readme", "README.md", "path of the README file to update")
	docs := flag.String(
		"docs",
		"website/src/content/docs/getting-started/supported-devices.mdx",
		"path of the docs page to update",
	)
	ids := flag.String("ids", "website/public/js/device-ids.js", "path of the device IDs script to write")
	flag.Parse()

	if err := run(*readme, *docs, *ids); err != nil {
		slog.Error("device table generation failed", "err", err)
		os.Exit(1)
	}
}

// run verifies the registry coverage, rewrites both sections in each document
// and writes the device IDs script.
func run(readme, docs, ids string) error {
	if err := devicetables.VerifyCoverage(); err != nil {
		return err
	}

	for _, path := range []string{readme, docs} {
		if err := rewrite(path); err != nil {
			return err
		}
	}
	return writeIDs(ids)
}

// writeIDs saves the device IDs script when its content changed.
func writeIDs(path string) error {
	script := devicetables.IDsScript()
	current, err := os.ReadFile(path)
	if err == nil && string(current) == script {
		return nil
	}
	if err := os.WriteFile(path, []byte(script), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	slog.Info("device tables updated", "path", path)
	return nil
}

// rewrite replaces both generated sections of path and saves it when it changed.
func rewrite(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}

	document := string(data)
	for _, section := range []struct {
		name string
		body string
	}{
		{devicetables.ControlledSection, devicetables.Controlled()},
		{devicetables.RecognizedSection, devicetables.Recognized()},
	} {
		document, err = devicetables.ReplaceSection(document, section.name, section.body)
		if err != nil {
			return fmt.Errorf("replace section %q in %s: %w", section.name, path, err)
		}
	}

	if document == string(data) {
		return nil
	}
	if err := os.WriteFile(path, []byte(document), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	slog.Info("device tables updated", "path", path)
	return nil
}
