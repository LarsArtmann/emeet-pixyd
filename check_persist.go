//go:build linux

package main

import (
	"encoding/json/v2"
	"os"
	"time"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	errorfamily "github.com/larsartmann/go-error-family"
)

// dailyCheckStartupDelay defers a daily checker's first fetch until a full
// check interval has passed since a persisted check: a younger check waits
// the remainder of the interval, an older one (or a missing check) keeps the
// first-fetch delay.
func dailyCheckStartupDelay(lastCheck, now time.Time, firstFetchDelay, checkInterval time.Duration) time.Duration {
	age := max(now.Sub(lastCheck), 0)

	if age >= checkInterval {
		return firstFetchDelay
	}

	return checkInterval - age
}

// writeDailyCheckState persists a daily checker's state file atomically
// (tmp+rename, like state.json). label and codeArea reproduce the per-checker
// error strings and errorfamily codes exactly as the split helpers wrote them.
func (d *Daemon) writeDailyCheckState(path, label, codeArea string, record any) error { //nolint:erraudit // Classify-wrapped
	data, err := json.Marshal(record)
	if err != nil {
		return errorfamily.Wrap(err, errorfamily.Classify(err), codeArea+".persist_marshal", "marshal "+label+" state")
	}

	if ensureErr := d.ensureStateDir(); ensureErr != nil {
		return ensureErr
	}

	tmp := path + ".tmp"

	if writeErr := os.WriteFile(tmp, data, pixy.PermissionStateFile); writeErr != nil {
		return errorfamily.Wrapf(
			writeErr,
			errorfamily.Classify(writeErr),
			codeArea+".persist_write_tmp",
			"write temp "+label+" state %s",
			tmp,
		)
	}

	if renameErr := os.Rename(tmp, path); renameErr != nil {
		return errorfamily.Wrapf(
			renameErr,
			errorfamily.Classify(renameErr),
			codeArea+".persist_rename",
			"rename "+label+" state to %s",
			path,
		)
	}

	return nil
}
