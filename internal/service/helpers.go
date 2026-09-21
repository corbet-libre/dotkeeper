// Copyright (C) 2026 Julian Corbet
// SPDX-License-Identifier: LGPL-3.0-only WITH LGPL-3.0-linking-exception

package service

import "strings"

// containsStr checks if s contains sub. Shared across platform implementations.
func containsStr(s, sub string) bool {
	return strings.Contains(s, sub)
}
