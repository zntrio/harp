// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package cel_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	bundlev1 "zntr.io/harp/v2/api/gen/go/harp/bundle/v1"
	"zntr.io/harp/v2/pkg/bundle/ruleset/engine"
	celengine "zntr.io/harp/v2/pkg/bundle/ruleset/engine/cel"
)

func Test_CelEngine_New(t *testing.T) {
	eng, err := celengine.New([]string{`p.match_label("env")`})
	require.NoError(t, err)
	assert.NotNil(t, eng)
}

func Test_CelEngine_New_Errors(t *testing.T) {
	tests := []struct {
		name string
		exp  string
	}{
		{"parse error", `p.match_label(`},
		{"unknown function", `p.does_not_exist()`},
		{"non-bool output", `"not-a-bool"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := celengine.New([]string{tt.exp})
			assert.Error(t, err)
		})
	}
}

func Test_CelEngine_EvaluatePackage(t *testing.T) {
	eng, err := celengine.New([]string{`p.match_label("env")`})
	require.NoError(t, err)

	err = eng.EvaluatePackage(context.Background(), nil)
	assert.Error(t, err)

	compliant := &bundlev1.Package{Labels: map[string]string{"env": "prod"}}
	err = eng.EvaluatePackage(context.Background(), compliant)
	assert.NoError(t, err)

	nonCompliant := &bundlev1.Package{Labels: map[string]string{"tier": "front"}}
	err = eng.EvaluatePackage(context.Background(), nonCompliant)
	assert.ErrorIs(t, err, engine.ErrRuleNotValid)
}
