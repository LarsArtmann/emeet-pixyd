//go:build linux

package main

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	errorfamily "github.com/larsartmann/go-error-family"
)

const (
	updateCheckStateFileName = "update-check.json"
	updateCheckStateVersion  = 1
)

var errUpdateCheckStateAbsent error = errorfamily.NewRejection(
	"update.persist_absent",
	"no persisted update-check state exists",
)

type persistedUpdateCheck struct {
	SchemaVersion int         `json:"v"`
	LastCheck     time.Time   `json:"lastCheck"`
	Update        *UpdateInfo `json:"update,omitempty"`
	// RetryAfter is the rate-limit not-before pending at persist time, zero
	// (and omitted on the wire) when no wait was pending; a file from before
	// the field existed loads as zero.
	RetryAfter time.Time `json:"retryAfter,omitzero"`
}

func (d *Daemon) updateCheckStatePath() string {
	return d.config.StateDir + "/" + updateCheckStateFileName
}

func (d *Daemon) readUpdateCheckState() (persistedUpdateCheck, error) { //nolint:erraudit // returns pkg sentinel
	data, err := os.ReadFile(d.updateCheckStatePath())
	if err != nil {
		if os.IsNotExist(err) {
			return persistedUpdateCheck{}, errUpdateCheckStateAbsent
		}

		return persistedUpdateCheck{}, errorfamily.Wrapf(
			err,
			errorfamily.Classify(err),
			"update.persist_read",
			"read update-check state %s",
			d.updateCheckStatePath(),
		)
	}

	var record persistedUpdateCheck
	if decodeErr := json.Unmarshal(data, &record, json.RejectUnknownMembers(true)); decodeErr != nil {
		return persistedUpdateCheck{}, errorfamily.WrapCorruptionf(
			decodeErr,
			"update.persist_decode",
			"decode update-check state %s",
			d.updateCheckStatePath(),
		)
	}

	if record.SchemaVersion != updateCheckStateVersion {
		return persistedUpdateCheck{}, errorfamily.NewRejection(
			"update.persist_schema",
			fmt.Sprintf(
				"update-check state %s carries schema version %d, want %d",
				d.updateCheckStatePath(),
				record.SchemaVersion,
				updateCheckStateVersion,
			),
		)
	}

	if record.LastCheck.IsZero() {
		return persistedUpdateCheck{}, errorfamily.NewRejection(
			"update.persist_invalid",
			"update-check state carries no last-check time",
		)
	}

	return record, nil
}

func (d *Daemon) writeUpdateCheckState(record persistedUpdateCheck) error { //nolint:erraudit // Classify-wrapped
	data, err := json.Marshal(record)
	if err != nil {
		return errorfamily.Wrap(err, errorfamily.Classify(err), "update.persist_marshal", "marshal update-check state")
	}

	if err := d.ensureStateDir(); err != nil {
		return err
	}

	tmp := d.updateCheckStatePath() + ".tmp"

	if writeErr := os.WriteFile(tmp, data, pixy.PermissionStateFile); writeErr != nil {
		return errorfamily.Wrapf(
			writeErr,
			errorfamily.Classify(writeErr),
			"update.persist_write_tmp",
			"write temp update-check state %s",
			tmp,
		)
	}

	if renameErr := os.Rename(tmp, d.updateCheckStatePath()); renameErr != nil {
		return errorfamily.Wrapf(
			renameErr,
			errorfamily.Classify(renameErr),
			"update.persist_rename",
			"rename update-check state to %s",
			d.updateCheckStatePath(),
		)
	}

	return nil
}

func (d *Daemon) persistUpdateCheck(checkedAt time.Time) {
	// Only a not-before still in the future is a pending wait; an elapsed
	// one imposes nothing and would otherwise survive every later restart.
	retryAfter := time.Time{}
	if pending := d.updates.retryNotBefore(); pending.After(checkedAt) {
		retryAfter = pending.UTC()
	}

	record := persistedUpdateCheck{
		SchemaVersion: updateCheckStateVersion,
		LastCheck:     checkedAt.UTC(),
		Update:        d.updates.get(),
		RetryAfter:    retryAfter,
	}

	if err := d.writeUpdateCheckState(record); err != nil {
		slog.Debug("failed to persist update-check state", "error", err)
	}
}

func (d *Daemon) updateCheckFirstFetchDelay(ctx context.Context, cadence updateCadence) time.Duration {
	if !comparableBuildVersion(buildVersion) {
		return cadence.firstFetchDelay
	}

	return d.adoptPersistedUpdateCheck(ctx, time.Now(), cadence)
}

func (d *Daemon) adoptPersistedUpdateCheck(ctx context.Context, now time.Time, cadence updateCadence) time.Duration {
	record, err := d.readUpdateCheckState()
	if err != nil {
		if !errors.Is(err, errUpdateCheckStateAbsent) {
			slog.Debug("ignoring unusable persisted update-check state", "error", err)
		}

		return cadence.firstFetchDelay
	}

	d.updates.adopt(record.Update, record.LastCheck, record.RetryAfter)

	available, lastCheck := d.updates.metricsSnapshot()
	recordUpdateMetrics(ctx, available, lastCheck)

	return updateCheckStartupDelay(record.LastCheck, now, cadence)
}

// updateCheckStartupDelay defers the first fetch until a full check interval
// has passed since a persisted check: a younger check waits the remainder of
// the interval, an older one (or a missing check) keeps the first-fetch
// delay.
func updateCheckStartupDelay(lastCheck, now time.Time, cadence updateCadence) time.Duration {
	age := max(now.Sub(lastCheck), 0)

	if age >= cadence.checkInterval {
		return cadence.firstFetchDelay
	}

	return cadence.checkInterval - age
}

func comparableBuildVersion(version string) bool {
	if _, byCommit := commitSHA(version); byCommit {
		return true
	}

	_, _, byTag := parseReleaseTag(version)

	return byTag
}
