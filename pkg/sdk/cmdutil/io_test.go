// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package cmdutil

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func Test_Reader_File(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "input.txt")
	if err := os.WriteFile(path, []byte("file content"), 0o600); err != nil {
		t.Fatalf("unable to write fixture: %v", err)
	}

	reader, err := Reader(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Close the reader: the file handle belongs to the caller.
	defer reader.Close()
	btes, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(btes) != "file content" {
		t.Fatalf("unexpected content: %s", btes)
	}
}

func Test_Reader_Missing(t *testing.T) {
	if _, err := Reader(filepath.Join(t.TempDir(), "nope.txt")); err == nil ||
		!strings.Contains(err.Error(), "unable to open") {
		t.Fatalf("expected open error, got %v", err)
	}
}

func Test_Reader_Stdin(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("unable to create pipe: %v", err)
	}
	orig := os.Stdin
	os.Stdin = r
	t.Cleanup(func() {
		os.Stdin = orig
		_ = r.Close()
		_ = w.Close()
	})

	if _, err := w.Write([]byte("piped input")); err != nil {
		t.Fatalf("unable to write pipe: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("unable to close pipe writer: %v", err)
	}

	reader, err := Reader("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	btes, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(btes) != "piped input" {
		t.Fatalf("unexpected content: %s", btes)
	}
}

func Test_Reader_CharDevice(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("char device stdin branch is unix-only")
	}
	f, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatalf("unable to open devnull: %v", err)
	}
	orig := os.Stdin
	os.Stdin = f
	t.Cleanup(func() {
		os.Stdin = orig
		_ = f.Close()
	})

	_, err = Reader("")
	if err == nil || !strings.Contains(err.Error(), "nothing seems readable") {
		t.Fatalf("expected char-device error, got %v", err)
	}
}

func Test_LineReader_File(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "lines.txt")
	if err := os.WriteFile(path, []byte("line one\nline two\nline three\n"), 0o600); err != nil {
		t.Fatalf("unable to write fixture: %v", err)
	}

	lines, err := LineReader(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(lines) != 3 {
		t.Fatalf("expected 3 lines, got %d", len(lines))
	}
	if lines[0] != "line one" || lines[2] != "line three" {
		t.Fatalf("unexpected lines: %v", lines)
	}
}

func Test_LineReader_Error(t *testing.T) {
	if _, err := LineReader(filepath.Join(t.TempDir(), "nope.txt")); err == nil ||
		!strings.Contains(err.Error(), "unable to initialize a content reader") {
		t.Fatalf("expected init error, got %v", err)
	}
}

func Test_Writer_Stdout(t *testing.T) {
	w, err := Writer("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if w != io.WriteCloser(os.Stdout) {
		t.Fatal("expected stdout writer")
	}
}

func Test_Writer_File(t *testing.T) {
	path := filepath.Join(t.TempDir(), "output.txt")
	w, err := Writer(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := w.Write([]byte("written")); err != nil {
		t.Fatalf("unable to write: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("unable to close: %v", err)
	}
	btes, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("unable to read back: %v", err)
	}
	if string(btes) != "written" {
		t.Fatalf("unexpected content: %s", btes)
	}
}

func Test_Writer_Excl(t *testing.T) {
	path := filepath.Join(t.TempDir(), "exists.txt")
	if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
		t.Fatalf("unable to write fixture: %v", err)
	}
	if _, err := Writer(path); err == nil || !strings.Contains(err.Error(), "unable to open") {
		t.Fatalf("expected O_EXCL error, got %v", err)
	}
}

type blockReader struct {
	ch chan struct{}
}

func (r blockReader) Read([]byte) (int, error) {
	<-r.ch
	return 0, nil
}

func Test_TimeoutReader_Happy(t *testing.T) {
	reader := NewTimeoutReader(strings.NewReader("quick"), time.Second)
	btes, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(btes) != "quick" {
		t.Fatalf("unexpected content: %s", btes)
	}
}

func Test_TimeoutReader_Timeout(t *testing.T) {
	reader := NewTimeoutReader(blockReader{ch: make(chan struct{})}, 10*time.Millisecond)
	_, err := reader.Read(make([]byte, 16))
	if err == nil || !strings.Contains(err.Error(), "Reader timeout") {
		t.Fatalf("expected timeout error, got %v", err)
	}
}

func Test_ClosedWriter(t *testing.T) {
	w := NewClosedWriter()
	if _, err := w.Write([]byte("x")); err != io.EOF {
		t.Fatalf("expected io.EOF, got %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("unexpected close error: %v", err)
	}
}

func Test_FileReader(t *testing.T) {
	path := filepath.Join(t.TempDir(), "fr.txt")
	if err := os.WriteFile(path, []byte("lazy"), 0o600); err != nil {
		t.Fatalf("unable to write fixture: %v", err)
	}

	fn := FileReader(path)
	reader, err := fn(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Close the reader when closable.
	defer func() {
		if c, ok := reader.(io.Closer); ok {
			_ = c.Close()
		}
	}()
	btes, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(btes) != "lazy" {
		t.Fatalf("unexpected content: %s", btes)
	}

	// Error branch.
	missing := FileReader(filepath.Join(t.TempDir(), "nope.txt"))
	if _, err := missing(context.Background()); err == nil ||
		!strings.Contains(err.Error(), "unable to open file") {
		t.Fatalf("expected open error, got %v", err)
	}
}

func Test_FileWriter(t *testing.T) {
	path := filepath.Join(t.TempDir(), "fw.txt")
	fn := FileWriter(path)
	w, err := fn(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Close the writer when closable.
	defer func() {
		if c, ok := w.(io.Closer); ok {
			_ = c.Close()
		}
	}()
	if _, err := w.Write([]byte("lazy write")); err != nil {
		t.Fatalf("unable to write: %v", err)
	}

	// Error branch: the file now exists, O_EXCL fails.
	if _, err := fn(context.Background()); err == nil ||
		!strings.Contains(err.Error(), "unable to open file") {
		t.Fatalf("expected open error, got %v", err)
	}
}

func Test_StdoutWriter(t *testing.T) {
	fn := StdoutWriter()
	w, err := fn(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if w != io.Writer(os.Stdout) {
		t.Fatal("expected stdout writer")
	}
}

func Test_DiscardWriter(t *testing.T) {
	fn := DiscardWriter()
	w, err := fn(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if w != io.Writer(io.Discard) {
		t.Fatal("expected discard writer")
	}
}

func Test_DirectWriter(t *testing.T) {
	buf := &strings.Builder{}
	fn := DirectWriter(buf)
	w, err := fn(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if w != io.Writer(buf) {
		t.Fatal("expected the given writer")
	}
}
