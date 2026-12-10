// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package ext_test

import (
	"fmt"
	"testing"

	"cel.dev/cel-go/cel"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	bundlev1 "zntr.io/harp/v2/api/gen/go/harp/bundle/v1"
	"zntr.io/harp/v2/pkg/bundle/ruleset/engine/cel/ext"
	"zntr.io/harp/v2/pkg/bundle/secret"
)

// newTestEnv builds a CEL environment exposing the harp package and secret
// extension libraries.
func newTestEnv(t *testing.T) *cel.Env {
	t.Helper()
	env, err := cel.NewEnv(
		cel.Types(&bundlev1.Package{}, &bundlev1.SecretChain{}, &bundlev1.KV{}),
		ext.Packages(),
		ext.Secrets(),
	)
	require.NoError(t, err)
	return env
}

// evalBool parses, checks, programs and evaluates a boolean CEL expression
// against the given package.
func evalBool(t *testing.T, env *cel.Env, expr string, p *bundlev1.Package) (bool, error) {
	t.Helper()
	parsed, issues := env.Parse(expr)
	if issues != nil && issues.Err() != nil {
		return false, issues.Err()
	}
	ast, cerr := env.Check(parsed)
	if cerr != nil && cerr.Err() != nil {
		return false, cerr.Err()
	}
	prog, err := env.Program(ast)
	if err != nil {
		return false, err
	}
	out, _, err := prog.Eval(map[string]any{"p": p})
	if err != nil {
		return false, err
	}
	b, ok := out.Value().(bool)
	if !ok {
		return false, fmt.Errorf("expression %q did not return a bool", expr)
	}
	return b, nil
}

// testPackage returns a package with labels, annotations and a packed secret.
func testPackage(t *testing.T) *bundlev1.Package {
	t.Helper()
	val, err := secret.Pack("aGVsbG8=")
	require.NoError(t, err)
	return &bundlev1.Package{
		Name:        "pkg/app",
		Labels:      map[string]string{"env": "prod", "tier": "front"},
		Annotations: map[string]string{"owner": "team-a"},
		Secrets: &bundlev1.SecretChain{
			Data: []*bundlev1.KV{
				{Key: "db_password", Value: val},
				{Key: "api_url", Value: mustPack(t, "https://example.com")},
				{Key: "uuid", Value: mustPack(t, "6ba7b810-9dad-11d1-80b4-00c04fd430c8")},
				{Key: "email", Value: mustPack(t, "user@example.com")},
				{Key: "json", Value: mustPack(t, `{"a":1}`)},
			},
		},
	}
}

func mustPack(t *testing.T, v string) []byte {
	t.Helper()
	out, err := secret.Pack(v)
	require.NoError(t, err)
	return out
}

func Test_Ext_Packages(t *testing.T) {
	env := newTestEnv(t)
	p := testPackage(t)

	tests := []struct {
		name string
		expr string
		want bool
	}{
		{"match_label hit", `p.match_label("env")`, true},
		{"match_label glob hit", `p.match_label("e*")`, true},
		{"match_label miss", `p.match_label("nope")`, false},
		{"match_label glob miss", `p.match_label("z*")`, false},
		{"match_label_value hit", `p.match_label("env", "prod")`, true},
		{"match_label_value miss key", `p.match_label("env", "dev")`, false},
		{"match_label_value miss value", `p.match_label("tier", "prod")`, false},
		{"match_annotation hit", `p.match_annotation("owner")`, true},
		{"match_annotation glob hit", `p.match_annotation("o*")`, true},
		{"match_annotation miss", `p.match_annotation("nope")`, false},
		{"match_annotation_value hit", `p.match_annotation("owner", "team-a")`, true},
		{"match_annotation_value miss", `p.match_annotation("owner", "team-b")`, false},
		{"match_path hit", `p.match_path("pkg/app")`, true},
		{"match_path glob hit", `p.match_path("pkg/*")`, true},
		{"match_path miss", `p.match_path("other")`, false},
		{"match_secret hit", `p.match_secret("db_password")`, true},
		{"match_secret glob hit", `p.match_secret("db_*")`, true},
		{"match_secret miss", `p.match_secret("nope")`, false},
		{"has_secret hit", `p.has_secret("db_password")`, true},
		{"has_secret miss", `p.has_secret("nope")`, false},
		{"without_secret has secrets", `p.without_secret()`, false},
		{"has_all_secrets hit", `p.has_all_secrets(["db_password", "api_url"])`, true},
		{"has_all_secrets miss", `p.has_all_secrets(["db_password", "missing"])`, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := evalBool(t, env, tt.expr, p)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func Test_Ext_Packages_NoSecrets(t *testing.T) {
	env := newTestEnv(t)
	p := &bundlev1.Package{Name: "pkg/app"}

	got, err := evalBool(t, env, `p.match_secret("db")`, p)
	require.NoError(t, err)
	assert.False(t, got)

	got, err = evalBool(t, env, `p.has_secret("db")`, p)
	require.NoError(t, err)
	assert.False(t, got)

	got, err = evalBool(t, env, `p.without_secret()`, p)
	require.NoError(t, err)
	assert.True(t, got)

	got, err = evalBool(t, env, `p.has_all_secrets(["a"])`, p)
	require.NoError(t, err)
	assert.False(t, got)
}

func Test_Ext_Secret_Validators(t *testing.T) {
	env := newTestEnv(t)
	p := testPackage(t)

	tests := []struct {
		name string
		expr string
		want bool
	}{
		{"is_base64", `p.secret("db_password").is_base64()`, true},
		{"is_required", `p.secret("db_password").is_required()`, true},
		{"is_url", `p.secret("api_url").is_url()`, true},
		{"is_url miss", `p.secret("db_password").is_url()`, false},
		{"is_uuid", `p.secret("uuid").is_uuid()`, true},
		{"is_uuid miss", `p.secret("db_password").is_uuid()`, false},
		{"is_email", `p.secret("email").is_email()`, true},
		{"is_email miss", `p.secret("db_password").is_email()`, false},
		{"is_json", `p.secret("json").is_json()`, true},
		{"is_json miss", `p.secret("db_password").is_json()`, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := evalBool(t, env, tt.expr, p)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func Test_Ext_IsCSOCompliant(t *testing.T) {
	env := newTestEnv(t)

	valid := &bundlev1.Package{Name: "meta/foo/bar"}
	got, err := evalBool(t, env, `p.is_cso_compliant()`, valid)
	require.NoError(t, err)
	assert.True(t, got)

	invalid := &bundlev1.Package{Name: "pkg/app"}
	got, err = evalBool(t, env, `p.is_cso_compliant()`, invalid)
	require.NoError(t, err)
	assert.False(t, got)
}
