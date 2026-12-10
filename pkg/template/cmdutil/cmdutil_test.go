// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package cmdutil

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
)

func Test_Files(t *testing.T) {
	fsys := fstest.MapFS{
		"dir/a.txt": &fstest.MapFile{Data: []byte("x")},
		"dir/b.txt": &fstest.MapFile{Data: []byte("y")},
		"file.txt":  &fstest.MapFile{Data: []byte("z")},
	}

	t.Run("nil fileSystem", func(t *testing.T) {
		_, err := Files(nil, "dir")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "without a default filesystem")
	})

	t.Run("missing path", func(t *testing.T) {
		_, err := Files(fsys, "missing")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to process files")
	})

	t.Run("not a directory", func(t *testing.T) {
		_, err := Files(fsys, "file.txt")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to process files")
	})

	t.Run("happy", func(t *testing.T) {
		fl, err := Files(fsys, "dir")
		assert.NoError(t, err)
		assert.Contains(t, fl, "a.txt")
		assert.Contains(t, fl, "b.txt")
	})
}

func Test_GetFileType(t *testing.T) {
	assert.Equal(t, "yaml", getFileType("file.yaml", ""))
	assert.Equal(t, "json", getFileType("file.yaml", "json")) // override
	assert.Equal(t, "yaml", getFileType("-", ""))             // stdin
	assert.Equal(t, "file", getFileType("file", ""))          // no extension
	assert.Equal(t, "json", getFileType("dir/file.json", ""))
}

func Test_MergeValues_Set(t *testing.T) {
	t.Run("--set", func(t *testing.T) {
		opts := &ValueOptions{Values: []string{"foo=bar"}}
		out, err := opts.MergeValues()
		assert.NoError(t, err)
		assert.Equal(t, "bar", out["foo"])
	})

	t.Run("--set nested", func(t *testing.T) {
		opts := &ValueOptions{Values: []string{"a.b=c"}}
		out, err := opts.MergeValues()
		assert.NoError(t, err)
		assert.NotNil(t, out["a"])
	})

	t.Run("--set invalid", func(t *testing.T) {
		opts := &ValueOptions{Values: []string{"invalid"}}
		_, err := opts.MergeValues()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed parsing --set data")
	})

	t.Run("--set-string", func(t *testing.T) {
		opts := &ValueOptions{StringValues: []string{"foo=123"}}
		out, err := opts.MergeValues()
		assert.NoError(t, err)
		assert.Equal(t, "123", out["foo"])
	})

	t.Run("--set-string invalid", func(t *testing.T) {
		opts := &ValueOptions{StringValues: []string{"invalid"}}
		_, err := opts.MergeValues()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed parsing --set-string data")
	})
}

func Test_MergeValues_File(t *testing.T) {
	dir := t.TempDir()

	t.Run("--set-file", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("path spec parsing does not support windows drive-letter paths")
		}
		target := filepath.Join(dir, "secret.txt")
		assert.NoError(t, os.WriteFile(target, []byte("s3cr3t"), 0o600))

		opts := &ValueOptions{FileValues: []string{"token=" + target}}
		out, err := opts.MergeValues()
		assert.NoError(t, err)
		assert.Equal(t, "s3cr3t", out["token"])
	})

	t.Run("--set-file invalid", func(t *testing.T) {
		opts := &ValueOptions{FileValues: []string{"invalid"}}
		_, err := opts.MergeValues()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed parsing --set-file data")
	})

	t.Run("--values yaml file", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("path spec parsing does not support windows drive-letter paths")
		}
		vfile := filepath.Join(dir, "values.yaml")
		assert.NoError(t, os.WriteFile(vfile, []byte("foo: bar\nnested:\n  key: val\n"), 0o600))

		opts := &ValueOptions{ValueFiles: []string{vfile}}
		out, err := opts.MergeValues()
		assert.NoError(t, err)
		assert.Equal(t, "bar", out["foo"])
		assert.NotNil(t, out["nested"])
	})

	t.Run("--values missing file", func(t *testing.T) {
		opts := &ValueOptions{ValueFiles: []string{filepath.Join(dir, "missing.yaml")}}
		_, err := opts.MergeValues()
		assert.Error(t, err)
	})

	t.Run("--values with type override", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("path spec parsing does not support windows drive-letter paths")
		}
		jfile := filepath.Join(dir, "values.json")
		assert.NoError(t, os.WriteFile(jfile, []byte(`{"foo": "bar"}`), 0o600))

		opts := &ValueOptions{ValueFiles: []string{jfile + ":json"}}
		out, err := opts.MergeValues()
		assert.NoError(t, err)
		assert.Equal(t, "bar", out["foo"])
	})
}

func Test_mergeMaps_Recursive(t *testing.T) {
	a := map[string]any{"x": map[string]any{"k1": "v1"}}
	b := map[string]any{"x": map[string]any{"k2": "v2"}}
	out := mergeMaps(a, b)
	x, ok := out["x"].(map[string]any)
	assert.True(t, ok)
	assert.Equal(t, "v1", x["k1"])
	assert.Equal(t, "v2", x["k2"])
}

func Test_processFilePath_Prefix(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("path spec parsing does not support windows drive-letter paths")
	}

	dir := t.TempDir()
	vfile := filepath.Join(dir, "values.yaml")
	assert.NoError(t, os.WriteFile(vfile, []byte("foo: bar\n"), 0o600))

	currentMap := map[string]any{}
	err := processFilePath(dir, vfile+":yaml:myprefix", &currentMap)
	assert.NoError(t, err)
	nested, ok := currentMap["myprefix"].(map[string]any)
	assert.True(t, ok)
	assert.Equal(t, "bar", nested["foo"])
}
