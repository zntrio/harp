// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type dbConf struct {
	Host    string `default:"localhost"`
	Port    int    `default:"5432"`
	Timeout int    `default:"30"`
}

func Test_Load(t *testing.T) {
	// NOTE: viper is a process-wide singleton; subtests are ordered so the
	// no-file case runs before any config file is registered.
	t.Run("defaults applied without file", func(t *testing.T) {
		var conf dbConf
		if err := Load(&conf, "HARPTEST", ""); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if conf.Host != "localhost" || conf.Port != 5432 || conf.Timeout != 30 {
			t.Fatalf("defaults not applied: %+v", conf)
		}
	})

	dir := t.TempDir()

	t.Run("config file overrides defaults", func(t *testing.T) {
		path := filepath.Join(dir, "config.yaml")
		content := "host: example.com\nport: 1234\n"
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatalf("unable to write fixture: %v", err)
		}
		var conf dbConf
		if err := Load(&conf, "HARPTEST", path); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if conf.Host != "example.com" || conf.Port != 1234 {
			t.Fatalf("file values not applied: %+v", conf)
		}
		if conf.Timeout != 30 {
			t.Fatalf("default value lost: %+v", conf)
		}
	})

	t.Run("missing file", func(t *testing.T) {
		var conf dbConf
		err := Load(&conf, "HARPTEST", filepath.Join(dir, "nope.yaml"))
		if err == nil || !strings.Contains(err.Error(), "unable to open non-existing file") {
			t.Fatalf("expected missing file error, got %v", err)
		}
	})

	t.Run("malformed file", func(t *testing.T) {
		path := filepath.Join(dir, "broken.yaml")
		content := "host: [unclosed\n  :::\n"
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatalf("unable to write fixture: %v", err)
		}
		var conf dbConf
		err := Load(&conf, "HARPTEST", path)
		if err == nil || !strings.Contains(err.Error(), "unable to decode config file") {
			t.Fatalf("expected decode error, got %v", err)
		}
	})
}
