//go:build linux

package main

import (
	"context"
	"fmt"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
	errorfamily "github.com/larsartmann/go-error-family"
)

// Identity read surface (TODO #151): serial number, versions, and the
// capability bitfield, via the official GET heads extracted from the EMEET
// STUDIO binary. Every query is best-effort - an unanswered head simply
// omits its line, because response framing is still an assumption pinned at
// the hardware session (plan M27).

type identityInfo struct {
	Serial     string
	Version    uint16
	DeviceVer  uint16
	FuncStatus uint32
}

// identityQueryCount is the number of identity heads identityStatus probes.
const identityQueryCount = 4

// identityStatus queries all identity heads and reports which answered.
func (d *Daemon) identityStatus(ctx context.Context) (identityInfo, []bool) {
	info := identityInfo{
		Serial:     "",
		Version:    0,
		DeviceVer:  0,
		FuncStatus: 0,
	}

	ok := make([]bool, identityQueryCount)

	if sn, err := d.queryIdentityString(ctx, pixy.V2GetSN); err == nil {
		info.Serial = sn
		ok[0] = true
	}

	if ver, err := d.queryIdentityU16(ctx, pixy.V2GetVer); err == nil {
		info.Version = ver
		ok[1] = true
	}

	if ver, err := d.queryIdentityU16(ctx, pixy.V2GetDeviceVer); err == nil {
		info.DeviceVer = ver
		ok[2] = true
	}

	if sta, err := d.queryIdentityU32(ctx, pixy.V2GetFuncSta); err == nil {
		info.FuncStatus = sta
		ok[3] = true
	}

	return info, ok
}

//nolint:wrapcheck // pixy parse errors are already domain-wrapped
func (d *Daemon) queryIdentityString(
	ctx context.Context,
	head pixy.V2Head,
) (string, error) { //nolint:erraudit // family-inheriting errorfamily.Wrap; a per-function concrete error type would add no errors.AsType consumer
	resp, err := d.v2Read(ctx, head)
	if err != nil {
		return "", withIdentityContext(
			errorfamily.Wrapf(err, errorfamily.Classify(err), "identity.string", "identity string %x", head),
			head,
		)
	}

	return pixy.ParseString(head, resp)
}

//nolint:wrapcheck // pixy parse errors are already domain-wrapped
func (d *Daemon) queryIdentityU16(
	ctx context.Context,
	head pixy.V2Head,
) (uint16, error) { //nolint:erraudit // family-inheriting errorfamily.Wrap; a per-function concrete error type would add no errors.AsType consumer
	resp, err := d.v2Read(ctx, head)
	if err != nil {
		return 0, withIdentityContext(
			errorfamily.Wrapf(err, errorfamily.Classify(err), "identity.u16", "identity u16 %x", head),
			head,
		)
	}

	return pixy.ParseU16(head, resp)
}

//nolint:wrapcheck // pixy parse errors are already domain-wrapped
func (d *Daemon) queryIdentityU32(
	ctx context.Context,
	head pixy.V2Head,
) (uint32, error) { //nolint:erraudit // family-inheriting errorfamily.Wrap; a per-function concrete error type would add no errors.AsType consumer
	resp, err := d.v2Read(ctx, head)
	if err != nil {
		return 0, withIdentityContext(
			errorfamily.Wrapf(err, errorfamily.Classify(err), "identity.u32", "identity u32 %x", head),
			head,
		)
	}

	return pixy.ParseU32(head, resp)
}

// withIdentityContext attaches the queried command head and the identity field
// name to a wrap error (the hid.go report_head style): a failed identity probe
// then names both the wire command and the `device` output field it feeds.
func withIdentityContext(err *errorfamily.Error, head pixy.V2Head) *errorfamily.Error {
	return err.WithContext("report_head", hidReportHead(head[:])).WithContext("field", identityFieldName(head))
}

// identityFieldName maps an identity head to the `device` output field its
// answer feeds (see formatIdentity), for the error `field` context.
func identityFieldName(head pixy.V2Head) string {
	switch head {
	case pixy.V2GetSN:
		return "sn"
	case pixy.V2GetVer:
		return "ver"
	case pixy.V2GetDeviceVer:
		return "devver"
	case pixy.V2GetFuncSta:
		return "func"
	default:
		return fmt.Sprintf("%x", head)
	}
}

// formatIdentity renders the answered identity fields as additional
// key=value tokens for the `device` command output. Fields that did not
// answer are omitted entirely - output stays stable on devices that ignore
// these heads.
func formatIdentity(info identityInfo, ok []bool) []string {
	tokens := make([]string, 0, identityQueryCount)

	if ok[0] {
		tokens = append(tokens, "sn="+info.Serial)
	}

	if ok[1] {
		tokens = append(tokens, fmt.Sprintf("ver=0x%04x", info.Version))
	}

	if ok[2] {
		tokens = append(tokens, fmt.Sprintf("devver=0x%04x", info.DeviceVer))
	}

	if ok[3] {
		tokens = append(tokens, fmt.Sprintf("func=0x%08x", info.FuncStatus))
	}

	return tokens
}
