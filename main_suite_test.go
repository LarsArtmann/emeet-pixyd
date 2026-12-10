//go:build linux

package main

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// suiteTB is the suite's own *testing.T. The plain-test harness builders take
// a testing.TB, which Ginkgo's GinkgoT() cannot satisfy, so behavior specs
// reach the harness through this reference instead.
var suiteTB *testing.T

// TestMainSuite runs the daemon's user-facing behavior specs.
func TestMainSuite(t *testing.T) {
	t.Parallel()
	suiteTB = t

	RegisterFailHandler(Fail)
	RunSpecs(t, "EMEET PIXY Daemon Suite")
}
