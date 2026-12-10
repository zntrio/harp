// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package hcl

import (
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// errReader fails every read.
type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, errors.New("boom") }

func TestParse_Gaps(t *testing.T) {
	t.Run("valid HCL native syntax", func(t *testing.T) {
		src := `package "app" {
	description = ""
	secrets = {
		"USER" = "value"
	}
}`
		cfg, err := Parse(strings.NewReader(src), "input", "hcl")
		assert.NoError(t, err)
		assert.NotNil(t, cfg)
		assert.Len(t, cfg.Packages, 1)
		assert.Equal(t, "app", cfg.Packages[0].Path)
	})

	t.Run("valid HCL JSON syntax", func(t *testing.T) {
		src := `{
  "package": {
    "app": {
      "description": "",
      "secrets": {
        "USER": "value"
      }
    }
  }
}`
		cfg, err := Parse(strings.NewReader(src), "input", "json")
		assert.NoError(t, err)
		assert.NotNil(t, cfg)
		assert.Len(t, cfg.Packages, 1)
	})

	t.Run("invalid syntax", func(t *testing.T) {
		_, err := Parse(strings.NewReader("{{{ not valid"), "input", "hcl")
		assert.Error(t, err)
	})

	t.Run("reader error", func(t *testing.T) {
		_, err := Parse(errReader{}, "input", "hcl")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to drain input reader")
	})
}
