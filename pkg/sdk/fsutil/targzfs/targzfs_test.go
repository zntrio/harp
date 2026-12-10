// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package targzfs

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// buildTarGz builds a gzip-compressed tar archive in memory.
func buildTarGz(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var raw bytes.Buffer
	tw := tar.NewWriter(&raw)
	for name, content := range files {
		hdr := &tar.Header{
			Name: name,
			Mode: 0o600,
			Size: int64(len(content)),
		}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatalf("unable to write tar header: %v", err)
		}
		if _, err := tw.Write([]byte(content)); err != nil {
			t.Fatalf("unable to write tar content: %v", err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatalf("unable to close tar writer: %v", err)
	}
	var gz bytes.Buffer
	zw := gzip.NewWriter(&gz)
	if _, err := zw.Write(raw.Bytes()); err != nil {
		t.Fatalf("unable to gzip: %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("unable to close gzip writer: %v", err)
	}
	return gz.Bytes()
}

type tarItem struct {
	name    string
	dir     bool
	content string
}

// buildTarGzOrdered builds a gzip-compressed tar archive preserving entry order.
func buildTarGzOrdered(t *testing.T, items []tarItem) []byte {
	t.Helper()
	var raw bytes.Buffer
	tw := tar.NewWriter(&raw)
	for _, item := range items {
		var hdr *tar.Header
		if item.dir {
			hdr = &tar.Header{Name: item.name, Mode: 0o755, Format: tar.FormatUSTAR, Typeflag: tar.TypeDir}
		} else {
			hdr = &tar.Header{Name: item.name, Mode: 0o600, Size: int64(len(item.content)), Format: tar.FormatUSTAR}
		}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatalf("unable to write tar header: %v", err)
		}
		if !item.dir {
			if _, err := tw.Write([]byte(item.content)); err != nil {
				t.Fatalf("unable to write tar content: %v", err)
			}
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatalf("unable to close tar writer: %v", err)
	}
	var gz bytes.Buffer
	zw := gzip.NewWriter(&gz)
	if _, err := zw.Write(raw.Bytes()); err != nil {
		t.Fatalf("unable to gzip: %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("unable to close gzip writer: %v", err)
	}
	return gz.Bytes()
}

// fileHeader builds a regular-file tar header.
func fileHeader(name, content string) *tar.Header {
	return &tar.Header{Name: name, Mode: 0o600, Size: int64(len(content)), Format: tar.FormatUSTAR}
}

// dirHeader builds a directory tar header.
func dirHeader(name string) *tar.Header {
	return &tar.Header{Name: name + "/", Mode: 0o755, Format: tar.FormatUSTAR, Typeflag: tar.TypeDir}
}

func Test_FromReader_Happy(t *testing.T) {
	archive := buildTarGzOrdered(t, []tarItem{
		{name: "a.txt", content: "AAA"},
		{name: "dir/", dir: true},
		{name: "dir/b.txt", content: "BBB"},
		{name: "dir/c.txt", content: "CCC"},
	})

	f, err := FromReader(bytes.NewReader(archive))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// ReadFile.
	btes, err := fs.ReadFile(f, "a.txt")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(btes) != "AAA" {
		t.Fatalf("unexpected content: %s", btes)
	}

	// Stat.
	fi, err := fs.Stat(f, "dir/b.txt")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if fi.Name() != "b.txt" || fi.IsDir() {
		t.Fatalf("unexpected fileinfo: %v", fi)
	}

	// ReadDir.
	entries, err := fs.ReadDir(f, "dir")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(entries))
	}

	// Glob.
	matches, err := f.(fs.GlobFS).Glob("dir/*.txt")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(matches) != 2 {
		t.Fatalf("expected 2 matches, got %d", len(matches))
	}

	// Sub.
	sub, err := f.(fs.SubFS).Sub("dir")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	btes, err = fs.ReadFile(sub, "b.txt")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(btes) != "BBB" {
		t.Fatalf("unexpected content: %s", btes)
	}

	// Open + Read a concrete file.
	of, err := f.Open("a.txt")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer of.Close()
	got, err := io.ReadAll(of)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(got) != "AAA" {
		t.Fatalf("unexpected content: %s", got)
	}
}

func Test_FromFile_Happy(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("archive handle is never closed (no Close API on fs.FS)")
	}

	dir := t.TempDir()
	archive := buildTarGz(t, map[string]string{"x.txt": "XXX"})
	path := filepath.Join(dir, "bundle.tar.gz")
	if err := os.WriteFile(path, archive, 0o600); err != nil {
		t.Fatalf("unable to write archive: %v", err)
	}

	f, err := FromFile(os.DirFS(filepath.Dir(path)), filepath.Base(path))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	btes, err := fs.ReadFile(f, "x.txt")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(btes) != "XXX" {
		t.Fatalf("unexpected content: %s", btes)
	}
}

