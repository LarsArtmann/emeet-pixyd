package pixy_test

import (
	"context"
	"errors"
	"os"

	errorfamily "github.com/larsartmann/go-error-family"
	pixy "github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// typedCauseError is a non-sentinel cause with no registered family, so
// Classify falls back to its Transient default for it.
type typedCauseError struct{}

func (typedCauseError) Error() string { return "typed cause" }

var _ = Describe("Wrap and Wrapf", func() {
	// The daemon registers stdlib classifications lazily in its root package;
	// the spec suite needs the same mappings for the Rejection sentinel cases.
	BeforeEach(func() {
		errorfamily.RegisterStdlibDefaults(errorfamily.DefaultRegistry)
	})

	DescribeTable("keeps the cause's family, code, message and cause reachable",
		func(cause error, wantFamily errorfamily.Family) {
			const code = "test.code"

			wrapped := pixy.Wrap(cause, code, "context message")

			Expect(wrapped).NotTo(BeNil())
			Expect(errorfamily.Code(wrapped)).To(Equal(code))
			Expect(wrapped.Error()).To(ContainSubstring("context message"))
			Expect(errorfamily.Classify(wrapped)).To(Equal(wantFamily))
			Expect(errorfamily.Classify(cause)).To(Equal(wantFamily))
			Expect(wrapped.Error()).To(ContainSubstring("[" + wantFamily.String() + ":" + code + "]"))
			Expect(errorfamily.HTTPStatus(wrapped)).To(Equal(errorfamily.HTTPStatus(cause)))
			Expect(errorfamily.ExitCode(wrapped)).To(Equal(errorfamily.ExitCode(cause)))
		},
		Entry("a transient constructor cause stays transient",
			errorfamily.NewTransient("test.cause", "boom"), errorfamily.Transient),
		Entry("a canceled context is a rejection cause",
			context.Canceled, errorfamily.Rejection),
		Entry("a missing file is a rejection cause",
			os.ErrNotExist, errorfamily.Rejection),
		Entry("an unclassified plain error falls back to the Transient default",
			errors.New("plain cause"), errorfamily.Transient),
	)

	It("returns nil when wrapping a nil error", func() {
		Expect(pixy.Wrap(nil, "test.code", "context message")).To(BeNil())
	})

	It("returns nil when wrapping a nil error with formatting", func() {
		Expect(pixy.Wrapf(nil, "test.code", "context %s", "message")).To(BeNil())
	})

	It("formats the Wrapf arguments into the message", func() {
		wrapped := pixy.Wrapf(errorfamily.NewTransient("test.cause", "boom"), "test.code", "value %d of %s", 7, "ten")

		Expect(wrapped.Error()).To(ContainSubstring("value 7 of ten"))
	})

	It("keeps a sentinel cause reachable through errors.Is", func() {
		wrapped := pixy.Wrap(os.ErrNotExist, "test.code", "context message")

		Expect(errors.Is(wrapped, os.ErrNotExist)).To(BeTrue())
	})

	It("keeps a typed cause reachable through errors.AsType", func() {
		var cause typedCauseError

		wrapped := pixy.Wrap(cause, "test.code", "context message")

		reached, ok := errors.AsType[typedCauseError](wrapped)
		Expect(ok).To(BeTrue())
		Expect(reached).To(Equal(cause))
	})
})
