// Copyright (C) 2026 Julian Corbet
// SPDX-License-Identifier: LGPL-3.0-only WITH LGPL-3.0-linking-exception

//go:build linux

package service

// Detect returns systemd if available, cron otherwise (Alpine, Void, Gentoo).
func Detect() (Manager, error) {
	if isSystemd() {
		return &Systemd{}, nil
	}
	return &Cron{}, nil
}
