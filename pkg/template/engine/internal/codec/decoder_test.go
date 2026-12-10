// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package codec

import (
	"reflect"
	"testing"
)

func TestFromYAML(t *testing.T) {
	type args struct {
		str string
	}
	tests := []struct {
		name string
		args args
		want map[string]any
	}{
		{
			name: "empty",
			args: args{
				str: "",
			},
			want: map[string]any{},
		},
		{
			name: "with error",
			args: args{
				str: ";",
			},
			want: map[string]any{"Error": "error unmarshaling JSON: while decoding JSON: json: cannot unmarshal string into Go value of type map[string]interface {}"},
		},
		{
			name: "valid",
			args: args{
				str: "key: value",
			},
			want: map[string]any{"key": "value"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FromYAML(tt.args.str); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("FromYAML() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFromYAMLArray(t *testing.T) {
	type args struct {
		str string
	}
	tests := []struct {
		name string
		args args
		want []any
	}{
		{
			name: "empty",
			args: args{
				str: "",
			},
			want: []any{},
		},
		{
			name: "with error",
			args: args{
				str: ";",
			},
			want: []any{"error unmarshaling JSON: while decoding JSON: json: cannot unmarshal string into Go value of type []interface {}"},
		},
		{
			name: "valid",
			args: args{
				str: "['1','2']",
			},
			want: []any{"1", "2"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FromYAMLArray(tt.args.str); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("FromYAMLArray() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFromJSON(t *testing.T) {
	type args struct {
		str string
	}
	tests := []struct {
		name string
		args args
		want map[string]any
	}{
		{
			name: "empty",
			args: args{
				str: "",
			},
			want: map[string]any{"Error": "unexpected end of JSON input"},
		},
		{
			name: "with error",
			args: args{
				str: ";",
			},
			want: map[string]any{"Error": "invalid character ';' looking for beginning of value"},
		},
		{
			name: "valid",
			args: args{
				str: `{"key": "value"}`,
			},
			want: map[string]any{"key": "value"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FromJSON(tt.args.str); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("FromJSON() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFromJSONArray(t *testing.T) {
	type args struct {
		str string
	}
	tests := []struct {
		name string
		args args
		want []any
	}{
		{
			name: "empty",
			args: args{
				str: "",
			},
			want: []any{"unexpected end of JSON input"},
		},
		{
			name: "with error",
			args: args{
				str: ";",
			},
			want: []any{"invalid character ';' looking for beginning of value"},
		},
		{
			name: "valid",
			args: args{
				str: `["1","2"]`,
			},
			want: []any{"1", "2"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FromJSONArray(tt.args.str); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("FromJSONArray() = %v, want %v", got, tt.want)
			}
		})
	}
}

// -----------------------------------------------------------------------------

func FuzzFromYAML(f *testing.F) {
	// Making sure that it never panics
	f.Add("key: value")
	f.Fuzz(func(t *testing.T, in string) {
		// Execute
		FromYAML(in)
	})
}

func FuzzFromYAMLArray(f *testing.F) {
	// Making sure that it never panics
	f.Add("['1','2']")
	f.Fuzz(func(t *testing.T, in string) {
		// Execute
		FromYAMLArray(in)
	})
}

func FuzzFromJSON(f *testing.F) {
	// Making sure that it never panics
	f.Add(`{"key": "value"}`)
	f.Fuzz(func(t *testing.T, in string) {
		// Execute
		FromJSON(in)
	})
}

func FuzzFromJSONArray(f *testing.F) {
	// Making sure that it never panics
	f.Add(`["1","2"]`)
	f.Fuzz(func(t *testing.T, in string) {
		// Execute
		FromJSONArray(in)
	})
}
