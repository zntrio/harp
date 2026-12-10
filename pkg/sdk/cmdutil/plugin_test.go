// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package cmdutil

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// fakePluginHandler is a PluginHandler stub so HandlePluginCommand can be
// exercised without invoking syscall.Exec (which would replace the test process).
type fakePluginHandler struct {
	lookupPath  string
	lookupFound bool
	executed    bool
	execErr     error
}

func (h *fakePluginHandler) Lookup(string) (string, bool) { return h.lookupPath, h.lookupFound }

func (h *fakePluginHandler) Execute(string, []string, []string) error {
	h.executed = true
	return h.execErr
}

func Test_NewDefaultPluginHandler(t *testing.T) {
	h := NewDefaultPluginHandler([]string{"harp"})
	if h == nil {
		t.Fatal("expected a handler")
	}
	if len(h.ValidPrefixes) != 1 || h.ValidPrefixes[0] != "harp" {
		t.Fatalf("unexpected prefixes: %v", h.ValidPrefixes)
	}
}

func Test_DefaultPluginHandler_Lookup(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("PATH lookup semantics differ on windows")
	}

	dir := t.TempDir()
	execPath := filepath.Join(dir, "harp-testplugin")
	if err := os.WriteFile(execPath, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatalf("unable to write executable: %v", err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	h := NewDefaultPluginHandler([]string{"harp"})
	path, found := h.Lookup("testplugin")
	if !found {
		t.Fatal("expected to find the plugin")
	}
	if path == "" {
		t.Fatal("expected a non-empty path")
	}

	// Missing plugin.
	if _, found := h.Lookup("definitely-not-a-real-plugin-xyz"); found {
		t.Fatal("expected not to find a missing plugin")
	}
}

func Test_HandlePluginCommand_Found(t *testing.T) {
	h := &fakePluginHandler{lookupPath: "/usr/bin/harp-fake", lookupFound: true}
	err := HandlePluginCommand(h, []string{"fake", "extra"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !h.executed {
		t.Fatal("expected Execute to be called")
	}
}

func Test_HandlePluginCommand_ExecuteError(t *testing.T) {
	h := &fakePluginHandler{lookupPath: "/usr/bin/harp-fake", lookupFound: true, execErr: errors.New("boom")}
	err := HandlePluginCommand(h, []string{"fake"})
	if err == nil {
		t.Fatal("expected an error")
	}
	if !h.executed {
		t.Fatal("expected Execute to be called")
	}
}

func Test_HandlePluginCommand_NotFound(t *testing.T) {
	h := &fakePluginHandler{lookupFound: false}
	err := HandlePluginCommand(h, []string{"nomatch"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if h.executed {
		t.Fatal("expected Execute not to be called")
	}
}

func Test_HandlePluginCommand_FlagBreak(t *testing.T) {
	h := &fakePluginHandler{lookupFound: true}
	// A leading "-" flag breaks arg collection, leaving nothing to look up.
	err := HandlePluginCommand(h, []string{"-flag", "fake"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if h.executed {
		t.Fatal("expected Execute not to be called")
	}
}
