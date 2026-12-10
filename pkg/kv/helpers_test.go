// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package kv

import (
	"reflect"
	"testing"
)

func Test_CreateEndpoints(t *testing.T) {
	got := CreateEndpoints([]string{"host:1234", "other:5678"}, "http")
	want := []string{"http://host:1234", "http://other:5678"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("CreateEndpoints = %v, want %v", got, want)
	}

	if got := CreateEndpoints(nil, "http"); len(got) != 0 {
		t.Fatalf("expected empty for nil addrs, got %v", got)
	}
}

func Test_Normalize(t *testing.T) {
	tests := []struct {
		key  string
		want string
	}{
		{key: "path/to/key", want: "/path/to/key"},
		{key: "key", want: "/key"},
		{key: "/path/to/key", want: "//path/to/key"},
		{key: "", want: "/"},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.key, func(t *testing.T) {
			if got := Normalize(tt.key); got != tt.want {
				t.Fatalf("Normalize(%q) = %q, want %q", tt.key, got, tt.want)
			}
		})
	}
}

func Test_GetDirectory(t *testing.T) {
	tests := []struct {
		key  string
		want string
	}{
		{key: "path/to/key", want: "/path/to"},
		{key: "key", want: "/"},
		{key: "path/to/", want: "/path/to"},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.key, func(t *testing.T) {
			if got := GetDirectory(tt.key); got != tt.want {
				t.Fatalf("GetDirectory(%q) = %q, want %q", tt.key, got, tt.want)
			}
		})
	}
}

func Test_SplitKey(t *testing.T) {
	tests := []struct {
		key  string
		want []string
	}{
		{key: "path/to/key", want: []string{"path", "to", "key"}},
		{key: "key", want: []string{"key"}},
		{key: "/path/to/key", want: []string{"", "path", "to", "key"}},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.key, func(t *testing.T) {
			if got := SplitKey(tt.key); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("SplitKey(%q) = %v, want %v", tt.key, got, tt.want)
			}
		})
	}
}

func Test_join(t *testing.T) {
	if got := join([]string{"a", "b", "c"}); got != "a/b/c" {
		t.Fatalf("join = %q, want %q", got, "a/b/c")
	}
	if got := join([]string{}); got != "" {
		t.Fatalf("join empty = %q, want %q", got, "")
	}
}
