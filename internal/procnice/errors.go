// Copyright (C) 2026 Julian Corbet
// SPDX-License-Identifier: LGPL-3.0-only WITH LGPL-3.0-linking-exception

package procnice

import "errors"

var (
	errStdoutAlreadySet = errors.New("procnice: Stdout already set on cmd")
	errStderrAlreadySet = errors.New("procnice: Stderr already set on cmd")
)
