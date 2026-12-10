// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package convert

import (
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	bundlev1 "zntr.io/harp/v2/api/gen/go/harp/bundle/v1"
)

func Test_PBtoYAML(t *testing.T) {
	spec := &bundlev1.Patch{
		ApiVersion: "harp.zntr.io/v2",
		Kind:       "BundlePatch",
		Meta: &bundlev1.PatchMeta{
			Name: "test-patch",
		},
		Spec: &bundlev1.PatchSpec{
			Rules: []*bundlev1.PatchRule{
				{
					Package:  &bundlev1.PatchPackage{},
					Selector: &bundlev1.PatchSelector{},
				},
			},
		},
	}

	expectedOutput := []byte("apiVersion: harp.zntr.io/v2\nkind: BundlePatch\nmeta:\n  name: test-patch\nspec:\n  rules:\n  - package: {}\n    selector: {}\n")

	out, err := PBtoYAML(spec)
	if err != nil {
		t.Error(err)
	}

	if report := cmp.Diff(string(out), string(expectedOutput)); report != "" {
		t.Errorf("unexpected conversion output:\n%v", report)
	}
}

func Test_convertMapStringInterface(t *testing.T) {
	type args struct {
		val any
	}
	tests := []struct {
		name    string
		args    args
		want    any
		wantErr bool
	}{
		{
			name:    "nil",
			wantErr: false,
		},
		{
			name: "map[interface{}]interface{}",
			args: args{
				val: map[any]any{
					"abc":  1234,
					"true": 12.56,
				},
			},
			wantErr: false,
			want: map[string]any{
				"abc":  1234,
				"true": 12.56,
			},
		},
		{
			name: "[]interface{}",
			args: args{
				val: []any{
					"abc", "true",
				},
			},
			wantErr: false,
			want:    []any{"abc", "true"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := convertMapStringInterface(tt.args.val)
			if (err != nil) != tt.wantErr {
				t.Errorf("convertMapStringInterface() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("convertMapStringInterface() = %v, want %v", got, tt.want)
			}
		})
	}
}

type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, errors.New("boom") }

func Test_YAMLtoJSON(t *testing.T) {
	t.Run("happy path", func(t *testing.T) {
		r, err := YAMLtoJSON(strings.NewReader("abc: 1234\n"))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		btes, err := io.ReadAll(r)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if string(btes) != `{"abc":1234}` {
			t.Fatalf("unexpected JSON output: %s", btes)
		}
	})

	t.Run("nil reader", func(t *testing.T) {
		if _, err := YAMLtoJSON(nil); err == nil || !strings.Contains(err.Error(), "reader is nil") {
			t.Fatalf("expected nil reader error, got %v", err)
		}
	})

	t.Run("invalid yaml", func(t *testing.T) {
		if _, err := YAMLtoJSON(strings.NewReader("{{{")); err == nil || !strings.Contains(err.Error(), "unable to parse YAML input") {
			t.Fatalf("expected parse error, got %v", err)
		}
	})
}

func Test_PBtoYAML_Nil(t *testing.T) {
	if _, err := PBtoYAML(nil); err == nil || !strings.Contains(err.Error(), "msg is nil") {
		t.Fatalf("expected nil msg error, got %v", err)
	}
}

func Test_loadFromYAML(t *testing.T) {
	t.Run("nil reader", func(t *testing.T) {
		if _, err := loadFromYAML(nil); err == nil || !strings.Contains(err.Error(), "reader is nil") {
			t.Fatalf("expected nil reader error, got %v", err)
		}
	})

	t.Run("drain error", func(t *testing.T) {
		if _, err := loadFromYAML(errReader{}); err == nil || !strings.Contains(err.Error(), "unable to drain input reader") {
			t.Fatalf("expected drain error, got %v", err)
		}
	})

	t.Run("invalid yaml", func(t *testing.T) {
		if _, err := loadFromYAML(strings.NewReader("{{{")); err == nil || !strings.Contains(err.Error(), "unable to decode spec as YAML") {
			t.Fatalf("expected decode error, got %v", err)
		}
	})

	t.Run("happy path", func(t *testing.T) {
		r, err := loadFromYAML(strings.NewReader("abc: 1234\n"))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		btes, err := io.ReadAll(r)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if string(btes) != `{"abc":1234}` {
			t.Fatalf("unexpected JSON output: %s", btes)
		}
	})
}

func Test_convertMapStringInterface_Gaps(t *testing.T) {
	t.Run("non-string key", func(t *testing.T) {
		_, err := convertMapStringInterface(map[any]any{1: "x"})
		if err == nil || !strings.Contains(err.Error(), "TypeError") {
			t.Fatalf("expected type error, got %v", err)
		}
	})

	t.Run("nested valid map", func(t *testing.T) {
		got, err := convertMapStringInterface(map[any]any{
			"a": map[any]any{"b": 1},
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := map[string]any{"a": map[string]any{"b": 1}}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got %#v, want %#v", got, want)
		}
	})

	t.Run("nested invalid key in value", func(t *testing.T) {
		_, err := convertMapStringInterface(map[any]any{
			"a": map[any]any{1: "x"},
		})
		if err == nil || !strings.Contains(err.Error(), "unable to convert map[string] to map[interface{}]") {
			t.Fatalf("expected wrapped conversion error, got %v", err)
		}
	})

	t.Run("list containing invalid map", func(t *testing.T) {
		_, err := convertMapStringInterface([]any{
			map[any]any{1: "x"},
		})
		if err == nil || !strings.Contains(err.Error(), "unable to convert map[string] to map[interface{}]") {
			t.Fatalf("expected wrapped conversion error, got %v", err)
		}
	})

	t.Run("list containing valid nested map", func(t *testing.T) {
		got, err := convertMapStringInterface([]any{
			map[any]any{"a": 1},
			"plain",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := []any{map[string]any{"a": 1}, "plain"}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got %#v, want %#v", got, want)
		}
	})
}
