//go:build linux

package main

import (
	"fmt"
	"io"
	"log/slog"
	"strings"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	errorfamily "github.com/larsartmann/go-error-family"
)

func runClientCommand(cfg pixy.Config, args []string, out io.Writer) int {
	cmd := strings.Join(args, " ")

	resp, err := sendCommand(cfg, cmd)
	exitWithDaemonError(err)

	if _, printErr := fmt.Fprintln(out, resp); printErr != nil {
		slog.Debug("failed to print response", "error", printErr)
	}

	return commandExitCode(resp)
}

func commandExitCode(response string) int {
	if !strings.HasPrefix(response, errorPrefix) {
		return 0
	}

	if family, ok := familyFromAnswer(response); ok {
		return family.ExitCode()
	}

	return errorfamily.Rejection.ExitCode()
}

func familyFromAnswer(response string) (errorfamily.Family, bool) {
	families := []errorfamily.Family{
		errorfamily.Rejection,
		errorfamily.Conflict,
		errorfamily.Transient,
		errorfamily.Corruption,
		errorfamily.Infrastructure,
		errorfamily.Orchestration,
	}

	body := response[len(errorPrefix):]

	start := strings.IndexByte(body, '[')
	if start < 0 {
		return errorfamily.Rejection, false
	}

	end := strings.IndexByte(body[start:], ']')
	if end < 0 {
		return errorfamily.Rejection, false
	}

	name, code, hasCode := strings.Cut(body[start+1:start+end], ":")
	if !hasCode || code == "" {
		return errorfamily.Rejection, false
	}

	for _, family := range families {
		if family.String() == name {
			return family, true
		}
	}

	return errorfamily.Rejection, false
}
