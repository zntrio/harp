// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package ioutil

import (
	"bytes"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
)

type errWriter struct{}

func (errWriter) Write([]byte) (int, error) { return 0, errors.New("boom") }

type errReader struct {
	data []byte
}

func (r *errReader) Read(p []byte) (int, error) {
	if len(r.data) == 0 {
		return 0, errors.New("boom")
	}
	n := copy(p, r.data)
	r.data = r.data[n:]
	return n, nil
}

func Test_LimitCopy(t *testing.T) {
	pageSize := uint64(os.Getpagesize())

	tests := []struct {
		name        string
		src         io.Reader
		dst         io.Writer
		maxSize     uint64
		wantWritten uint64
		wantErr     error
	}{
		{
			name:        "empty input",
			src:         strings.NewReader(""),
			maxSize:     100,
			wantWritten: 0,
		},
		{
			name:        "under limit",
			src:         strings.NewReader(strings.Repeat("a", 100)),
			maxSize:     pageSize * 2,
			wantWritten: 100,
		},
		{
			name:        "exact limit",
			src:         strings.NewReader(strings.Repeat("a", int(pageSize))),
			maxSize:     pageSize,
			wantWritten: pageSize,
		},
		{
			name:        "over limit",
			src:         strings.NewReader(strings.Repeat("a", int(pageSize)+1)),
			maxSize:     pageSize,
			wantWritten: pageSize + 1,
			wantErr:     ErrTruncatedCopy,
		},
		{
			name:        "multi chunk under limit",
			src:         strings.NewReader(strings.Repeat("a", int(pageSize*2+7))),
			maxSize:     pageSize * 4,
			wantWritten: pageSize*2 + 7,
		},
		{
			name:        "multi chunk over limit",
			src:         strings.NewReader(strings.Repeat("a", int(pageSize*2+7))),
			maxSize:     pageSize * 2,
			wantWritten: pageSize*2 + 7,
			wantErr:     ErrTruncatedCopy,
		},
		{
			name:    "writer error",
			src:     strings.NewReader("hello"),
			dst:     errWriter{},
			maxSize: 100,
		},
		{
			name:    "reader error",
			src:     &errReader{data: []byte("hello")},
			maxSize: 100,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dst := tt.dst
			if dst == nil {
				dst = &bytes.Buffer{}
			}
			got, err := LimitCopy(dst, tt.src, tt.maxSize)
			if tt.name == "writer error" || tt.name == "reader error" {
				if err == nil || !strings.Contains(err.Error(), "unable to stream source data to destination") {
					t.Fatalf("expected wrapped stream error, got %v", err)
				}
				return
			}
			if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}
			if tt.wantErr == nil && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.wantWritten {
				t.Fatalf("written = %d, want %d", got, tt.wantWritten)
			}
		})
	}
}

func Test_LimitCopy_NilArguments(t *testing.T) {
	if _, err := LimitCopy(nil, strings.NewReader("x"), 10); err == nil {
		t.Fatal("expected error with nil writer")
	}
	if _, err := LimitCopy(&bytes.Buffer{}, nil, 10); err == nil {
		t.Fatal("expected error with nil reader")
	}
}

func Test_NopCloserWriter(t *testing.T) {
	buf := &bytes.Buffer{}
	w := NopCloserWriter(buf)
	n, err := w.Write([]byte("hello"))
	if err != nil {
		t.Fatalf("unexpected write error: %v", err)
	}
	if n != 5 {
		t.Fatalf("n = %d, want 5", n)
	}
	if buf.String() != "hello" {
		t.Fatalf("buffer = %q, want %q", buf.String(), "hello")
	}
	if err := w.Close(); err != nil {
		t.Fatalf("unexpected close error: %v", err)
	}
}
