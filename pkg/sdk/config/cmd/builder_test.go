// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package cmd

import (
	"io"
	"os"
	"strings"
	"testing"
)

type testConf struct {
	Name  string `default:"harp"`
	Count int    `default:"3"`
	Debug bool   `default:"false"`
}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	orig := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("unable to create pipe: %v", err)
	}
	os.Stdout = w
	done := make(chan string)
	go func() {
		btes, _ := io.ReadAll(r)
		done <- string(btes)
	}()
	fn()
	w.Close()
	os.Stdout = orig
	out := <-done
	return out
}

func Test_NewConfigCommand(t *testing.T) {
	cmd := NewConfigCommand(&testConf{}, "harp")
	if cmd.Use != "config" {
		t.Fatalf("unexpected root command: %s", cmd.Use)
	}
	subs := cmd.Commands()
	if len(subs) != 1 || subs[0].Use != "new" {
		t.Fatalf("unexpected subcommands: %+v", subs)
	}
	if subs[0].Flags().Lookup("env") == nil {
		t.Fatal("expected --env flag on config new")
	}
}

func Test_NewConfigCommand_Execute(t *testing.T) {
	t.Run("toml output", func(t *testing.T) {
		out := captureStdout(t, func() {
			cmd := NewConfigCommand(&testConf{}, "harp")
			cmd.SetArgs([]string{"new"})
			if err := cmd.Execute(); err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
		if !strings.Contains(out, "Name") || !strings.Contains(out, "harp") {
			t.Fatalf("expected TOML output, got %q", out)
		}
	})

	t.Run("env output", func(t *testing.T) {
		out := captureStdout(t, func() {
			cmd := NewConfigCommand(&testConf{}, "harp")
			cmd.SetArgs([]string{"new", "--env"})
			if err := cmd.Execute(); err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
		if !strings.Contains(out, `export HARP_NAME="harp"`) {
			t.Fatalf("expected env export output, got %q", out)
		}
		if !strings.Contains(out, `export HARP_COUNT="3"`) {
			t.Fatalf("expected env export output, got %q", out)
		}
	})
}
