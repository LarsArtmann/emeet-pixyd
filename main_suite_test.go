//go:build linux

package main

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// TestMainSuite runs the daemon's user-facing behavior specs.
func TestMainSuite(t *testing.T) {
	t.Parallel()
	RegisterFailHandler(Fail)
	RunSpecs(t, "EMEET PIXY Daemon Suite")
}
