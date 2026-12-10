// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package encoding

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

var allEncodings = []string{
	"identity",
	"hex", "base16",
	"base32", "base32hex",
	"base62",
	"base64", "base64raw", "base64url", "base64urlraw",
	"base85",
}

func Test_NewReaderWriter_RoundTrip(t *testing.T) {
	data := []byte("the quick brown fox jumps over the lazy dog")
	for _, enc := range allEncodings {
		t.Run(enc, func(t *testing.T) {
			var buf bytes.Buffer
			w, err := NewWriter(&buf, enc)
			if err != nil {
				t.Fatalf("NewWriter: unexpected error: %v", err)
			}
			if _, err := w.Write(data); err != nil {
				t.Fatalf("Write: unexpected error: %v", err)
			}
			if err := w.Close(); err != nil {
				t.Fatalf("Close: unexpected error: %v", err)
			}

			r, err := NewReader(&buf, enc)
			if err != nil {
				t.Fatalf("NewReader: unexpected error: %v", err)
			}
			got, err := io.ReadAll(r)
			if err != nil {
				t.Fatalf("ReadAll: unexpected error: %v", err)
			}
			if !bytes.Equal(got, data) {
				t.Fatalf("round-trip mismatch: got %q, want %q", got, data)
			}
		})
	}
}

func Test_NewReader_Normalization(t *testing.T) {
	// Uppercase and surrounding whitespace must be normalized.
	r, err := NewReader(strings.NewReader("aGVsbG8="), "  BASE64  ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	got, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(got) != "hello" {
		t.Fatalf("unexpected content: %s", got)
	}
}

func Test_NewWriter_Normalization(t *testing.T) {
	var buf bytes.Buffer
	w, err := NewWriter(&buf, "  Hex  ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := w.Write([]byte("hi")); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if buf.String() != "6869" {
		t.Fatalf("unexpected encoded output: %s", buf.String())
	}
}

func Test_NewReader_Unknown(t *testing.T) {
	if _, err := NewReader(strings.NewReader("x"), "rot13"); err == nil ||
		!strings.Contains(err.Error(), "unhandled decoding strategy") {
		t.Fatalf("expected unknown strategy error, got %v", err)
	}
}

func Test_NewWriter_Unknown(t *testing.T) {
	if _, err := NewWriter(&bytes.Buffer{}, "rot13"); err == nil ||
		!strings.Contains(err.Error(), "unhandled encoding strategy") {
		t.Fatalf("expected unknown strategy error, got %v", err)
	}
}
