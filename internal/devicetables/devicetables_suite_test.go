package devicetables_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// TestDevicetablesSuite runs the behavior specs for the generated device tables.
func TestDevicetablesSuite(t *testing.T) {
	t.Parallel()
	RegisterFailHandler(Fail)
	RunSpecs(t, "Device Tables Suite")
}
