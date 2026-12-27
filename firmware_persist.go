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
	firmwareCheckStateFileName = "firmware-check.json"
	firmwareCheckStateVersion  = 1
)

var errFirmwareCheckStateAbsent error = errorfamily.NewRejection(
	"firmware.persist_absent",
	"no persisted firmware-check state exists",
)

// persistedFirmwareCheck is the firmware-check.json schema. It stores the
// fetched manifest itself rather than a frozen verdict: the verdict
// recomputes from the manifest against the device word observed at read
// time, so an adopted verdict stays correct even if the camera changed
// firmware between restarts. Atomic write via tmp+rename, like state.json.
type persistedFirmwareCheck struct {
	SchemaVersion int                    `json:"v"`
	CheckedAt     time.Time              `json:"checkedAt"`
	Manifest      *pixy.FirmwareManifest `json:"manifest,omitempty"`
}

func (d *Daemon) firmwareCheckStatePath() string {
	return d.config.StateDir + "/" + firmwareCheckStateFileName
}

func (d *Daemon) readFirmwareCheckState() (persistedFirmwareCheck, error) { //nolint:erraudit // returns pkg sentinel
	data, err := os.ReadFile(d.firmwareCheckStatePath())
	if err != nil {
		if os.IsNotExist(err) {
			return persistedFirmwareCheck{}, errFirmwareCheckStateAbsent
		}

		return persistedFirmwareCheck{}, errorfamily.Wrapf(
			err,
			errorfamily.Classify(err),
			"firmware.persist_read",
			"read firmware-check state %s",
			d.firmwareCheckStatePath(),
		)
	}

	var record persistedFirmwareCheck
	if decodeErr := json.Unmarshal(data, &record, json.RejectUnknownMembers(true)); decodeErr != nil {
		return persistedFirmwareCheck{}, errorfamily.WrapCorruptionf(
			decodeErr,
			"firmware.persist_decode",
			"decode firmware-check state %s",
			d.firmwareCheckStatePath(),
		)
	}

	if record.SchemaVersion != firmwareCheckStateVersion {
		return persistedFirmwareCheck{}, errorfamily.NewRejection(
			"firmware.persist_schema",
			fmt.Sprintf(
				"firmware-check state %s carries schema version %d, want %d",
				d.firmwareCheckStatePath(),
				record.SchemaVersion,
				firmwareCheckStateVersion,
			),
		)
	}

	if record.CheckedAt.IsZero() {
		return persistedFirmwareCheck{}, errorfamily.NewRejection(
			"firmware.persist_invalid",
			"firmware-check state carries no check time",
		)
	}

	return record, nil
}

func (d *Daemon) writeFirmwareCheckState(record persistedFirmwareCheck) error { //nolint:erraudit // Classify-wrapped
	data, err := json.Marshal(record)
	if err != nil {
		return errorfamily.Wrap(
			err,
			errorfamily.Classify(err),
			"firmware.persist_marshal",
			"marshal firmware-check state",
		)
	}

	if err := d.ensureStateDir(); err != nil {
		return err
	}

	tmp := d.firmwareCheckStatePath() + ".tmp"

	if writeErr := os.WriteFile(tmp, data, pixy.PermissionStateFile); writeErr != nil {
		return errorfamily.Wrapf(
			writeErr,
			errorfamily.Classify(writeErr),
			"firmware.persist_write_tmp",
			"write temp firmware-check state %s",
			tmp,
		)
	}

	if renameErr := os.Rename(tmp, d.firmwareCheckStatePath()); renameErr != nil {
		return errorfamily.Wrapf(
			renameErr,
			errorfamily.Classify(renameErr),
			"firmware.persist_rename",
			"rename firmware-check state to %s",
			d.firmwareCheckStatePath(),
		)
	}

	return nil
}

func (d *Daemon) persistFirmwareCheck(checkedAt time.Time) {
	record := persistedFirmwareCheck{
		SchemaVersion: firmwareCheckStateVersion,
		CheckedAt:     checkedAt.UTC(),
		Manifest:      d.firmwares.get(),
	}

	if err := d.writeFirmwareCheckState(record); err != nil {
		slog.Debug("failed to persist firmware-check state", "error", err)
	}
}

func (d *Daemon) firmwareCheckFirstFetchDelay(ctx context.Context, cadence firmwareCadence) time.Duration {
	return d.adoptPersistedFirmwareCheck(ctx, time.Now(), cadence)
}

// adoptPersistedFirmwareCheck installs the persisted observation at startup
// and derives the first-fetch delay from its age. A corrupt or foreign file
// is ignored (the shipped first delay stands); a missing file is the normal
// first-run case.
func (d *Daemon) adoptPersistedFirmwareCheck(
	ctx context.Context,
	now time.Time,
	cadence firmwareCadence,
) time.Duration {
	record, err := d.readFirmwareCheckState()
	if err != nil {
		if !errors.Is(err, errFirmwareCheckStateAbsent) {
			slog.Debug("ignoring unusable persisted firmware-check state", "error", err)
		}

		return cadence.firstFetchDelay
	}

	d.firmwares.adopt(record.Manifest, record.CheckedAt)

	available, lastCheck := d.firmwareMetricsSnapshot()
	recordFirmwareMetrics(ctx, available, lastCheck)

	return firmwareCheckStartupDelay(record.CheckedAt, now, cadence)
}

// firmwareCheckStartupDelay defers the first fetch until a full check
// interval has passed since a persisted check: a younger check waits the
// remainder of the interval, an older one (or a missing check) keeps the
// first-fetch delay.
func firmwareCheckStartupDelay(lastCheck, now time.Time, cadence firmwareCadence) time.Duration {
	age := max(now.Sub(lastCheck), 0)

	if age >= cadence.checkInterval {
		return cadence.firstFetchDelay
	}

	return cadence.checkInterval - age
}
