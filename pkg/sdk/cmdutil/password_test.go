// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package cmdutil

import (
	"strings"
	"syscall"
	"testing"

	"golang.org/x/term"
)

// Test_ReadSecret_NotTTY exercises the non-TTY error branch only; the TTY happy
// path requires a real terminal and is intentionally not covered.
func Test_ReadSecret_NotTTY(t *testing.T) {
	if term.IsTerminal(int(syscall.Stdin)) {
		t.Skip("stdin is a terminal; ReadSecret happy path is not testable here")
	}

	_, err := ReadSecret("passphrase", false)
	if err == nil || !strings.Contains(err.Error(), "unable to read secret") {
		t.Fatalf("expected read error, got %v", err)
	}
}
