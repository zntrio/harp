// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package cmdutil

import (
	"strings"
	"testing"
)

func Test_LongDesc(t *testing.T) {
	if got := LongDesc(""); got != "" {
		t.Fatalf("expected empty, got %q", got)
	}
	got := LongDesc("  line one\n  line two  ")
	if strings.Contains(got, "\n  line") {
		t.Fatalf("expected trimmed output, got %q", got)
	}
	if got == "" {
		t.Fatal("expected non-empty output")
	}
}

func Test_Examples(t *testing.T) {
	if got := Examples(""); got != "" {
		t.Fatalf("expected empty, got %q", got)
	}
	got := Examples("example one\nexample two")
	for line := range strings.SplitSeq(got, "\n") {
		if !strings.HasPrefix(line, Indentation) {
			t.Fatalf("expected indented line, got %q", line)
		}
	}
}
