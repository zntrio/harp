// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package hcl2

import (
	"testing"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/stretchr/testify/require"
)

// wrappedBody hides the concrete body type from convertFile's assertion.
type wrappedBody struct {
	*hclsyntax.Body
}

func TestParser_Unmarshal_Happy(t *testing.T) {
	src := `
name = "test"
count = 3
obj = {
	a = "b"
	n = 1
}
list = ["x", "y"]
resource "web" {
	port = 80
}
resource "web" {
	port = 443
}
resource "web" {
	port = 8080
}
`
	var input any
	require.NoError(t, (&Parser{}).Unmarshal([]byte(src), &input))

	m := input.(map[string]any)
	require.Equal(t, "test", m["name"])
	require.Equal(t, float64(3), m["count"])

	obj, ok := m["obj"].(map[string]any)
	require.True(t, ok)
	require.Equal(t, "b", obj["a"])

	list, ok := m["list"].([]any)
	require.True(t, ok)
	require.Len(t, list, 2)

	res, ok := m["resource"].(map[string]any)
	require.True(t, ok)
	web, ok := res["web"].([]any)
	require.True(t, ok)
	require.Len(t, web, 3)
}

func TestParser_Unmarshal_ParseError(t *testing.T) {
	var input any
	err := (&Parser{}).Unmarshal([]byte("{{{ not hcl2"), &input)
	require.Error(t, err)
	require.Contains(t, err.Error(), "parse hcl2 config")
}

func TestParser_Unmarshal_JSONMismatch(t *testing.T) {
	var input int
	err := (&Parser{}).Unmarshal([]byte(`name = "test"`), &input)
	require.Error(t, err)
	require.Contains(t, err.Error(), "unmarshal hcl2 json")
}

func TestParser_Unmarshal_BlockLabelConflict(t *testing.T) {
	src := `
resource "web" {
	port = 80
}
resource "web" {
	port = 443
}
resource "web" "app" {
	port = 8080
}
`
	var input any
	err := (&Parser{}).Unmarshal([]byte(src), &input)
	require.Error(t, err)
	require.Contains(t, err.Error(), "unable to convert Block to JSON")
}

func TestConvertFile_WrongBodyType(t *testing.T) {
	f := &hcl.File{Bytes: []byte(``), Body: &wrappedBody{}}
	_, err := convertFile(f)
	require.Error(t, err)
	require.Contains(t, err.Error(), "unexpected body type")
}

func FuzzUnmarshal(f *testing.F) {
	f.Add([]byte(`name = "test"`))
	f.Fuzz(func(t *testing.T, in []byte) {
		var p Parser
		var v any
		_ = p.Unmarshal(in, &v)
	})
}
