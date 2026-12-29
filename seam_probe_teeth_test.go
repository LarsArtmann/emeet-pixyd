//go:build linux

package main

import "testing"

func TestSeamProbeTeethProof(t *testing.T) {
	t.Parallel()

	probeCount = 1

	probeState.field = 1
}
