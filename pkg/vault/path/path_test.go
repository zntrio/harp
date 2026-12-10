// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package path

import "testing"

func TestAddPrefixToVKVPath(t *testing.T) {
	tests := []struct {
		name      string
		p         string
		mountPath string
		apiPrefix string
		want      string
	}{
		{
			name:      "p equals mountPath",
			p:         "secrets",
			mountPath: "secrets",
			apiPrefix: "data",
			want:      "secrets/data",
		},
		{
			name:      "p equals mountPath without trailing slash",
			p:         "secrets",
			mountPath: "secrets/",
			apiPrefix: "data",
			want:      "secrets/data",
		},
		{
			name:      "p under mountPath",
			p:         "secrets/foo",
			mountPath: "secrets/",
			apiPrefix: "data",
			want:      "secrets/data/foo",
		},
		{
			name:      "p unrelated to mountPath",
			p:         "application/foo",
			mountPath: "secrets/",
			apiPrefix: "data",
			want:      "secrets/data/application/foo",
		},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			if got := AddPrefixToVKVPath(tt.p, tt.mountPath, tt.apiPrefix); got != tt.want {
				t.Fatalf("AddPrefixToVKVPath(%q, %q, %q) = %q, want %q",
					tt.p, tt.mountPath, tt.apiPrefix, got, tt.want)
			}
		})
	}
}
