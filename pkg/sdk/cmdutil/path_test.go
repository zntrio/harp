// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package cmdutil

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

func Test_Expand_NoTilde(t *testing.T) {
	got, err := Expand("some/relative/path")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "some/relative/path" {
		t.Fatalf("unexpected result: %q", got)
	}
}

func Test_Expand_Tilde(t *testing.T) {
	t.Setenv("HOME", "/fake/home")
	t.Setenv("HomeDrive", "")
	t.Setenv("HomePath", "")
	t.Setenv("UserProfile", "/fake/home")
	got, err := Expand("~/subdir")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := filepath.Join("/fake/home", "/subdir")
	if got != want && !strings.HasSuffix(got, "/subdir") {
		t.Fatalf("unexpected result: %q", got)
	}
	if !strings.HasPrefix(got, "/fake/home") {
		t.Fatalf("expected home prefix, got %q", got)
	}
}

func Test_Expand_NoHome(t *testing.T) {
	t.Setenv("HOME", "")
	t.Setenv("HomeDrive", "")
	t.Setenv("HomePath", "")
	t.Setenv("UserProfile", "")
	_, err := Expand("~/subdir")
	if !errors.Is(err, ErrNoHome) {
		t.Fatalf("expected ErrNoHome, got %v", err)
	}
}
