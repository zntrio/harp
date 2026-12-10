// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package rego_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	bundlev1 "zntr.io/harp/v2/api/gen/go/harp/bundle/v1"
	"zntr.io/harp/v2/pkg/bundle/ruleset/engine"
	zntrrego "zntr.io/harp/v2/pkg/bundle/ruleset/engine/rego"
)

// testPolicy defines a harp.compliant rule that is true only for a
// CSO-compliant package name.
const testPolicy = `package harp

default compliant = false

compliant {
	input.name == "meta/foo/bar"
}
`

func Test_RegoEngine_New(t *testing.T) {
	eng, err := zntrrego.New(context.Background(), strings.NewReader(testPolicy))
	require.NoError(t, err)
	assert.NotNil(t, eng)
}

func Test_RegoEngine_New_InvalidPolicy(t *testing.T) {
	_, err := zntrrego.New(context.Background(), strings.NewReader("this is not rego"))
	assert.Error(t, err)
}

func Test_RegoEngine_EvaluatePackage(t *testing.T) {
	eng, err := zntrrego.New(context.Background(), strings.NewReader(testPolicy))
	require.NoError(t, err)

	err = eng.EvaluatePackage(context.Background(), nil)
	assert.Error(t, err)

	compliant := &bundlev1.Package{Name: "meta/foo/bar"}
	err = eng.EvaluatePackage(context.Background(), compliant)
	assert.NoError(t, err)

	nonCompliant := &bundlev1.Package{Name: "other/pkg"}
	err = eng.EvaluatePackage(context.Background(), nonCompliant)
	assert.ErrorIs(t, err, engine.ErrRuleNotValid)
}
