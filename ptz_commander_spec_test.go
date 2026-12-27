//go:build linux

package main

import (
	"context"
	"errors"
	"os/exec"
	"strings"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	errorfamily "github.com/larsartmann/go-error-family"
	"github.com/larsartmann/go-error-family/errorfamilytest"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const scriptedCommanderExhausted = "scripted commander: no scripted response left"

type scriptedPTZCommander struct {
	output    []byte
	outputErr error
	runErrs   []error
	runIdx    int
	runs      []string
}

func (s *scriptedPTZCommander) Output(_ context.Context, _ string, _ ...string) ([]byte, error) {
	if s.outputErr == nil && s.output == nil {
		return nil, errors.New(scriptedCommanderExhausted)
	}

	out, err := s.output, s.outputErr
	s.output, s.outputErr = nil, nil

	return out, err
}

func (s *scriptedPTZCommander) Run(_ context.Context, _ string, args ...string) error {
	s.runs = append(s.runs, strings.Join(args, " "))

	if s.runIdx >= len(s.runErrs) {
		return nil
	}

	err := s.runErrs[s.runIdx]
	s.runIdx++

	return err
}

func (s *scriptedPTZCommander) LookPath(string) (string, error) {
	return "", exec.ErrNotFound
}

func homeCtrlAnswer() []byte {
	return []byte("pan_absolute: 540000\ntilt_absolute: -324000\nzoom_absolute: 100\n")
}

var _ = Describe("parsePTZValues", func() {
	newParsePTZDaemon := func(runner *scriptedPTZCommander) *Daemon {
		d := newTestDaemon(suiteTB, pixy.DesiredTracking, testVideoDev, testHIDDev, withCommander(runner))
		deferTrapReassertDrain(d)

		return d
	}

	It("parses a well-formed get-ctrl answer and converts 1/3600-degree wire units to whole degrees", func() {
		d := newParsePTZDaemon(&scriptedPTZCommander{output: homeCtrlAnswer()})

		position, err := d.parsePTZValues(context.Background(), testVideoDev)
		Expect(err).NotTo(HaveOccurred())
		Expect(position).To(Equal(pixy.PTZValues{Pan: 150, Tilt: -90, Zoom: 100}))
	})

	It("answers ptz.read_failed with family Transient and never a zero position when the command fails", func() {
		d := newParsePTZDaemon(&scriptedPTZCommander{outputErr: errors.New("exit status 1")})

		position, err := d.parsePTZValues(context.Background(), testVideoDev)
		Expect(err).To(HaveOccurred())
		errorfamilytest.AssertCode(suiteTB, err, "ptz.read_failed")
		errorfamilytest.AssertFamily(suiteTB, err, errorfamily.Transient)
		Expect(position).To(Equal(pixy.PTZValues{}))
	})

	It("answers ptz.read_incomplete when one axis is missing from the answer", func() {
		d := newParsePTZDaemon(&scriptedPTZCommander{
			output: []byte("pan_absolute: 0\nzoom_absolute: 100\n"),
		})

		_, err := d.parsePTZValues(context.Background(), testVideoDev)
		Expect(err).To(HaveOccurred())
		errorfamilytest.AssertCode(suiteTB, err, "ptz.read_incomplete")
		errorfamilytest.AssertFamily(suiteTB, err, errorfamily.Transient)
		Expect(err.Error()).To(ContainSubstring("tilt"))
	})

	It("ignores unknown extra lines and garbage values and parses the remaining axes", func() {
		d := newParsePTZDaemon(&scriptedPTZCommander{
			output: []byte("noise line\nbrightness: not-a-number\n" +
				"pan_absolute: 0\ntilt_absolute: -324000\nzoom_absolute: 100\n"),
		})

		position, err := d.parsePTZValues(context.Background(), testVideoDev)
		Expect(err).NotTo(HaveOccurred())
		Expect(position).To(Equal(pixy.PTZValues{Pan: 0, Tilt: -90, Zoom: 100}))
	})

	It("treats a garbage value on a known axis as a missing axis", func() {
		d := newParsePTZDaemon(&scriptedPTZCommander{
			output: []byte("pan_absolute: not-a-number\ntilt_absolute: -324000\nzoom_absolute: 100\n"),
		})

		_, err := d.parsePTZValues(context.Background(), testVideoDev)
		Expect(err).To(HaveOccurred())
		errorfamilytest.AssertCode(suiteTB, err, "ptz.read_incomplete")
		Expect(err.Error()).To(ContainSubstring("pan"))
	})

	It("clamps out-of-range wire values to the hardware range", func() {
		d := newParsePTZDaemon(&scriptedPTZCommander{
			output: []byte("pan_absolute: 999999\ntilt_absolute: -999999\nzoom_absolute: 5\n"),
		})

		position, err := d.parsePTZValues(context.Background(), testVideoDev)
		Expect(err).NotTo(HaveOccurred())
		Expect(position).To(Equal(pixy.PTZValues{Pan: 150, Tilt: -90, Zoom: 100}))
	})

	It("classifies a deadline failure of the v4l2-ctl binary as Transient", func() {
		d := newParsePTZDaemon(&scriptedPTZCommander{outputErr: context.DeadlineExceeded})

		_, err := d.parsePTZValues(context.Background(), testVideoDev)
		Expect(err).To(HaveOccurred())
		errorfamilytest.AssertCode(suiteTB, err, "ptz.read_failed")
		errorfamilytest.AssertFamily(suiteTB, err, errorfamily.Transient)
	})

	It("classifies a binary lookup failure as Transient", func() {
		d := newParsePTZDaemon(&scriptedPTZCommander{outputErr: exec.ErrNotFound})

		_, err := d.parsePTZValues(context.Background(), testVideoDev)
		Expect(err).To(HaveOccurred())
		errorfamilytest.AssertCode(suiteTB, err, "ptz.read_failed")
		errorfamilytest.AssertFamily(suiteTB, err, errorfamily.Transient)
	})
})

var _ = Describe("centerCamera", func() {
	It("issues pan=0, tilt=0, zoom=100 through the commander in axis order and succeeds", func() {
		runner := &scriptedPTZCommander{}
		d := newTestDaemon(suiteTB, pixy.DesiredTracking, testVideoDev, testHIDDev, withCommander(runner))
		deferTrapReassertDrain(d)

		Expect(d.centerCamera(context.Background())).To(Succeed())

		Expect(runner.runs).To(Equal([]string{
			"-d " + testVideoDev + " --set-ctrl=pan_absolute=0",
			"-d " + testVideoDev + " --set-ctrl=tilt_absolute=0",
			"-d " + testVideoDev + " --set-ctrl=zoom_absolute=100",
		}))
	})

	It("stops at the first failing write, names the axis, and issues no further writes", func() {
		tiltErr := errors.New("exit status 1")
		runner := &scriptedPTZCommander{runErrs: []error{nil, tiltErr}}
		d := newTestDaemon(suiteTB, pixy.DesiredTracking, testVideoDev, testHIDDev, withCommander(runner))
		deferTrapReassertDrain(d)

		err := d.centerCamera(context.Background())
		Expect(err).To(HaveOccurred())
		errorfamilytest.AssertCode(suiteTB, err, "camera.center_v4l2")
		errorfamilytest.AssertFamily(suiteTB, err, errorfamily.Transient)
		Expect(err.Error()).To(ContainSubstring("tilt_absolute"))

		Expect(runner.runs).To(HaveLen(2))
	})
})
