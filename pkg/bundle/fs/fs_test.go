// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

//go:build go1.16

package fs

import (
	"io"
	"io/fs"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	bundlev1 "zntr.io/harp/v2/api/gen/go/harp/bundle/v1"
)

func Test_fileInfo_Gaps(t *testing.T) {
	mt := time.Date(2023, 6, 2, 9, 10, 16, 0, time.UTC)
	fi := &fileInfo{name: "x", size: 42, modTime: mt, mode: 0o644}
	assert.Equal(t, "x", fi.Name())
	assert.Equal(t, int64(42), fi.Size())
	assert.Equal(t, fs.FileMode(0o644), fi.Mode())
	assert.Equal(t, mt, fi.ModTime())
	assert.False(t, fi.IsDir())
	assert.Nil(t, fi.Sys())

	dir := &fileInfo{name: "d", mode: fs.ModeDir | 0o755}
	assert.True(t, dir.IsDir())
}

func Test_dirEntry_Gaps(t *testing.T) {
	mt := time.Now()
	fi := &fileInfo{name: "x", size: 1, modTime: mt, mode: 0o644}
	de := &dirEntry{fi: fi}
	assert.Equal(t, "x", de.Name())
	assert.False(t, de.IsDir())
	assert.Equal(t, fs.FileMode(0o644), de.Type())
	info, err := de.Info()
	assert.NoError(t, err)
	assert.Equal(t, fi, info)
}

func Test_directory_Gaps(t *testing.T) {
	mt := time.Now()
	sub := &directory{name: "sub", perm: 0o755, children: map[string]any{}}
	f := &file{name: "f", size: 10, mode: 0o444, modTime: mt}
	d := &directory{name: "dir", perm: 0o755, modTime: mt, children: map[string]any{
		"sub": sub,
		"f":   f,
		"int": 123, // unsupported child type, skipped by ReadDir
	}}

	t.Run("Stat", func(t *testing.T) {
		si, err := d.Stat()
		assert.NoError(t, err)
		assert.Equal(t, "dir", si.Name())
		assert.True(t, si.IsDir())
	})

	t.Run("Read is an error", func(t *testing.T) {
		_, err := d.Read(make([]byte, 4))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "is a directory")
	})

	t.Run("Close", func(t *testing.T) {
		assert.NoError(t, d.Close())
	})

	t.Run("ReadDir lists children", func(t *testing.T) {
		entries, err := d.ReadDir(-1)
		assert.NoError(t, err)
		assert.Len(t, entries, 2) // sub + f; the int child is skipped
	})

	t.Run("ReadDir over-limit returns EOF", func(t *testing.T) {
		_, err := d.ReadDir(10)
		assert.ErrorIs(t, err, io.EOF)
	})

	t.Run("ReadDir empty", func(t *testing.T) {
		empty := &directory{name: "empty", children: map[string]any{}}
		_, err := empty.ReadDir(-1)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "directory has no entry")
	})
}

func Test_file_Gaps(t *testing.T) {
	mt := time.Now()
	f := &file{name: "x", bodyReader: strings.NewReader("data"), size: 4, mode: 0o444, modTime: mt}

	t.Run("Stat", func(t *testing.T) {
		si, err := f.Stat()
		assert.NoError(t, err)
		assert.Equal(t, "x", si.Name())
		assert.Equal(t, int64(4), si.Size())
	})

	t.Run("Read", func(t *testing.T) {
		b := make([]byte, 10)
		n, err := f.Read(b)
		assert.NoError(t, err)
		assert.Equal(t, 4, n)
	})

	t.Run("Close then reuse", func(t *testing.T) {
		assert.NoError(t, f.Close())
		assert.True(t, f.closed)

		_, err := f.Stat()
		assert.ErrorIs(t, err, fs.ErrClosed)

		_, err = f.Read(make([]byte, 4))
		assert.ErrorIs(t, err, fs.ErrClosed)

		assert.ErrorIs(t, f.Close(), fs.ErrClosed)
	})

	t.Run("Read with nil body reader", func(t *testing.T) {
		f2 := &file{name: "y"} // not closed, but no body reader
		_, err := f2.Read(make([]byte, 4))
		assert.ErrorIs(t, err, fs.ErrClosed)
	})
}

func TestFromBundle_Gaps(t *testing.T) {
	t.Run("nil bundle", func(t *testing.T) {
		_, err := FromBundle(nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "nil bundle")
	})

	t.Run("nil package ignored", func(t *testing.T) {
		b := &bundlev1.Bundle{Packages: []*bundlev1.Package{nil}}
		bfs, err := FromBundle(b)
		assert.NoError(t, err)
		assert.NotNil(t, bfs)
	})
}
