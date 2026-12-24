//go:build linux

package main

import (
	"bytes"
	"net"
	"testing"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	errorfamily "github.com/larsartmann/go-error-family"
)

func TestCLIExitCode_MatchesLibraryFamilyExitCodes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		build  func() error
		family errorfamily.Family
	}{
		{
			name:   "rejection",
			build:  func() error { return errorfamily.NewRejection("cli.exit_test", "bad input") },
			family: errorfamily.Rejection,
		},
		{
			name:   "conflict",
			build:  func() error { return errorfamily.NewConflict("cli.exit_test", "stale state") },
			family: errorfamily.Conflict,
		},
		{
			name:   "transient",
			build:  func() error { return errorfamily.NewTransient("cli.exit_test", "temporarily unreadable") },
			family: errorfamily.Transient,
		},
		{
			name:   "corruption",
			build:  func() error { return errorfamily.NewCorruption("cli.exit_test", "unparseable payload") },
			family: errorfamily.Corruption,
		},
		{
			name:   "infrastructure",
			build:  func() error { return errorfamily.NewInfrastructure("cli.exit_test", "device unavailable") },
			family: errorfamily.Infrastructure,
		},
		{
			name:   "orchestration",
			build:  func() error { return errorfamily.NewOrchestration("cli.exit_test", "internal wiring failed") },
			family: errorfamily.Orchestration,
		},
		{
			name:   "transient wrap with cause",
			build:  func() error { return errorfamily.WrapTransient(ErrInvalidValue, "cli.exit_test", "read failed") },
			family: errorfamily.Transient,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			answer := errResult("track", tt.build()).String()

			if got := commandExitCode(answer); got != tt.family.ExitCode() {
				t.Fatalf("commandExitCode(%q) = %d, want %d", answer, got, tt.family.ExitCode())
			}
		})
	}
}

func TestCLIExitCode_DaemonAnswers(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		answer string
		want   int
	}{
		{
			name:   "success answer exits zero",
			answer: okResult("tracking on").String(),
			want:   0,
		},
		{
			name:   "plain status answer exits zero",
			answer: "camera=idle audio=nc",
			want:   0,
		},
		{
			name:   "preset not found exits the rejection code",
			answer: errResult("preset load nope", errPresetNotFound).String(),
			want:   errorfamily.Rejection.ExitCode(),
		},
		{
			name:   "offline device exits the infrastructure code",
			answer: errResult(cmdTrack, errDeviceNotFound).String(),
			want:   errorfamily.Infrastructure.ExitCode(),
		},
		{
			name:   "unreadable position exits the transient code",
			answer: errResult("pan rel+5", ErrPTZPositionUnknown).String(),
			want:   errorfamily.Transient.ExitCode(),
		},
		{
			name:   "leaf usage answer exits the rejection code",
			answer: errResultMsg("preset load: missing name").String(),
			want:   errorfamily.Rejection.ExitCode(),
		},
		{
			name:   "unknown family name falls back to the rejection code",
			answer: "error: op: [notafamily:cli.exit_test] message",
			want:   errorfamily.Rejection.ExitCode(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := commandExitCode(tt.answer); got != tt.want {
				t.Fatalf("commandExitCode(%q) = %d, want %d", tt.answer, got, tt.want)
			}
		})
	}
}

func TestCLIRunClientCommand_PrintsAnswerUnchangedAndReturnsExitCode(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		answer  string
		wantOut string
		want    int
	}{
		{
			name:    "success answer",
			answer:  "tracking on",
			wantOut: "tracking on\n",
			want:    0,
		},
		{
			name:    "daemon error answer",
			answer:  `error: preset load nope: [rejection:preset.not_found] no such preset "nope"`,
			wantOut: `error: preset load nope: [rejection:preset.not_found] no such preset "nope"` + "\n",
			want:    errorfamily.Rejection.ExitCode(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cfg := pixy.Config{StateDir: shortSocketDir(t)}

			listenConfig := net.ListenConfig{}

			listener, listenErr := listenConfig.Listen(t.Context(), "unix", cfg.SocketPath())
			if listenErr != nil {
				t.Fatalf("listen on %s: %v", cfg.SocketPath(), listenErr)
			}

			t.Cleanup(func() { _ = listener.Close() })

			served := make(chan struct{})

			go func() {
				defer close(served)

				conn, acceptErr := listener.Accept()
				if acceptErr != nil {
					return
				}

				buf := make([]byte, pixy.ConnBufSize)
				_, _ = conn.Read(buf)
				_, _ = conn.Write([]byte(tt.answer + "\n"))
				_ = conn.Close()
			}()

			var out bytes.Buffer

			if got := runClientCommand(cfg, []string{"preset", "load", "nope"}, &out); got != tt.want {
				t.Fatalf("runClientCommand exit code = %d, want %d", got, tt.want)
			}

			if out.String() != tt.wantOut {
				t.Fatalf("stdout = %q, want %q", out.String(), tt.wantOut)
			}

			<-served
		})
	}
}
