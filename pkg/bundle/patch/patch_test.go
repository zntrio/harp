// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package patch

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	bundlev1 "zntr.io/harp/v2/api/gen/go/harp/bundle/v1"
)

func TestJSONSchema_Gaps(t *testing.T) {
	assert.NotEmpty(t, JSONSchema())
}

func TestWithAnnotations_Gaps(t *testing.T) {
	t.Run("nil patch", func(t *testing.T) {
		assert.True(t, WithAnnotations(nil))
	})

	t.Run("nil spec", func(t *testing.T) {
		assert.True(t, WithAnnotations(&bundlev1.Patch{}))
	})

	t.Run("nil executor", func(t *testing.T) {
		assert.True(t, WithAnnotations(&bundlev1.Patch{Spec: &bundlev1.PatchSpec{}}))
	})

	t.Run("disabled", func(t *testing.T) {
		p := &bundlev1.Patch{Spec: &bundlev1.PatchSpec{Executor: &bundlev1.PatchExecutor{DisableAnnotations: true}}}
		assert.False(t, WithAnnotations(p))
	})

	t.Run("enabled", func(t *testing.T) {
		p := &bundlev1.Patch{Spec: &bundlev1.PatchSpec{Executor: &bundlev1.PatchExecutor{DisableAnnotations: false}}}
		assert.True(t, WithAnnotations(p))
	})
}

func Test_compileSelector_Gaps(t *testing.T) {
	ctx := context.Background()
	values := map[string]any{}

	t.Run("nil selector", func(t *testing.T) {
		_, err := compileSelector(ctx, nil, values)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "nil selector")
	})

	t.Run("matchPath strict", func(t *testing.T) {
		s := &bundlev1.PatchSelector{MatchPath: &bundlev1.PatchSelectorMatchPath{Strict: "application/foo"}}
		spec, err := compileSelector(ctx, s, values)
		assert.NoError(t, err)
		assert.NotNil(t, spec)
	})

	t.Run("matchPath glob", func(t *testing.T) {
		s := &bundlev1.PatchSelector{MatchPath: &bundlev1.PatchSelectorMatchPath{Glob: "application/*"}}
		spec, err := compileSelector(ctx, s, values)
		assert.NoError(t, err)
		assert.NotNil(t, spec)
	})

	t.Run("matchPath regex", func(t *testing.T) {
		s := &bundlev1.PatchSelector{MatchPath: &bundlev1.PatchSelectorMatchPath{Regex: "application/.*"}}
		spec, err := compileSelector(ctx, s, values)
		assert.NoError(t, err)
		assert.NotNil(t, spec)
	})

	t.Run("matchPath empty", func(t *testing.T) {
		s := &bundlev1.PatchSelector{MatchPath: &bundlev1.PatchSelectorMatchPath{}}
		_, err := compileSelector(ctx, s, values)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "no strict, glob or regexp defined for path matcher")
	})

	t.Run("matchPath invalid template", func(t *testing.T) {
		s := &bundlev1.PatchSelector{MatchPath: &bundlev1.PatchSelectorMatchPath{Strict: "{{ bad"}}
		_, err := compileSelector(ctx, s, values)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to evaluate template before matchPath build")
	})

	t.Run("jmesPath invalid", func(t *testing.T) {
		s := &bundlev1.PatchSelector{JmesPath: "["}
		_, err := compileSelector(ctx, s, values)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to compile jmesPath expression")
	})

	t.Run("matchSecret strict", func(t *testing.T) {
		s := &bundlev1.PatchSelector{MatchSecret: &bundlev1.PatchSelectorMatchSecret{Strict: "foo"}}
		spec, err := compileSelector(ctx, s, values)
		assert.NoError(t, err)
		assert.NotNil(t, spec)
	})

	t.Run("matchSecret empty", func(t *testing.T) {
		s := &bundlev1.PatchSelector{MatchSecret: &bundlev1.PatchSelectorMatchSecret{}}
		_, err := compileSelector(ctx, s, values)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "no strict, glob or regexp defined for secret matcher")
	})

	t.Run("matchSecret invalid regex does not panic", func(t *testing.T) {
		// Regression: the error branch previously dereferenced s.MatchPath (nil here).
		s := &bundlev1.PatchSelector{MatchSecret: &bundlev1.PatchSelectorMatchSecret{Regex: "["}}
		_, err := compileSelector(ctx, s, values)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to compile matchSecret regexp")
	})

	t.Run("rego file missing", func(t *testing.T) {
		s := &bundlev1.PatchSelector{RegoFile: "/nonexistent/path.rego"}
		_, err := compileSelector(ctx, s, values)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to open rego policy file")
	})

	t.Run("no selector specified", func(t *testing.T) {
		_, err := compileSelector(ctx, &bundlev1.PatchSelector{}, values)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "no supported selector specified")
	})
}

