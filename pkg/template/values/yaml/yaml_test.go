// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package yaml

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestYamlParser(t *testing.T) {
	parser := &Parser{}
	sample := `foo:
  test:
    bar: "toto"`

	var input any
	if err := parser.Unmarshal([]byte(sample), &input); err != nil {
		t.Fatalf("parser should not have thrown an error: %v", err)
	}

	if input == nil {
		t.Fatalf("there should be information parsed but its nil")
	}

	inputMap := input.(map[string]any)
	item := inputMap["foo"]
	if len(item.(map[string]any)) <= 0 {
		t.Error("there should be at least one item defined in the parsed file, but none found")
	}
}

func TestParser_Unmarshal_Invalid(t *testing.T) {
	var input any
	err := (&Parser{}).Unmarshal([]byte("\tinvalid: yaml: :"), &input)
	require.Error(t, err)
	require.Contains(t, err.Error(), "unmarshal yaml")
}

func FuzzUnmarshal(f *testing.F) {
	f.Add([]byte("foo: bar"))
	f.Fuzz(func(t *testing.T, in []byte) {
		var p Parser
		var v any
		_ = p.Unmarshal(in, &v)
	})
}
