// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package flatmap

import (
	"reflect"
	"testing"

	"zntr.io/harp/v2/pkg/bundle"
)

func TestFlatten(t *testing.T) {
	cases := []struct {
		Input  map[string]any
		Output map[string]bundle.KV
	}{
		{
			Input: map[string]any{
				"app": bundle.KV{
					"database": bundle.KV{
						"user":     "app-12345679",
						"password": "testpassword",
					},
					"integers": bundle.KV{
						"int":    int(8),
						"int8":   int8(0x7F),
						"int16":  int16(0x7FF),
						"int32":  int32(0x7FFFFFFF),
						"int64":  int64(0x7FFFFFFFFFFFFFFF),
						"uint":   uint(8),
						"uint8":  uint8(0xFF),
						"uint16": uint16(0xFFF),
						"uint32": uint32(0xFFFFFFFF),
						"uint64": uint64(0xFFFFFFFFFFFFFFFF),
					},
					"arrays": bundle.KV{
						"strings": []string{"first", "second", "third"},
					},
				},
			},
			Output: map[string]bundle.KV{
				"app/database": {
					"user":     "app-12345679",
					"password": "testpassword",
				},
				"app/integers": {
					"int":    "8",
					"int16":  "2047",
					"int32":  "2147483647",
					"int64":  "9223372036854775807",
					"int8":   "127",
					"uint":   "8",
					"uint16": "4095",
					"uint32": "4294967295",
					"uint64": "18446744073709551615",
					"uint8":  "255",
				},
				"app/arrays/strings": {
					"#": "3",
					"0": "first",
					"1": "second",
					"2": "third",
				},
			},
		},
	}

	for _, tc := range cases {
		actual := Flatten(tc.Input)
		if !reflect.DeepEqual(actual, tc.Output) {
			t.Fatalf(
				"Input:\n\n%#v\n\nOutput:\n\n%#v\n\nExpected:\n\n%#v\n",
				tc.Input,
				actual,
				tc.Output)
		}
	}
}

func TestFlatten_Types(t *testing.T) {
	input := map[string]any{
		"bool_true":  true,
		"bool_false": false,
		"float":      1.5,
		"str":        "hello",
	}
	actual := Flatten(input)

	// Top-level keys (no separator) land in the "." package.
	if actual["."]["bool_true"] != "true" {
		t.Fatalf("unexpected bool_true: %v", actual["."]["bool_true"])
	}
	if actual["."]["bool_false"] != "false" {
		t.Fatalf("unexpected bool_false: %v", actual["."]["bool_false"])
	}
	if actual["."]["str"] != "hello" {
		t.Fatalf("unexpected str: %v", actual["."]["str"])
	}
	if _, ok := actual["."]["float"]; !ok {
		t.Fatal("expected float to be flattened")
	}
}

func TestFlatten_IgnoreBranches(t *testing.T) {
	input := map[string]any{
		"ch":  make(chan int),
		"fn":  func() {},
		"cpx": complex(1, 2),
	}
	// Ignored kinds produce no entries; the call must not panic.
	actual := Flatten(input)
	if len(actual) != 0 {
		t.Fatalf("expected an empty map, got %v", actual)
	}
}

func TestFlatten_NonStringKeyPanics(t *testing.T) {
	input := map[string]any{
		"bad": map[int]string{1: "one"},
	}
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected a panic for a non-string map key")
		}
	}()
	Flatten(input)
}

func TestExpand_DirectValues(t *testing.T) {
	m := bundle.KV{"flag": "true", "off": "false", "name": "hello"}

	if got := Expand(m, "flag"); got != true {
		t.Fatalf("Expand(flag) = %v, want true", got)
	}
	if got := Expand(m, "off"); got != false {
		t.Fatalf("Expand(off) = %v, want false", got)
	}
	if got := Expand(m, "name"); got != "hello" {
		t.Fatalf("Expand(name) = %v, want hello", got)
	}
	if got := Expand(m, "missing"); got != nil {
		t.Fatalf("Expand(missing) = %v, want nil", got)
	}
}

func TestExpand_Prefix(t *testing.T) {
	m := bundle.KV{
		"app/database/user":     "test",
		"app/database/password": "pw",
	}
	want := bundle.KV{
		"database": bundle.KV{
			"user":     "test",
			"password": "pw",
		},
	}
	got := Expand(m, "app")
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Expand(app) = %#v, want %#v", got, want)
	}
}