func Test_applyPackagePathPatch_Gaps(t *testing.T) {
	values := map[string]any{}

	t.Run("nil operation", func(t *testing.T) {
		_, err := applyPackagePathPatch("foo", nil, values)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "nil operation")
	})

	t.Run("invalid template", func(t *testing.T) {
		op := &bundlev1.PatchPackagePath{Template: "{{ bad"}
		_, err := applyPackagePathPatch("foo", op, values)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to execute package name template")
	})

	t.Run("valid", func(t *testing.T) {
		op := &bundlev1.PatchPackagePath{Template: "application/foo"}
		out, err := applyPackagePathPatch("foo", op, values)
		assert.NoError(t, err)
		assert.Equal(t, "application/foo", out)
	})
}

func Test_applySecretPatch_Gaps(t *testing.T) {
	values := map[string]any{}

	t.Run("nil secrets", func(t *testing.T) {
		err := applySecretPatch(nil, &bundlev1.PatchSecret{}, values)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "nil secrets")
	})

	t.Run("nil patch", func(t *testing.T) {
		err := applySecretPatch(&bundlev1.SecretChain{}, nil, values)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "nil patch")
	})

	t.Run("annotations", func(t *testing.T) {
		secrets := &bundlev1.SecretChain{}
		op := &bundlev1.PatchSecret{Annotations: &bundlev1.PatchOperation{Add: map[string]string{"k": "v"}}}
		err := applySecretPatch(secrets, op, values)
		assert.NoError(t, err)
		assert.Equal(t, "v", secrets.Annotations["k"])
	})

	t.Run("labels", func(t *testing.T) {
		secrets := &bundlev1.SecretChain{}
		op := &bundlev1.PatchSecret{Labels: &bundlev1.PatchOperation{Add: map[string]string{"k": "v"}}}
		err := applySecretPatch(secrets, op, values)
		assert.NoError(t, err)
		assert.Equal(t, "v", secrets.Labels["k"])
	})

	t.Run("invalid template not json", func(t *testing.T) {
		secrets := &bundlev1.SecretChain{}
		op := &bundlev1.PatchSecret{Template: "not json"}
		err := applySecretPatch(secrets, op, values)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to valudate rendered secret template")
	})

	t.Run("kv", func(t *testing.T) {
		secrets := &bundlev1.SecretChain{Data: []*bundlev1.KV{{Key: "k", Value: []byte("v")}}}
		op := &bundlev1.PatchSecret{Kv: &bundlev1.PatchOperation{}}
		err := applySecretPatch(secrets, op, values)
		assert.NoError(t, err)
	})
}

func Test_applyMapOperations_Gaps(t *testing.T) {
	values := map[string]any{}

	t.Run("nil map", func(t *testing.T) {
		err := applyMapOperations(nil, &bundlev1.PatchOperation{}, values)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "nil map")
	})

	t.Run("nil operation", func(t *testing.T) {
		err := applyMapOperations(map[string]string{}, nil, values)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "nil operation")
	})

	t.Run("removeKeys invalid regexp", func(t *testing.T) {
		input := map[string]string{"k": "v"}
		op := &bundlev1.PatchOperation{RemoveKeys: []string{"["}}
		err := applyMapOperations(input, op, values)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to compile regexp for key deletion")
	})

	t.Run("remove", func(t *testing.T) {
		input := map[string]string{"k": "v"}
		op := &bundlev1.PatchOperation{Remove: []string{"k"}}
		err := applyMapOperations(input, op, values)
		assert.NoError(t, err)
		assert.Empty(t, input)
	})

	t.Run("add invalid template", func(t *testing.T) {
		input := map[string]string{}
		op := &bundlev1.PatchOperation{Add: map[string]string{"{{ bad": "v"}}
		err := applyMapOperations(input, op, values)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to compile add map templates")
	})

	t.Run("update invalid template", func(t *testing.T) {
		input := map[string]string{}
		op := &bundlev1.PatchOperation{Update: map[string]string{"{{ bad": "v"}}
		err := applyMapOperations(input, op, values)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to compile update map templates")
	})

	t.Run("replaceKeys invalid template", func(t *testing.T) {
		input := map[string]string{"k": "v"}
		op := &bundlev1.PatchOperation{ReplaceKeys: map[string]string{"{{ bad": "v"}}
		err := applyMapOperations(input, op, values)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to compile replaceKeys map templates")
	})
}

func TestLint_Gaps(t *testing.T) {
	t.Run("nil reader", func(t *testing.T) {
		_, err := Lint(nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "reader is nil")
	})

	t.Run("valid patch", func(t *testing.T) {
		data, err := os.ReadFile("../../../test/fixtures/patch/valid/add-package.yaml")
		assert.NoError(t, err)
		errs, err := Lint(strings.NewReader(string(data)))
		assert.NoError(t, err)
		assert.Nil(t, errs)
	})

	t.Run("invalid patch", func(t *testing.T) {
		// A JSON array is valid YAML/JSON but violates the patch object schema.
		errs, err := Lint(strings.NewReader(`[1, 2, 3]`))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "patch not valid")
		assert.NotNil(t, errs)
	})
}
