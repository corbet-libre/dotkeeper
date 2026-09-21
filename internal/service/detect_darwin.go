// Copyright (C) 2026 Julian Corbet
// SPDX-License-Identifier: LGPL-3.0-only WITH LGPL-3.0-linking-exception

//go:build darwin

package service

// Detect returns launchd on macOS.
func Detect() (Manager, error) {
	return &Launchd{}, nil
}
