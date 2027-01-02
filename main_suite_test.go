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

// TestMainSuite runs the daemon's user-facing behavior specs. It runs
// serially: specs swap package-level seams (the hidraw opener of the uevent
// re-probe and HID-pair specs), and Go starts parallel tests only after every
// serial test has finished, so no parallel plain test that reaches the real
// HID path can read a seam a spec is swapping (the race CI reported in
// TestAutoManage_PartialEnumeration).
func TestMainSuite(t *testing.T) { //nolint:paralleltest // specs swap package-level seams
	suiteTB = t

	RegisterFailHandler(Fail)
	RunSpecs(t, "EMEET PIXY Daemon Suite")
}
