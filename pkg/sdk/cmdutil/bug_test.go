// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package cmdutil

import (
	"strings"
	"testing"
)

func Test_BugReport(t *testing.T) {
	report := BugReport()
	if !strings.Contains(report, bugHeader) {
		t.Fatal("expected the bug header in the report")
	}
	if !strings.Contains(report, bugFooter) {
		t.Fatal("expected the bug footer in the report")
	}
	if !strings.Contains(report, "go version") {
		t.Fatal("expected the go version section")
	}
}

func Test_firstLine(t *testing.T) {
	tests := []struct {
		name string
		in   []byte
		want string
	}{
		{name: "with newline", in: []byte("first\nsecond"), want: "first"},
		{name: "without newline", in: []byte("only"), want: "only"},
		{name: "empty", in: []byte(""), want: ""},
		{name: "leading newline", in: []byte("\nvalue"), want: "value"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := string(firstLine(tt.in)); got != tt.want {
				t.Fatalf("firstLine(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func Test_printCmdOut_Error(t *testing.T) {
	var buf strings.Builder
	printCmdOut(&buf, "pfx: ", "definitely-not-a-command-xyz-123")
	if buf.Len() != 0 {
		t.Fatalf("expected no output on command failure, got %q", buf.String())
	}
}

// Test_printGlibcVersion drives the helper directly; it is best-effort and
// ignores toolchain failures, so it is safe to invoke on any platform.
func Test_printGlibcVersion(t *testing.T) {
	var buf strings.Builder
	printGlibcVersion(&buf)
	// Output depends on the toolchain; we only assert it does not panic.
}

func Test_printGlibcVersion_UnwritableTempDir(t *testing.T) {
	// A temp dir that cannot exist makes the source write fail; the helper
	// must return quietly.
	t.Setenv("TMPDIR", "/nonexistent-dir-xyz")
	var buf strings.Builder
	printGlibcVersion(&buf)
	if buf.Len() != 0 {
		t.Fatalf("expected no output on write failure, got %q", buf.String())
	}
}
