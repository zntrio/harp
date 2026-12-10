// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package compression

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

// roundTripAlgorithms are supported by both NewReader and NewWriter.
var roundTripAlgorithms = []string{
	"gzip",
	"lzw", "lzw-msb",
	"lz4",
	"s2",
	"zlib",
	"flate",
	"lzma",
	"zstd",
}

func Test_NewReaderWriter_RoundTrip(t *testing.T) {
	data := []byte("compress this data so that it shrinks in size at all")
	for _, algo := range roundTripAlgorithms {
		t.Run(algo, func(t *testing.T) {
			var buf bytes.Buffer
			w, err := NewWriter(&buf, algo)
			if err != nil {
				t.Fatalf("NewWriter: unexpected error: %v", err)
			}
			if _, err := w.Write(data); err != nil {
				t.Fatalf("Write: unexpected error: %v", err)
			}
			if err := w.Close(); err != nil {
				t.Fatalf("Close: unexpected error: %v", err)
			}

			r, err := NewReader(&buf, algo)
			if err != nil {
				t.Fatalf("NewReader: unexpected error: %v", err)
			}
			got, err := io.ReadAll(r)
			if err != nil {
				t.Fatalf("ReadAll: unexpected error: %v", err)
			}
			if err := r.Close(); err != nil {
				t.Fatalf("Close: unexpected error: %v", err)
			}
			if !bytes.Equal(got, data) {
				t.Fatalf("round-trip mismatch: got %q, want %q", got, data)
			}
		})
	}
}

func Test_NewReader_Identity(t *testing.T) {
	r, err := NewReader(strings.NewReader("plain"), "identity")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	got, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(got) != "plain" {
		t.Fatalf("unexpected content: %s", got)
	}
}

func Test_NewReader_Normalization(t *testing.T) {
	var buf bytes.Buffer
	w, err := NewWriter(&buf, "GZIP")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := w.Write([]byte("hi")); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	r, err := NewReader(&buf, "  Gzip  ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	got, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(got) != "hi" {
		t.Fatalf("unexpected content: %s", got)
	}
}

func Test_NewReader_Unknown(t *testing.T) {
	if _, err := NewReader(strings.NewReader("x"), "brotli"); err == nil ||
		!strings.Contains(err.Error(), "unhandled compression algorithm") {
		t.Fatalf("expected unknown algorithm error, got %v", err)
	}
}

func Test_NewWriter_Unknown(t *testing.T) {
	if _, err := NewWriter(&bytes.Buffer{}, "brotli"); err == nil ||
		!strings.Contains(err.Error(), "unhandled compression algorithm") {
		t.Fatalf("expected unknown algorithm error, got %v", err)
	}
}

func Test_NewReader_InvalidInput(t *testing.T) {
	for _, algo := range []string{"gzip", "zlib", "lzma"} {
		t.Run(algo, func(t *testing.T) {
			_, err := NewReader(strings.NewReader("definitely not compressed"), algo)
			if err == nil || !strings.Contains(err.Error(), "unable to initialize") {
				t.Fatalf("expected init error, got %v", err)
			}
		})
	}
}
