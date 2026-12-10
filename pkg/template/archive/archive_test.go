// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package archive

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"io"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
)

// tarNames extracts the entry names from a gzipped tar archive.
func tarNames(t *testing.T, data []byte) []string {
	t.Helper()
	gr, err := gzip.NewReader(bytes.NewReader(data))
	assert.NoError(t, err)
	tr := tar.NewReader(gr)
	var names []string
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		assert.NoError(t, err)
		names = append(names, h.Name)
	}
	return names
}

func sampleFS() fstest.MapFS {
	return fstest.MapFS{
		"root/a.txt": &fstest.MapFile{Data: []byte("hello")},
		"root/b.txt": &fstest.MapFile{Data: []byte("world")},
		"root/c.log": &fstest.MapFile{Data: []byte("log")},
	}
}

func Test_Options(t *testing.T) {
	t.Run("WithCreateRootPath", func(t *testing.T) {
		opts := &createOptions{}
		WithCreateRootPath("x")(opts)
		assert.Equal(t, "x", opts.rootPath)
	})

	t.Run("IncludeFiles", func(t *testing.T) {
		opts := &createOptions{}
		IncludeFiles("**/*.txt")(opts)
		assert.Equal(t, []string{"**/*.txt"}, opts.includeGlobs)
	})

	t.Run("ExcludeFiles sets excludeGlobs", func(t *testing.T) {
		opts := &createOptions{}
		ExcludeFiles("**/*.log")(opts)
		assert.Equal(t, []string{"**/*.log"}, opts.excludeGlobs)
		assert.Empty(t, opts.includeGlobs)
	})
}

func Test_Create_Errors(t *testing.T) {
	t.Run("nil fileSystem", func(t *testing.T) {
		err := Create(nil, &bytes.Buffer{})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "fileSystem is nil")
	})

	t.Run("nil writer", func(t *testing.T) {
		err := Create(sampleFS(), nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "output writer is nil")
	})

	t.Run("invalid root path", func(t *testing.T) {
		err := Create(sampleFS(), &bytes.Buffer{}, WithCreateRootPath("../bad"))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "is not a valid path")
	})

	t.Run("missing root", func(t *testing.T) {
		err := Create(sampleFS(), &bytes.Buffer{}, WithCreateRootPath("missing"))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to tar files")
	})

	t.Run("root is not a directory", func(t *testing.T) {
		err := Create(sampleFS(), &bytes.Buffer{}, WithCreateRootPath("root/a.txt"))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "root path must be a directory")
	})

	t.Run("invalid include glob", func(t *testing.T) {
		err := Create(sampleFS(), &bytes.Buffer{}, IncludeFiles("["))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "for inclusion")
	})

	t.Run("invalid exclude glob", func(t *testing.T) {
		err := Create(sampleFS(), &bytes.Buffer{}, ExcludeFiles("["))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "for exclusion")
	})
}

func Test_Create_Happy(t *testing.T) {
	t.Run("default includes everything under root", func(t *testing.T) {
		buf := &bytes.Buffer{}
		assert.NoError(t, Create(sampleFS(), buf, WithCreateRootPath("root")))
		names := tarNames(t, buf.Bytes())
		assert.Contains(t, names, "root/a.txt")
		assert.Contains(t, names, "root/b.txt")
		assert.Contains(t, names, "root/c.log")
	})

	t.Run("include filter narrows", func(t *testing.T) {
		buf := &bytes.Buffer{}
		assert.NoError(t, Create(sampleFS(), buf, WithCreateRootPath("root"), IncludeFiles("root/*.txt")))
		names := tarNames(t, buf.Bytes())
		assert.Contains(t, names, "root/a.txt")
		assert.NotContains(t, names, "root/c.log")
	})

	t.Run("exclude filter drops", func(t *testing.T) {
		buf := &bytes.Buffer{}
		assert.NoError(t, Create(sampleFS(), buf, WithCreateRootPath("root"), ExcludeFiles("root/*.log")))
		names := tarNames(t, buf.Bytes())
		assert.Contains(t, names, "root/a.txt")
		assert.NotContains(t, names, "root/c.log")
	})
}
