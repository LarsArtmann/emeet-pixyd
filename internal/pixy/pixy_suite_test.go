package pixy_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// TestPixySuite runs the behavior specs for the shared domain types. It runs
// serially: its specs change the process environment (withEnv), and Go starts
// parallel tests only after every serial test has finished, so no plain test
// of ConfigFromEnv can read a variable that a spec is setting.
func TestPixySuite(t *testing.T) { //nolint:paralleltest // specs mutate the process environment
	RegisterFailHandler(Fail)
	RunSpecs(t, "Pixy Suite")
}
