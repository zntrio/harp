// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package fsutil

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/psanford/memfs"
)

// writeTarGz builds a tar.gz archive at path containing the given files.
func writeTarGz(t *testing.T, path string, files map[string]string) {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for name, content := range files {
		if err := tw.WriteHeader(&tar.Header{
			Name: name,
			Mode: 0o600,
			Size: int64(len(content)),
		}); err != nil {
			t.Fatalf("unable to write tar header: %v", err)
		}
		if _, err := tw.Write([]byte(content)); err != nil {
			t.Fatalf("unable to write tar content: %v", err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatalf("unable to close tar writer: %v", err)
	}
	if err := gz.Close(); err != nil {
		t.Fatalf("unable to close gzip writer: %v", err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o600); err != nil {
		t.Fatalf("unable to write archive: %v", err)
	}
}

func Test_From_Directory(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "hello.txt"), []byte("hello"), 0o600); err != nil {
		t.Fatalf("unable to write fixture: %v", err)
	}

	f, err := From(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	btes, err := fs.ReadFile(f, "hello.txt")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(btes) != "hello" {
		t.Fatalf("unexpected content: %s", btes)
	}
}

func Test_From_TarGz(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("archive handle is never closed (no Close API on fs.FS)")
	}

	dir := t.TempDir()
	archive := filepath.Join(dir, "bundle.tar.gz")
	writeTarGz(t, archive, map[string]string{
		"manifest.json": `{"kind":"Bundle"}`,
		"nested/x.txt":  "nested",
	})

	f, err := From(archive)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	btes, err := fs.ReadFile(f, "manifest.json")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(btes) != `{"kind":"Bundle"}` {
		t.Fatalf("unexpected content: %s", btes)
	}
	btes, err = fs.ReadFile(f, "nested/x.txt")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(btes) != "nested" {
		t.Fatalf("unexpected content: %s", btes)
	}
}

func Test_From_Unsupported(t *testing.T) {
	dir := t.TempDir()
	plain := filepath.Join(dir, "data.bin")
	if err := os.WriteFile(plain, []byte("x"), 0o600); err != nil {
		t.Fatalf("unable to write fixture: %v", err)
	}

	_, err := From(plain)
	if !errors.Is(err, ErrNotSupported) {
		t.Fatalf("expected ErrNotSupported, got %v", err)
	}
}

func Test_From_Missing(t *testing.T) {
	_, err := From(filepath.Join(t.TempDir(), "nope"))
	if err == nil || !strings.Contains(err.Error(), "unabe to retrieve file information") {
		t.Fatalf("expected missing path error, got %v", err)
	}
}

func Test_Dump(t *testing.T) {
	mem := memfs.New()
	if err := mem.MkdirAll("nested/deep", 0o750); err != nil {
		t.Fatalf("unable to create dirs: %v", err)
	}
	files := map[string]string{
		"nested/deep/y.txt": "deep",
	}
	for name, content := range files {
		if err := mem.WriteFile(name, []byte(content), 0o600); err != nil {
			t.Fatalf("unable to write file: %v", err)
		}
	}

	out := t.TempDir()
	if err := Dump(mem, out); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for name, content := range files {
		btes, err := os.ReadFile(filepath.Join(out, name))
		if err != nil {
			t.Fatalf("unable to read dumped file %q: %v", name, err)
		}
		if string(btes) != content {
			t.Fatalf("file %q = %q, want %q", name, btes, content)
		}
	}
}

// failingFS always fails on Open.
type failingFS struct{}

func (failingFS) Open(string) (fs.File, error) { return nil, errors.New("open failed") }

func Test_Dump_OpenError(t *testing.T) {
	// A root entry that is a file (not a dir) is walked first; make Open fail.
	if err := Dump(failingFS{}, t.TempDir()); err == nil {
		t.Fatal("expected error from failing filesystem")
	}
}

func Test_Dump_MkdirAllError(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("chmod permissions are not enforced on windows")
	}

	mem := memfs.New()
	if err := mem.MkdirAll("nested", 0o750); err != nil {
		t.Fatalf("unable to create dirs: %v", err)
	}
	if err := mem.WriteFile("nested/x.txt", []byte("x"), 0o600); err != nil {
		t.Fatalf("unable to write file: %v", err)
	}
	out := t.TempDir()
	// Make the output directory read-only so MkdirAll fails.
	if err := os.Chmod(out, 0o500); err != nil {
		t.Fatalf("unable to chmod: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(out, 0o700) })

	err := Dump(mem, out)
	if err == nil || !strings.Contains(err.Error(), "unable to create intermediate directories") {
		t.Fatalf("expected mkdir error, got %v", err)
	}
}

func Test_Dump_CreateError(t *testing.T) {
	mem := memfs.New()
	if err := mem.MkdirAll("nested", 0o750); err != nil {
		t.Fatalf("unable to create dirs: %v", err)
	}
	if err := mem.WriteFile("nested/x.txt", []byte("x"), 0o600); err != nil {
		t.Fatalf("unable to write file: %v", err)
	}
	out := t.TempDir()
	// Block the target path with a regular file so os.Create fails.
	if err := os.WriteFile(filepath.Join(out, "nested"), []byte("blocker"), 0o600); err != nil {
		t.Fatalf("unable to write blocker: %v", err)
	}

	err := Dump(mem, out)
	if err == nil || !strings.Contains(err.Error(), "unable to create the output file") {
		t.Fatalf("expected create error, got %v", err)
	}
}

// poisonFS lists a root directory but fails to open any file.
type poisonFS struct{}

func (poisonFS) Open(name string) (fs.File, error) {
	if name == "." {
		return &poisonDir{}, nil
	}
	return nil, errors.New("open failed")
}

type poisonDir struct{}

func (poisonDir) Stat() (fs.FileInfo, error) { return dirFileInfo{}, nil }
func (poisonDir) Read([]byte) (int, error)   { return 0, io.EOF }
func (poisonDir) Close() error               { return nil }
func (poisonDir) ReadDir(n int) ([]fs.DirEntry, error) {
	if n <= 0 {
		return []fs.DirEntry{poisonEntry{}}, nil
	}
	return nil, io.EOF
}

type poisonEntry struct{}

func (poisonEntry) Name() string               { return "x.txt" }
func (poisonEntry) IsDir() bool                { return false }
func (poisonEntry) Type() fs.FileMode          { return 0 }
func (poisonEntry) Info() (fs.FileInfo, error) { return dirFileInfo{}, nil }

func Test_Dump_SourceOpenError(t *testing.T) {
	err := Dump(poisonFS{}, t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "unable to open source file") {
		t.Fatalf("expected source open error, got %v", err)
	}
}

// readErrFS opens files but every read fails.
type readErrFS struct{}

func (readErrFS) Open(name string) (fs.File, error) {
	if name == "." {
		return &poisonDir{}, nil
	}
	return &readErrFile{}, nil
}

type readErrFile struct{}

func (readErrFile) Stat() (fs.FileInfo, error) { return dirFileInfo{}, nil }
func (readErrFile) Read([]byte) (int, error)   { return 0, errors.New("read failed") }
func (readErrFile) Close() error               { return nil }

type dirFileInfo struct{}

func (dirFileInfo) Name() string       { return "." }
func (dirFileInfo) Size() int64        { return 0 }
func (dirFileInfo) Mode() fs.FileMode  { return fs.ModeDir }
func (dirFileInfo) ModTime() time.Time { return time.Time{} }
func (dirFileInfo) IsDir() bool        { return true }
func (dirFileInfo) Sys() any           { return nil }

func Test_Dump_CopyError(t *testing.T) {
	err := Dump(readErrFS{}, t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "unable to copy content") {
		t.Fatalf("expected copy error, got %v", err)
	}
}
