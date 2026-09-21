// Copyright (C) 2026 Julian Corbet
// SPDX-License-Identifier: LGPL-3.0-only WITH LGPL-3.0-linking-exception

//go:build windows

package service

// Detect returns Task Scheduler on Windows.
func Detect() (Manager, error) {
	return &WinTaskSched{}, nil
}
