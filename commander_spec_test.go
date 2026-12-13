//go:build linux

package main

import (
	"context"
	"errors"
	"os/exec"
	"path/filepath"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// Bounds for the runner specs. The deadline spec hands the runner a caller
// deadline far shorter than the sleeping subprocess's runtime, so honoring
// the context is the only way to satisfy the elapsed bound.
const (
	// runnerDeadlineSpecsTimeout is the caller deadline the deadline spec hands to the runner.
	runnerDeadlineSpecsTimeout = 300 * time.Millisecond

	// runnerDeadlineWaitBound caps how long the deadline spec may block; a
	// runner that honors its context returns near the deadline instead of
	// waiting out the subprocess.
	runnerDeadlineWaitBound = 10 * time.Second

	// missingBinaryName names a binary no environment installs, for lookup-failure specs.
	missingBinaryName = "emeet-pixyd-spec-no-such-binary"
)

var _ = Describe("Subprocess runner", func() {
	Context("when running a command to completion", func() {
		It("succeeds for a command that exits zero", func() {
			runner := realCommandRunner{}

			Expect(runner.Run(GinkgoT().Context(), "true")).To(Succeed())
		})

		It("returns the exit error of a failing command", func() {
			runner := realCommandRunner{}

			runErr := runner.Run(GinkgoT().Context(), "false")
			Expect(runErr).To(HaveOccurred())

			exitErr, ok := errors.AsType[*exec.ExitError](runErr)
			Expect(ok).To(BeTrue())
			Expect(exitErr.ExitCode()).To(Equal(1))
		})
	})

	Context("when the caller context is already cancelled", func() {
		It("reports the cancellation instead of starting the command", func() {
			runner := realCommandRunner{}

			cancelledCtx, cancel := context.WithCancel(GinkgoT().Context())
			cancel()

			Expect(runner.Run(cancelledCtx, "true")).To(MatchError(context.Canceled))
		})
	})

	Context("when the caller deadline expires while the command runs", func() {
		It("kills the subprocess, reports the deadline, and returns well before its runtime ends", func() {
			runner := realCommandRunner{}

			deadlineCtx, cancelDeadline := context.WithTimeout(GinkgoT().Context(), runnerDeadlineSpecsTimeout)
			DeferCleanup(cancelDeadline)

			startedAt := time.Now()

			runErr := runner.Run(deadlineCtx, "sleep", "30")
			Expect(runErr).To(HaveOccurred())

			Expect(errors.Is(runErr, context.DeadlineExceeded)).To(BeTrue())

			Expect(time.Since(startedAt)).To(BeNumerically("<", runnerDeadlineWaitBound))
		})

		It("reports the deadline for Output the same way", func() {
			runner := realCommandRunner{}

			deadlineCtx, cancelDeadline := context.WithTimeout(GinkgoT().Context(), runnerDeadlineSpecsTimeout)
			DeferCleanup(cancelDeadline)

			startedAt := time.Now()

			_, outputErr := runner.Output(deadlineCtx, "sleep", "30")
			Expect(outputErr).To(HaveOccurred())

			Expect(errors.Is(outputErr, context.DeadlineExceeded)).To(BeTrue())

			Expect(time.Since(startedAt)).To(BeNumerically("<", runnerDeadlineWaitBound))
		})
	})

	Context("when capturing output", func() {
		It("returns exactly the bytes the command prints on standard output", func() {
			runner := realCommandRunner{}

			printed, outputErr := runner.Output(GinkgoT().Context(), "sh", "-c", "printf hi")

			Expect(outputErr).NotTo(HaveOccurred())
			Expect(string(printed)).To(Equal("hi"))
		})

		It("returns the exit error of a failing command", func() {
			runner := realCommandRunner{}

			_, outputErr := runner.Output(GinkgoT().Context(), "false")

			exitErr, ok := errors.AsType[*exec.ExitError](outputErr)
			Expect(ok).To(BeTrue())
			Expect(exitErr.ExitCode()).To(Equal(1))
		})

		It("returns a lookup error instead of a panic for a binary that does not exist", func() {
			runner := realCommandRunner{}

			printed, outputErr := runner.Output(GinkgoT().Context(), missingBinaryName)

			Expect(printed).To(BeNil())
			Expect(outputErr).To(HaveOccurred())
			Expect(errors.Is(outputErr, exec.ErrNotFound)).To(BeTrue())
		})
	})

	Context("when resolving a binary on PATH", func() {
		It("finds an installed binary as an absolute path", func() {
			runner := realCommandRunner{}

			resolvedPath, lookupErr := runner.LookPath("sh")
			Expect(lookupErr).NotTo(HaveOccurred())
			Expect(resolvedPath).NotTo(BeEmpty())
			Expect(filepath.IsAbs(resolvedPath)).To(BeTrue())
		})

		It("fails for a binary that is not installed", func() {
			runner := realCommandRunner{}

			resolvedPath, lookupErr := runner.LookPath(missingBinaryName)

			Expect(resolvedPath).To(BeEmpty())
			Expect(lookupErr).To(HaveOccurred())
			Expect(errors.Is(lookupErr, exec.ErrNotFound)).To(BeTrue())
		})
	})

	Context("when the runner is the no-op test double", func() {
		It("succeeds at every call without running anything", func() {
			runner := noopCommandRunner{}

			Expect(runner.Run(GinkgoT().Context(), missingBinaryName)).To(Succeed())

			printed, outputErr := runner.Output(GinkgoT().Context(), missingBinaryName)

			Expect(printed).To(BeNil())
			Expect(outputErr).NotTo(HaveOccurred())

			resolvedPath, lookupErr := runner.LookPath(missingBinaryName)

			Expect(resolvedPath).To(BeEmpty())
			Expect(lookupErr).NotTo(HaveOccurred())
		})
	})
})
