// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package vault

import (
	"context"
	"regexp"
	"testing"

	"github.com/hashicorp/vault/api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	bundlev1 "zntr.io/harp/v2/api/gen/go/harp/bundle/v1"
)

func Test_matchPathRule(t *testing.T) {
	regexps := []*regexp.Regexp{regexp.MustCompile(`^foo`), regexp.MustCompile(`bar$`)}
	assert.True(t, matchPathRule("foobar", regexps))
	assert.False(t, matchPathRule("baz", regexps))
	assert.False(t, matchPathRule("anything", []*regexp.Regexp{}))
}

func Test_collect(t *testing.T) {
	regexps := []*regexp.Regexp{regexp.MustCompile(`^foo`)}
	input := []string{"foo1", "bar1", "foo2"}
	assert.Equal(t, []string{"foo1", "foo2"}, collect(input, regexps, true))
	assert.Equal(t, []string{"bar1"}, collect(input, regexps, false))
}

func Test_Options_setters(t *testing.T) {
	opts := &options{}
	require.NoError(t, WithSecretMetadata(true)(opts))
	assert.True(t, opts.withSecretMetadata)
	require.NoError(t, WithVaultMetadata(true)(opts))
	assert.True(t, opts.withVaultMetadata)
	require.NoError(t, WithMaxWorkerCount(8)(opts))
	assert.Equal(t, int64(8), opts.workerCount)
	require.NoError(t, WithContinueOnError(true)(opts))
	assert.True(t, opts.continueOnError)
}

func Test_Pull_Errors(t *testing.T) {
	_, err := Pull(context.Background(), nil, []string{"foo"})
	assert.Error(t, err)

	client, err := api.NewClient(api.DefaultConfig())
	require.NoError(t, err)
	_, err = Pull(context.Background(), client, []string{})
	assert.Error(t, err)
}

func Test_Push_Errors(t *testing.T) {
	err := Push(context.Background(), nil, nil)
	assert.Error(t, err)

	err = Push(context.Background(), &bundlev1.Bundle{}, nil)
	assert.Error(t, err)
}
