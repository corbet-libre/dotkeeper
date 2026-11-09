// Copyright (C) 2026 Julian Corbet
// SPDX-License-Identifier: LGPL-3.0-only WITH LGPL-3.0-linking-exception

//go:build !darwin && !windows

package service

import (
	"testing"

	"git.corbet.ch/corbet-libre/dotkeeper/internal/testutil"
)

// Golden file tests snapshot the exact output of service unit generation.
// Any accidental format change breaks the golden file.
//
// To update golden files after intentional changes:
//   go test -update ./internal/service/
//
// To add a new golden test:
//   1. Write a TestGolden* function below
//   2. Run: go test -update -run TestGoldenNewTest ./internal/service/
//   3. Review the generated .golden file
//   4. Commit both the test and the golden file

// --- Systemd unit golden tests ---
// These test the string format without actually calling systemctl.

func TestGoldenSystemdSyncthingUnit(t *testing.T) {
	// Snapshot the production template (not a duplicated literal)
	// so template drift fails this test.
	testutil.GoldenCheck(t, "systemd_syncthing_unit", syncthingUnitContent("/usr/local/bin/dotkeeper"))
}