func Test_FromReader_InvalidGzip(t *testing.T) {
	if _, err := FromReader(strings.NewReader("not a gzip archive")); err == nil ||
		!strings.Contains(err.Error(), "unable to open .tar.gz file") {
		t.Fatalf("expected gzip error, got %v", err)
	}
}

func Test_FromFile_Missing(t *testing.T) {
	dir := t.TempDir()
	if _, err := FromFile(os.DirFS(dir), "nope.tar.gz"); err == nil ||
		!strings.Contains(err.Error(), "unable to open archive") {
		t.Fatalf("expected open error, got %v", err)
	}
}

func Test_FromReader_TooManyFiles(t *testing.T) {
	orig := maxFileCount
	maxFileCount = 0
	t.Cleanup(func() { maxFileCount = orig })

	archive := buildTarGz(t, map[string]string{"a.txt": "A", "b.txt": "B"})
	if _, err := FromReader(bytes.NewReader(archive)); err == nil ||
		!strings.Contains(err.Error(), "too many files") {
		t.Fatalf("expected too-many-files error, got %v", err)
	}
}

func Test_FromReader_FileTooLarge(t *testing.T) {
	orig := maxFileSize
	maxFileSize = 1
	t.Cleanup(func() { maxFileSize = orig })

	archive := buildTarGz(t, map[string]string{"a.txt": "AAAA"})
	if _, err := FromReader(bytes.NewReader(archive)); err == nil ||
		!strings.Contains(err.Error(), "unable to copy file content to memory") {
		t.Fatalf("expected size-limit error, got %v", err)
	}
}

// newTestFs builds a tarGzFs with a file and a populated directory, for
// direct method exercises. rootEntry is set to the directory entry.
func newTestFs(t *testing.T) *tarGzFs {
	t.Helper()
	fileA := &tarEntry{h: fileHeader("a.txt", "AAA"), b: []byte("AAA")}
	dirB := &tarEntry{h: dirHeader("dir"), entries: []fs.DirEntry{
		&tarEntry{h: fileHeader("dir/b.txt", "BBB"), b: []byte("BBB")},
	}}
	return &tarGzFs{
		files: map[string]*tarEntry{
			"a.txt":     fileA,
			"dir":       dirB,
			"dir/b.txt": {h: fileHeader("dir/b.txt", "BBB"), b: []byte("BBB")},
		},
		rootEntries: []fs.DirEntry{fileA, dirB},
		rootEntry:   dirB,
	}
}

func Test_tarGzFs_Open(t *testing.T) {
	gzfs := newTestFs(t)

	// Open a file.
	f, err := gzfs.Open("a.txt")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if f == nil {
		t.Fatal("expected a file")
	}

	// Open a missing file.
	if _, err := gzfs.Open("missing.txt"); err == nil ||
		!strings.Contains(err.Error(), "file does not exist") {
		t.Fatalf("expected not-exist error, got %v", err)
	}

	// Open an invalid path.
	if _, err := gzfs.Open("/abs"); err == nil {
		t.Fatal("expected invalid path error")
	}
}

func Test_tarGzFs_ReadDir(t *testing.T) {
	gzfs := newTestFs(t)

	entries, err := gzfs.ReadDir("dir")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}

	// ReadDir on a file is invalid.
	if _, err := gzfs.ReadDir("a.txt"); err == nil {
		t.Fatal("expected readdir-on-file error")
	}
}

