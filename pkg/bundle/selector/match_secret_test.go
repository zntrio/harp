// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package selector

import (
	"regexp"
	"testing"

	"github.com/gobwas/glob"

	bundlev1 "zntr.io/harp/v2/api/gen/go/harp/bundle/v1"
)

func Test_matchSecret_IsSatisfiedBy(t *testing.T) {
	type fields struct {
		strict string
		regex  *regexp.Regexp
		g      *glob.Pattern
	}
	type args struct {
		object any
	}
	tests := []struct {
		name   string
		fields fields
		args   args
		want   bool
	}{
		{
			name: "nil",
			want: false,
		},
		{
			name: "empty",
			args: args{},
			want: false,
		},
		{
			name: "not supported type",
			args: args{
				object: struct{}{},
			},
			want: false,
		},
		{
			name: "supported type: path nil",
			args: args{
				object: &bundlev1.Package{},
			},
			want: false,
		},
		{
			name: "supported type: path empty",
			args: args{
				object: &bundlev1.Package{
					Name: "",
				},
			},
			want: false,
		},
		{
			name: "supported type: strict mode not match",
			fields: fields{
				strict: "bar",
			},
			args: args{
				object: &bundlev1.Package{
					Name: "foo",
				},
			},
			want: false,
		},
		{
			name: "supported type: strict mode with match",
			fields: fields{
				strict: "foo",
			},
			args: args{
				object: &bundlev1.Package{
					Name: "foo",
					Secrets: &bundlev1.SecretChain{
						Data: []*bundlev1.KV{
							{
								Key: "foo",
							},
						},
					},
				},
			},
			want: true,
		},
		{
			name: "supported type: regexp mode not match",
			fields: fields{
				regex: regexp.MustCompile("bar"),
			},
			args: args{
				object: &bundlev1.Package{
					Name: "foo",
					Secrets: &bundlev1.SecretChain{
						Data: []*bundlev1.KV{
							{
								Key: "foo",
							},
						},
					},
				},
			},
			want: false,
		},
		{
			name: "supported type: regexp mode with match",
			fields: fields{
				regex: regexp.MustCompile("foo"),
			},
			args: args{
				object: &bundlev1.Package{
					Name: "foo",
					Secrets: &bundlev1.SecretChain{
						Data: []*bundlev1.KV{
							{
								Key: "foo",
							},
						},
					},
				},
			},
			want: true,
		},
		{
			name: "supported type: glob mode not match",
			fields: fields{
				g: glob.MustCompile("bar*"),
			},
			args: args{
				object: &bundlev1.Package{
					Name: "foo",
					Secrets: &bundlev1.SecretChain{
						Data: []*bundlev1.KV{
							{
								Key: "foo",
							},
						},
					},
				},
			},
			want: false,
		},
		{
			name: "supported type: glob mode with match",
			fields: fields{
				g: glob.MustCompile("foo*"),
			},
			args: args{
				object: &bundlev1.Package{
					Name: "foo",
					Secrets: &bundlev1.SecretChain{
						Data: []*bundlev1.KV{
							{
								Key: "foo",
							},
						},
					},
				},
			},
			want: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &matchSecret{
				strict: tt.fields.strict,
				regex:  tt.fields.regex,
				g:      tt.fields.g,
			}
			if got := s.IsSatisfiedBy(tt.args.object); got != tt.want {
				t.Errorf("matchSecret.IsSatisfiedBy() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Fuzz_matchSecret_IsSatisfiedBy(f *testing.F) {
	// Making sure the function never panics
	f.Add("foo")
	f.Fuzz(func(t *testing.T, strict string) {
		// Prepare arguments
		s := &matchSecret{
			strict: strict,
		}

		// Execute
		s.IsSatisfiedBy(&bundlev1.Package{
			Name: "foo",
		})
	})
}
