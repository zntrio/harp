// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package xml

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestXMLParser(t *testing.T) {
	parser := &Parser{}
	sample := `<note>
	<to>foo</to>
	<from>bar</from>
	<heading>Reminder</heading>
	<body>baz</body>
	</note>`

	var input any
	if err := parser.Unmarshal([]byte(sample), &input); err != nil {
		t.Fatalf("parser should not have thrown an error: %v", err)
	}

	if input == nil {
		t.Fatalf("there should be information parsed but its nil")
	}

	inputMap := input.(map[string]any)
	item := inputMap["note"]
	if len(item.(map[string]any)) <= 0 {
		t.Error("there should be at least one item defined in the parsed file, but none found")
	}
}

func TestParser_Unmarshal_JSONMismatch(t *testing.T) {
	var input int
	err := (&Parser{}).Unmarshal([]byte("<root><a>b</a></root>"), &input)
	require.Error(t, err)
	require.Contains(t, err.Error(), "convert xml to json")
}

func FuzzUnmarshal(f *testing.F) {
	f.Add([]byte(`<note><to>foo</to><from>bar</from></note>`))
	f.Fuzz(func(t *testing.T, in []byte) {
		var p Parser
		var v any
		_ = p.Unmarshal(in, &v)
	})
}
