//go:build linux

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// kernelDeviceNodePattern matches device paths the kernel and udev actually
// create: flat /dev/video<N> and /dev/hidraw<N> nodes. The shared test
// constants (testVideoDev, testHIDDev) are deliberately impossible
// subdirectory paths, so they never match.
var kernelDeviceNodePattern = regexp.MustCompile(`/dev/(?:video|hidraw)[0-9]+`)

// TestTestFilesNeverNameRealDeviceNodes guards the 2026-12-25 hazard: the
// maintainer's desk has the real PIXY at the exact flat node paths the shared
// test constants used to carry, owned by the running system daemon, so a test
// literal naming such a node reaches the real HID/V4L2 openers there
// (applyProbeResultLocked re-opens the probed hidraw path; a PTZ path without
// withNoopV4L2() execs v4l2-ctl against it) and sends vendor bytes to the
// physical camera, while CI only fails loudly because the path does not
// exist. Every test must use the impossible constants, the HID simulator, or
// the browser runner's documented fake node under t.TempDir().
func TestTestFilesNeverNameRealDeviceNodes(t *testing.T) {
	t.Parallel()

	const guardFileName = "test_device_paths_test.go"

	var offenders []string

	walkErr := filepath.WalkDir(".", func(path string, dirEntry os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if dirEntry.IsDir() {
			switch dirEntry.Name() {
			case ".git", "node_modules", "website":
				return filepath.SkipAll
			}

			return nil
		}

		if path == guardFileName {
			return nil
		}

		// Every Go test file in the module, plus text fixtures under any
		// testdata directory (golden strings can hide the paths too).
		slashed := filepath.ToSlash(path)
		isTestData := strings.Contains(slashed, "/testdata/") || strings.HasPrefix(slashed, "testdata/")

		if !strings.HasSuffix(path, "_test.go") && !isTestData {
			return nil
		}

		content, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}

		for lineIndex, line := range strings.Split(string(content), "\n") {
			if kernelDeviceNodePattern.MatchString(line) {
				offenders = append(offenders, fmt.Sprintf("%s:%d: %s", path, lineIndex+1, strings.TrimSpace(line)))
			}
		}

		return nil
	})

	if walkErr != nil {
		t.Fatalf("scanning the module for device node literals failed: %v", walkErr)
	}

	if len(offenders) > 0 {
		t.Fatalf(
			"%d test files name real kernel device nodes; use testVideoDev/testHIDDev, the simulator, or a t.TempDir() fake instead:\n%s",
			len(offenders),
			strings.Join(offenders, "\n"),
		)
	}
}
