// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package ruleset

import (
	"context"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	bundlev1 "zntr.io/harp/v2/api/gen/go/harp/bundle/v1"
)

func TestValidate(t *testing.T) {
	type args struct {
		spec *bundlev1.RuleSet
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{
			name:    "nil",
			wantErr: true,
		},
		{
			name: "invalid apiVersion",
			args: args{
				spec: &bundlev1.RuleSet{
					ApiVersion: "foo",
				},
			},
			wantErr: true,
		},
		{
			name: "invalid kind",
			args: args{
				spec: &bundlev1.RuleSet{
					ApiVersion: "harp.zntr.io/v2",
					Kind:       "foo",
				},
			},
			wantErr: true,
		},
		{
			name: "nil meta",
			args: args{
				spec: &bundlev1.RuleSet{
					ApiVersion: "harp.zntr.io/v2",
					Kind:       "RuleSet",
				},
			},
			wantErr: true,
		},
		{
			name: "meta name not defined",
			args: args{
				spec: &bundlev1.RuleSet{
					ApiVersion: "harp.zntr.io/v2",
					Kind:       "RuleSet",
					Meta:       &bundlev1.RuleSetMeta{},
				},
			},
			wantErr: true,
		},
		{
			name: "nil spec",
			args: args{
				spec: &bundlev1.RuleSet{
					ApiVersion: "harp.zntr.io/v2",
					Kind:       "RuleSet",
					Meta:       &bundlev1.RuleSetMeta{},
				},
			},
			wantErr: true,
		},
		{
			name: "no action patch",
			args: args{
				spec: &bundlev1.RuleSet{
					ApiVersion: "harp.zntr.io/v2",
					Kind:       "RuleSet",
					Meta:       &bundlev1.RuleSetMeta{},
					Spec:       &bundlev1.RuleSetSpec{},
				},
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := Validate(tt.args.spec); (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestChecksum(t *testing.T) {
	type args struct {
		spec *bundlev1.RuleSet
	}
	tests := []struct {
		name    string
		args    args
		want    string
		wantErr bool
	}{
		{
			name:    "nil",
			wantErr: true,
		},
		{
			name: "valid",
			args: args{
				spec: &bundlev1.RuleSet{
					ApiVersion: "harp.zntr.io/v2",
					Kind:       "RuleSet",
					Meta:       &bundlev1.RuleSetMeta{},
					Spec:       &bundlev1.RuleSetSpec{},
				},
			},
			wantErr: false,
			want:    "WDRJqdZMEM5A5xwUbv4J3K_pNCFHjczR97hVupD7nP4",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Checksum(tt.args.spec)
			if (err != nil) != tt.wantErr {
				t.Errorf("Checksum() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Checksum() = %v, want %v", got, tt.want)
			}
		})
	}
}

const validRuleSetFixture = "../../../test/fixtures/ruleset/valid/cso.yaml"

// gapBundle returns a bundle with one package holding one secret.
func gapBundle() *bundlev1.Bundle {
	return &bundlev1.Bundle{
		Packages: []*bundlev1.Package{
			{
				Name: "pkg/app",
				Secrets: &bundlev1.SecretChain{
					Data: []*bundlev1.KV{{Key: "k", Value: []byte("v")}},
				},
			},
		},
	}
}

func TestJSONSchema_Gaps(t *testing.T) {
	assert.NotEmpty(t, JSONSchema())
}

func TestFromBundle_Gaps(t *testing.T) {
	t.Run("nil bundle", func(t *testing.T) {
		_, err := FromBundle(nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "nil bundle")
	})

	t.Run("empty bundle", func(t *testing.T) {
		_, err := FromBundle(&bundlev1.Bundle{})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "empty bundle")
	})

	t.Run("valid", func(t *testing.T) {
		rs, err := FromBundle(gapBundle())
		assert.NoError(t, err)
		assert.NotNil(t, rs)
		assert.Equal(t, "harp.zntr.io/v2", rs.ApiVersion)
		assert.Equal(t, "RuleSet", rs.Kind)
		assert.Len(t, rs.Spec.Rules, 1)
		assert.Equal(t, "pkg/app", rs.Spec.Rules[0].Path)
	})

	t.Run("invalid packages skipped", func(t *testing.T) {
		b := &bundlev1.Bundle{
			Packages: []*bundlev1.Package{
				{Name: "no-secrets"},
				{Name: "empty-secrets", Secrets: &bundlev1.SecretChain{}},
				gapBundle().Packages[0],
			},
		}
		rs, err := FromBundle(b)
		assert.NoError(t, err)
		assert.Len(t, rs.Spec.Rules, 1) // only the valid package yields a rule
	})
}

func TestLint_Gaps(t *testing.T) {
	t.Run("nil reader", func(t *testing.T) {
		_, err := Lint(nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "reader is nil")
	})

	t.Run("valid", func(t *testing.T) {
		data, err := os.ReadFile(validRuleSetFixture)
		assert.NoError(t, err)
		errs, err := Lint(strings.NewReader(string(data)))
		assert.NoError(t, err)
		assert.Nil(t, errs)
	})

	t.Run("invalid", func(t *testing.T) {
		// A JSON array is valid YAML/JSON but violates the ruleset object schema.
		errs, err := Lint(strings.NewReader(`[1, 2, 3]`))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "ruleset not valid")
		assert.NotNil(t, errs)
	})
}

func TestYAML_Gaps(t *testing.T) {
	t.Run("nil reader", func(t *testing.T) {
		_, err := YAML(nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "reader is nil")
	})

	t.Run("invalid yaml", func(t *testing.T) {
		_, err := YAML(strings.NewReader("{{{"))
		assert.Error(t, err)
	})

	t.Run("valid", func(t *testing.T) {
		data, err := os.ReadFile(validRuleSetFixture)
		assert.NoError(t, err)
		rs, err := YAML(strings.NewReader(string(data)))
		assert.NoError(t, err)
		assert.NotNil(t, rs)
	})

	t.Run("decode error", func(t *testing.T) {
		// Valid YAML/JSON object but not a decodable RuleSet proto.
		_, err := YAML(strings.NewReader(`{"notAField": 1}`))
		assert.Error(t, err)
	})
}

func TestChecksum_Gaps(t *testing.T) {
	t.Run("nil spec", func(t *testing.T) {
		_, err := Checksum(nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to validate spec")
	})

	t.Run("valid", func(t *testing.T) {
		spec := &bundlev1.RuleSet{
			ApiVersion: "harp.zntr.io/v2",
			Kind:       "RuleSet",
			Meta:       &bundlev1.RuleSetMeta{Name: "x"},
			Spec:       &bundlev1.RuleSetSpec{},
		}
		cs, err := Checksum(spec)
		assert.NoError(t, err)
		assert.NotEmpty(t, cs)
	})
}

func TestEvaluate_Gaps(t *testing.T) {
	ctx := context.Background()

	validSpec := func(rules ...*bundlev1.Rule) *bundlev1.RuleSet {
		return &bundlev1.RuleSet{
			ApiVersion: "harp.zntr.io/v2",
			Kind:       "RuleSet",
			Meta:       &bundlev1.RuleSetMeta{Name: "x"},
			Spec:       &bundlev1.RuleSetSpec{Rules: rules},
		}
	}

	t.Run("invalid spec", func(t *testing.T) {
		err := Evaluate(ctx, gapBundle(), nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to validate spec")
	})

	t.Run("nil bundle", func(t *testing.T) {
		spec := validSpec(&bundlev1.Rule{Name: "r", Path: "*"})
		err := Evaluate(ctx, nil, spec)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "cannot process nil bundle")
	})

	t.Run("empty ruleset", func(t *testing.T) {
		err := Evaluate(ctx, gapBundle(), validSpec())
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "empty ruleset")
	})

	t.Run("invalid path matcher", func(t *testing.T) {
		spec := validSpec(&bundlev1.Rule{Name: "r", Path: "[", Constraints: []string{"p.has_secret(\"k\")"}})
		err := Evaluate(ctx, gapBundle(), spec)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to compile path matcher")
	})

	t.Run("no constraint source", func(t *testing.T) {
		spec := validSpec(&bundlev1.Rule{Name: "r", Path: "*"})
		err := Evaluate(ctx, gapBundle(), spec)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "one of 'constraints', 'rego' or 'rego_file' property must be defined")
	})

	t.Run("rego file missing", func(t *testing.T) {
		spec := validSpec(&bundlev1.Rule{Name: "r", Path: "*", RegoFile: "/nonexistent/policy.rego"})
		err := Evaluate(ctx, gapBundle(), spec)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to open rego policy file")
	})
}