func Test_tarGzFs_ReadFile(t *testing.T) {
	gzfs := newTestFs(t)

	btes, err := gzfs.ReadFile("a.txt")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(btes) != "AAA" {
		t.Fatalf("unexpected content: %s", btes)
	}

	// ReadFile on a directory is invalid.
	if _, err := gzfs.ReadFile("dir"); err == nil {
		t.Fatal("expected readfile-on-dir error")
	}
}

func Test_tarGzFs_Stat(t *testing.T) {
	gzfs := newTestFs(t)

	fi, err := gzfs.Stat("a.txt")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if fi.Name() != "a.txt" {
		t.Fatalf("unexpected name: %s", fi.Name())
	}

	if _, err := gzfs.Stat("missing.txt"); err == nil {
		t.Fatal("expected not-exist error")
	}
}

func Test_tarGzFs_Glob(t *testing.T) {
	gzfs := newTestFs(t)

	matches, err := gzfs.Glob("a.txt")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(matches) != 1 {
		t.Fatalf("expected 1 match, got %d", len(matches))
	}

	// Invalid glob pattern.
	if _, err := gzfs.Glob("["); err == nil ||
		!strings.Contains(err.Error(), "unable to compile glob pattern") {
		t.Fatalf("expected compile error, got %v", err)
	}
}

func Test_tarGzFs_Sub(t *testing.T) {
	gzfs := newTestFs(t)

	sub, err := gzfs.Sub("dir")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	btes, err := fs.ReadFile(sub, "b.txt")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(btes) != "BBB" {
		t.Fatalf("unexpected content: %s", btes)
	}

	// Sub on a file is invalid.
	if _, err := gzfs.Sub("a.txt"); err == nil {
		t.Fatal("expected sub-on-file error")
	}

	// Sub a missing directory.
	if _, err := gzfs.Sub("missing"); err == nil {
		t.Fatal("expected sub-not-exist error")
	}
}

func Test_tarFile_ReadSeekClose(t *testing.T) {
	hdr := fileHeader("a.txt", "hello")
	tf := &tarFile{
		h: hdr, b: []byte("hello"),
		r: bytes.NewReader([]byte("hello")),
	}

	// Stat.
	fi, err := tf.Stat()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if fi.Name() != "a.txt" {
		t.Fatalf("unexpected name: %s", fi.Name())
	}

	// Read.
	buf := make([]byte, 3)
	n, err := tf.Read(buf)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n != 3 || string(buf[:n]) != "hel" {
		t.Fatalf("unexpected read: %d %q", n, buf[:n])
	}

	// Seek.
	pos, err := tf.Seek(0, io.SeekStart)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if pos != 0 {
		t.Fatalf("unexpected seek position: %d", pos)
	}

	// FileInfo delegates.
	if tf.Size() != int64(len("hello")) {
		t.Fatalf("unexpected size: %d", tf.Size())
	}
	if tf.Mode() != hdr.FileInfo().Mode() {
		t.Fatalf("unexpected mode")
	}
	if tf.ModTime().IsZero() {
		t.Log("modtime is zero epoch, as expected")
	}
	if tf.Sys() != nil {
		t.Fatalf("expected nil sys")
	}

	// Close is a no-op.
	if err := tf.Close(); err != nil {
		t.Fatalf("unexpected close error: %v", err)
	}
}

func Test_tarFile_DirectoryBranches(t *testing.T) {
	dirEntry := &tarEntry{h: fileHeader("dir/child.txt", "C"), b: []byte("C")}
	tf := &tarFile{
		h: dirHeader("dir"), entries: []fs.DirEntry{dirEntry},
		r: bytes.NewReader(nil),
	}

	// Read on a directory is invalid.
	if _, err := tf.Read(make([]byte, 1)); err == nil {
		t.Fatal("expected read-on-dir error")
	}

	// Seek on a directory is invalid.
	if _, err := tf.Seek(0, io.SeekStart); err == nil {
		t.Fatal("expected seek-on-dir error")
	}

	// ReadDir on a directory.
	entries, err := tf.ReadDir(1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}

	// Exhaust the directory.
	if _, err := tf.ReadDir(1); err != io.EOF {
		t.Fatalf("expected io.EOF, got %v", err)
	}

	// ReadDir with n greater than the remainder returns all remaining entries.
	dirEntry2 := &tarEntry{h: fileHeader("dir/child2.txt", "D"), b: []byte("D")}
	tf3 := &tarFile{
		h: dirHeader("dir"), entries: []fs.DirEntry{dirEntry, dirEntry2},
		r: bytes.NewReader(nil),
	}
	entries, err = tf3.ReadDir(10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(entries))
	}

	// ReadDir with n<=0 on an exhausted directory returns nil, nil.
	tf2 := &tarFile{
		h: dirHeader("dir"), entries: []fs.DirEntry{},
		r: bytes.NewReader(nil),
	}
	entries, err = tf2.ReadDir(-1)
	if err != nil || entries != nil {
		t.Fatalf("expected nil,nil got %v,%v", entries, err)
	}
}

