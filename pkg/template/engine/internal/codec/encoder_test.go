// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package codec

import (
	"encoding/json"
	"testing"
)

func TestToYAML(t *testing.T) {
	type args struct {
		v any
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{
			name: "empty",
			args: args{
				v: map[string]string{},
			},
			want: "{}",
		},
		{
			name: "object",
			args: args{
				v: map[string]string{
					"key": "value",
				},
			},
			want: "key: value",
		},
		{
			name: "non-serializable",
			args: args{
				v: map[string]any{
					"key": make(chan string, 1),
				},
			},
			want: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ToYAML(tt.args.v); got != tt.want {
				t.Errorf("ToYAML() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestToTOML(t *testing.T) {
	type args struct {
		v any
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{
			name: "empty",
			args: args{
				v: map[string]string{},
			},
			want: "",
		},
		{
			name: "object",
			args: args{
				v: map[string]string{
					"key": "value",
				},
			},
			want: "key = \"value\"\n",
		},
		/*{
			name: "non-serializable",
			args: args{
				v: map[string]interface{}{
					"key": make(chan string, 1),
				},
			},
			want: "",
		},*/
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ToTOML(tt.args.v); got != tt.want {
				t.Errorf("ToTOML() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestToJSON(t *testing.T) {
	type args struct {
		v any
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{
			name: "empty",
			args: args{
				v: map[string]string{},
			},
			want: "{}",
		},
		{
			name: "object",
			args: args{
				v: map[string]string{
					"key": "value",
				},
			},
			want: `{"key":"value"}`,
		},
		{
			name: "non-serializable",
			args: args{
				v: map[string]any{
					"key": make(chan string, 1),
				},
			},
			want: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ToJSON(tt.args.v); got != tt.want {
				t.Errorf("ToJSON() = %v, want %v", got, tt.want)
			}
		})
	}
}

// -----------------------------------------------------------------------------

func FuzzToYAML(f *testing.F) {
	// Making sure that it never panics
	f.Add(42, "foo", []byte(`{"key": "value"}`))
	f.Fuzz(func(t *testing.T, integer int, str string, mapB []byte) {
		var m map[string]string
		if err := json.Unmarshal(mapB, &m); err != nil {
			return
		}

		// Prepare arguments
		input := struct {
			Integer int
			String  string
			Map     map[string]string
		}{
			Integer: integer,
			String:  str,
			Map:     m,
		}

		// Execute
		ToYAML(input)
	})
}

func FuzzToTOML(f *testing.F) {
	// Making sure that it never panics
	f.Add(42, "foo", []byte(`{"key": "value"}`))
	f.Fuzz(func(t *testing.T, integer int, str string, mapB []byte) {
		var m map[string]string
		if err := json.Unmarshal(mapB, &m); err != nil {
			return
		}

		// Prepare arguments
		input := struct {
			Integer int
			String  string
			Map     map[string]string
		}{
			Integer: integer,
			String:  str,
			Map:     m,
		}

		// Execute
		ToTOML(input)
	})
}

func FuzzToJSON(f *testing.F) {
	// Making sure that it never panics
	f.Add(42, "foo", []byte(`{"key": "value"}`))
	f.Fuzz(func(t *testing.T, integer int, str string, mapB []byte) {
		var m map[string]string
		if err := json.Unmarshal(mapB, &m); err != nil {
			return
		}

		// Prepare arguments
		input := struct {
			Integer int
			String  string
			Map     map[string]string
		}{
			Integer: integer,
			String:  str,
			Map:     m,
		}

		// Execute
		ToJSON(input)
	})
}
