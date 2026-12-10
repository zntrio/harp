// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package vault

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	bundlev1 "zntr.io/harp/v2/api/gen/go/harp/bundle/v1"
	"zntr.io/harp/v2/pkg/bundle/secret"
	"zntr.io/harp/v2/test/vaulttest"
)

func Test_Pull(t *testing.T) {
	srv := vaulttest.NewServer()
	defer srv.Close()

	srv.PutSecret("application/secret/foo", map[string]any{"key": "value"})
	srv.PutSecret("application/secret/bar", map[string]any{"k2": int64(2)})
	srv.PutSecret("application/other/x", map[string]any{"x": "y"})

	t.Run("pulls a secret tree", func(t *testing.T) {
		b, err := Pull(context.Background(), srv.Client(), []string{"application/secret"})
		require.NoError(t, err)
		require.NotNil(t, b)
		require.Len(t, b.Packages, 2)

		pkgs := map[string]*bundlev1.Package{}
		for _, p := range b.Packages {
			pkgs[p.Name] = p
		}
		require.Contains(t, pkgs, "application/secret/foo")
		require.Contains(t, pkgs, "application/secret/bar")

		var unpacked string
		require.NoError(t, secret.Unpack(pkgs["application/secret/foo"].Secrets.Data[0].Value, &unpacked))
		require.Equal(t, "value", unpacked)
		require.Equal(t, uint32(1), pkgs["application/secret/foo"].Secrets.Version)
	})

	t.Run("pulls a leaf", func(t *testing.T) {
		b, err := Pull(context.Background(), srv.Client(), []string{"application/secret/foo"})
		require.NoError(t, err)
		require.Len(t, b.Packages, 1)
		require.Equal(t, "application/secret/foo", b.Packages[0].Name)
	})

	t.Run("filters paths with includes", func(t *testing.T) {
		b, err := Pull(context.Background(), srv.Client(),
			[]string{"application/secret", "application/other"},
			WithIncludePath(`^application/secret$`))
		require.NoError(t, err)
		require.Len(t, b.Packages, 2)
	})

	t.Run("filters paths with excludes", func(t *testing.T) {
		b, err := Pull(context.Background(), srv.Client(),
			[]string{"application/secret", "application/other"},
			WithExcludePath(`other$`))
		require.NoError(t, err)
		require.Len(t, b.Packages, 2)
	})
}

func Test_Push(t *testing.T) {
	srv := vaulttest.NewServer()
	defer srv.Close()

	// Seed one secret so the "application" mount is registered.
	srv.PutSecret("application/seed", map[string]any{"x": "y"})

	payload, err := secret.Pack("value")
	require.NoError(t, err)

	bundleWith := func(names ...string) *bundlev1.Bundle {
		b := &bundlev1.Bundle{}
		for _, n := range names {
			b.Packages = append(b.Packages, &bundlev1.Package{
				Name: n,
				Secrets: &bundlev1.SecretChain{
					Data: []*bundlev1.KV{{Key: "key", Type: "string", Value: payload}},
				},
			})
		}
		return b
	}

	t.Run("pushes a bundle", func(t *testing.T) {
		require.NoError(t, Push(context.Background(), bundleWith("application/secret/foo"), srv.Client()))

		data, ok := srv.Secret("application/secret/foo")
		require.True(t, ok)
		require.Equal(t, "value", data["key"])
	})

	t.Run("pushes with prefix", func(t *testing.T) {
		require.NoError(t, Push(context.Background(), bundleWith("secret/prefixed"), srv.Client(), WithPrefix("application")))

		data, ok := srv.Secret("application/secret/prefixed")
		require.True(t, ok)
		require.Equal(t, "value", data["key"])
	})

	t.Run("pushes with excludes", func(t *testing.T) {
		require.NoError(t, Push(context.Background(),
			bundleWith("application/secret/keep", "application/secret/drop"),
			srv.Client(), WithExcludePath(`drop$`)))

		_, ok := srv.Secret("application/secret/keep")
		require.True(t, ok)
		_, ok = srv.Secret("application/secret/drop")
		require.False(t, ok)
	})

	t.Run("pushes with includes", func(t *testing.T) {
		require.NoError(t, Push(context.Background(),
			bundleWith("application/secret/inc", "application/secret/exc"),
			srv.Client(), WithIncludePath(`inc$`)))

		_, ok := srv.Secret("application/secret/inc")
		require.True(t, ok)
		_, ok = srv.Secret("application/secret/exc")
		require.False(t, ok)
	})
}
