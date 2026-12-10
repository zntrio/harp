// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package files

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
)

func sampleFS() fstest.MapFS {
	return fstest.MapFS{
		"dir/a.txt":     &fstest.MapFile{Data: []byte("x")},
		"dir/sub/b.txt": &fstest.MapFile{Data: []byte("y")},
		"file.txt":      &fstest.MapFile{Data: []byte("z")},
	}
}

func Test_Loader(t *testing.T) {
	fsys := sampleFS()

	t.Run("missing path", func(t *testing.T) {
		_, err := Loader(fsys, "missing")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to get file info")
	})

	t.Run("not a directory", func(t *testing.T) {
		_, err := Loader(fsys, "file.txt")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "only directory is supported")
	})

	t.Run("directory", func(t *testing.T) {
		l, err := Loader(fsys, "dir")
		assert.NoError(t, err)
		assert.NotNil(t, l)
	})
}

func Test_LoadDir(t *testing.T) {
	fsys := sampleFS()

	t.Run("invalid path", func(t *testing.T) {
		_, err := LoadDir(fsys, "../bad")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "is not a valid path")
	})

	t.Run("missing directory", func(t *testing.T) {
		_, err := LoadDir(fsys, "missing")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to walk directory")
	})

	t.Run("happy", func(t *testing.T) {
		result, err := LoadDir(fsys, "dir")
		assert.NoError(t, err)

		byName := map[string][]byte{}
		for _, f := range result {
			byName[f.Name] = f.Data
		}
		assert.Equal(t, []byte("x"), byName["a.txt"])
		assert.Equal(t, []byte("y"), byName["sub/b.txt"])
	})
}