func Test_tarEntry_Methods(t *testing.T) {
	e := &tarEntry{h: fileHeader("a.txt", "AAA"), b: []byte("AAA")}
	if e.Name() != "a.txt" {
		t.Fatalf("unexpected name: %s", e.Name())
	}
	if e.IsDir() {
		t.Fatal("expected a file")
	}
	if e.Type() != 0 {
		t.Fatalf("unexpected type: %v", e.Type())
	}
	if _, err := e.Info(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	d := &tarEntry{h: dirHeader("dir")}
	if !d.IsDir() {
		t.Fatal("expected a directory")
	}
}

func Test_rootFile_Methods(t *testing.T) {
	rf := &rootFile{}

	fi, err := rf.Stat()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if fi.Name() != "." || !fi.IsDir() {
		t.Fatalf("unexpected fileinfo: %v", fi)
	}
	if rf.Name() != "." || !rf.IsDir() || rf.Size() != 0 || rf.Sys() != nil {
		t.Fatal("unexpected rootFile properties")
	}
	if rf.Mode() != fs.ModeDir|0o755 {
		t.Fatalf("unexpected mode: %v", rf.Mode())
	}
	if !rf.ModTime().IsZero() {
		t.Fatal("expected zero modtime")
	}
	if _, err := rf.Read(make([]byte, 1)); err == nil {
		t.Fatal("expected read error on root")
	}
	if err := rf.Close(); err != nil {
		t.Fatalf("unexpected close error: %v", err)
	}
}

func Test_tarGzFs_OpenRootNoEntries(t *testing.T) {
	// rootEntry == nil exercises the rootFile branch.
	gzfs := &tarGzFs{files: map[string]*tarEntry{}, rootEntries: nil, rootEntry: nil}

	f, err := gzfs.Open(".")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := f.Stat(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	fi, err := gzfs.Stat(".")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if fi.Name() != "." {
		t.Fatalf("unexpected name: %s", fi.Name())
	}
}

// Test_FromReader_OpenRoot is a regression test: a filesystem built by
// FromReader leaves rootEntry nil while rootEntries is non-nil, so Open(".")
// must not dereference a nil pointer.
func Test_FromReader_OpenRoot(t *testing.T) {
	archive := buildTarGzOrdered(t, []tarItem{
		{name: "a.txt", content: "AAA"},
	})
	f, err := FromReader(bytes.NewReader(archive))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	root, err := f.Open(".")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := root.Stat(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := root.Close(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	fi, err := fs.Stat(f, ".")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !fi.IsDir() {
		t.Fatal("expected root to be a directory")
	}

	entries, err := fs.ReadDir(f, ".")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 root entry, got %d", len(entries))
	}
}

func Test_tarGzFs_DotShortcuts(t *testing.T) {
	gzfs := newTestFs(t)

	// Open(".") with a populated rootEntry returns a directory file.
	f, err := gzfs.Open(".")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := f.Stat(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// ReadDir(".").
	entries, err := gzfs.ReadDir(".")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("expected 2 root entries, got %d", len(entries))
	}

	// ReadFile(".") is invalid.
	if _, err := gzfs.ReadFile("."); err == nil {
		t.Fatal("expected readfile-on-root error")
	}

	// Stat(".") returns the root entry info.
	fi, err := gzfs.Stat(".")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !fi.IsDir() {
		t.Fatal("expected root to be a directory")
	}

	// Sub(".") returns the same filesystem.
	sub, err := gzfs.Sub(".")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sub == nil {
		t.Fatal("expected a sub filesystem")
	}
}
