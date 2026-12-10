// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package hocon

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestHoconUnmarshal(t *testing.T) {
	parser := &Parser{}
	sample := `play {
	server {
		dir = ${?user.dir}

		# HTTP configuration
		http {
			port = 9001
			port = ${?PLAY_HTTP_PORT}
			port = ${?http.port}
		}
	}
}`

	var input any
	if err := parser.Unmarshal([]byte(sample), &input); err != nil {
		t.Fatalf("parser should not have thrown an error: %v", err)
	}

	if input == nil {
		t.Error("there should be information parsed but its nil")
	}

	inputMap := input.(map[string]any)
	item := inputMap["play"]
	if len(item.(map[string]any)) <= 0 {
		t.Error("there should be at least one item defined in the parsed file, but none found")
	}
}

func TestParser_Unmarshal_Arrays(t *testing.T) {
	sample := `list = [1, "two", {nested = "yes"}]
	empty = {}`

	var input any
	require.NoError(t, (&Parser{}).Unmarshal([]byte(sample), &input))

	m := input.(map[string]any)
	list, ok := m["list"].([]any)
	require.True(t, ok)
	require.Len(t, list, 3)

	obj, ok := list[2].(map[string]any)
	require.True(t, ok)
	require.Equal(t, "yes", obj["nested"])
}

func TestParser_Unmarshal_DecodeError(t *testing.T) {
	var input int
	err := (&Parser{}).Unmarshal([]byte(`a = "b"`), &input)
	require.Error(t, err)
}

func TestHoconIncludeCallback_Gaps(t *testing.T) {
	dir := t.TempDir()

	t.Run("no matching file", func(t *testing.T) {
		root := hoconIncludeCallback(filepath.Join(dir, "nonexistent-xyz.conf"))
		require.NotNil(t, root)
	})

	t.Run("bad glob pattern", func(t *testing.T) {
		root := hoconIncludeCallback("a[")
		require.Nil(t, root)
	})

	t.Run("included file", func(t *testing.T) {
		incPath := filepath.Join(dir, "inc.conf")
		require.NoError(t, os.WriteFile(incPath, []byte(`foo = "bar"`), 0o600))

		root := hoconIncludeCallback(incPath)
		require.NotNil(t, root)
	})

	t.Run("unreadable file", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("chmod permissions are not enforced on windows")
		}
		badPath := filepath.Join(dir, "bad.conf")
		require.NoError(t, os.WriteFile(badPath, []byte(`x = "y"`), 0o600))
		require.NoError(t, os.Chmod(badPath, 0o000))
		t.Cleanup(func() { _ = os.Chmod(badPath, 0o600) })

		root := hoconIncludeCallback(badPath)
		require.Nil(t, root)
	})
}

func TestParser_Unmarshal_Include(t *testing.T) {
	dir := t.TempDir()
	incPath := filepath.Join(dir, "inc.conf")
	require.NoError(t, os.WriteFile(incPath, []byte(`foo = "bar"`), 0o600))

	sample := "include \"" + filepath.ToSlash(incPath) + "\"\nbar = \"baz\""
	var input any
	require.NoError(t, (&Parser{}).Unmarshal([]byte(sample), &input))

	m := input.(map[string]any)
	require.Equal(t, "baz", m["bar"])
	require.Equal(t, "bar", m["foo"])
}

func FuzzUnmarshal(f *testing.F) {
	f.Add([]byte(`play {
	server {
		dir = "/tmp"
	}
}`))
	f.Fuzz(func(t *testing.T, in []byte) {
		var p Parser
		var v any
		_ = p.Unmarshal(in, &v)
	})
}
