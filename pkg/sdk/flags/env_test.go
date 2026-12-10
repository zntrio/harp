// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package flags

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

type innerCfg struct {
	Alpha string
	Beta  int
}

type outerCfg struct {
	Gamma string
	Delta innerCfg
}

type commentedCfg struct {
	Visible   string `commented:"false"`
	Commented string `commented:"true"`
	Broken    string `commented:"notabool"`
	Untagged  string
}

func Test_AsEnvVariables(t *testing.T) {
	tests := []struct {
		name          string
		input         any
		prefix        string
		skipCommented bool
		want          map[string]string
	}{
		{
			name:   "flat struct with prefix",
			input:  outerCfg{Gamma: "g"},
			prefix: "harp",
			want: map[string]string{
				"HARP_GAMMA":       "g",
				"HARP_DELTA_ALPHA": "",
				"HARP_DELTA_BETA":  "0",
			},
		},
		{
			name:   "prefix case insensitive",
			input:  outerCfg{Gamma: "g"},
			prefix: "Harp",
			want: map[string]string{
				"HARP_GAMMA":       "g",
				"HARP_DELTA_ALPHA": "",
				"HARP_DELTA_BETA":  "0",
			},
		},
		{
			name:   "empty prefix",
			input:  outerCfg{Gamma: "g"},
			prefix: "",
			want: map[string]string{
				"_GAMMA":      "g",
				"DELTA_ALPHA": "",
				"DELTA_BETA":  "0",
			},
		},
		{
			name:          "skip commented fields",
			input:         commentedCfg{Visible: "v", Commented: "c", Broken: "b", Untagged: "u"},
			prefix:        "app",
			skipCommented: true,
			want: map[string]string{
				"APP_VISIBLE":  "v",
				"APP_BROKEN":   "b",
				"APP_UNTAGGED": "u",
			},
		},
		{
			name:          "keep commented fields",
			input:         commentedCfg{Visible: "v", Commented: "c", Broken: "b", Untagged: "u"},
			prefix:        "app",
			skipCommented: false,
			want: map[string]string{
				"APP_VISIBLE":   "v",
				"APP_COMMENTED": "c",
				"APP_BROKEN":    "b",
				"APP_UNTAGGED":  "u",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := AsEnvVariables(tt.input, tt.prefix, tt.skipCommented)
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Fatalf("unexpected result (-want +got):\n%s", diff)
			}
		})
	}
}
