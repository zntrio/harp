// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package operation

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	bundlev1 "zntr.io/harp/v2/api/gen/go/harp/bundle/v1"
	"zntr.io/harp/v2/pkg/bundle/secret"
	"zntr.io/harp/v2/pkg/vault/kv"
	"zntr.io/harp/v2/test/vaulttest"
)

func Test_Importer_Run(t *testing.T) {
	srv := vaulttest.NewServer()
	defer srv.Close()

	// Seed one secret so the "application" mount is registered.
	srv.PutSecret("application/seed", map[string]any{"x": "y"})

	payload, err := secret.Pack("value")
	require.NoError(t, err)

	newPackage := func(name string, secrets ...*bundlev1.KV) *bundlev1.Package {
		p := &bundlev1.Package{Name: name}
		if len(secrets) > 0 {
			p.Secrets = &bundlev1.SecretChain{Data: secrets}
		}
		return p
	}

	t.Run("writes packed secret", func(t *testing.T) {
		b := &bundlev1.Bundle{Packages: []*bundlev1.Package{
			newPackage("application/secret/foo", &bundlev1.KV{Key: "key", Type: "string", Value: payload}),
		}}
		op := Importer(srv.Client(), b, "", false, false, 1)
		require.NoError(t, op.Run(context.Background()))

		data, ok := srv.Secret("application/secret/foo")
		require.True(t, ok)
		require.Equal(t, "value", data["key"])
	})

	t.Run("skips package without secrets", func(t *testing.T) {
		b := &bundlev1.Bundle{Packages: []*bundlev1.Package{
			newPackage("application/secret/empty"),
		}}
		op := Importer(srv.Client(), b, "", false, false, 0)
		require.NoError(t, op.Run(context.Background()))

		_, ok := srv.Secret("application/secret/empty")
		require.False(t, ok)
	})

	t.Run("applies prefix", func(t *testing.T) {
		b := &bundlev1.Bundle{Packages: []*bundlev1.Package{
			newPackage("secret/prefixed", &bundlev1.KV{Key: "key", Type: "string", Value: payload}),
		}}
		op := Importer(srv.Client(), b, "application", false, false, 1)
		require.NoError(t, op.Run(context.Background()))

		data, ok := srv.Secret("application/secret/prefixed")
		require.True(t, ok)
		require.Equal(t, "value", data["key"])
	})

	t.Run("embeds metadata as data when custom metadata is disabled", func(t *testing.T) {
		b := &bundlev1.Bundle{Packages: []*bundlev1.Package{{
			Name:        "application/secret/meta",
			Annotations: map[string]string{"note": "hello"},
			Labels:      map[string]string{"env": "prod"},
			Secrets: &bundlev1.SecretChain{
				Data: []*bundlev1.KV{{Key: "key", Type: "string", Value: payload}},
			},
		}}}
		op := Importer(srv.Client(), b, "", true, false, 1)
		require.NoError(t, op.Run(context.Background()))

		data, ok := srv.Secret("application/secret/meta")
		require.True(t, ok)
		require.Equal(t, "value", data["key"])

		meta, ok := data[kv.VaultMetadataDataKey].(map[string]any)
		require.True(t, ok)
		require.Equal(t, "hello", meta["note"])
		require.Equal(t, "prod", meta["label#env"])
	})

	t.Run("fails on unpack error", func(t *testing.T) {
		b := &bundlev1.Bundle{Packages: []*bundlev1.Package{
			newPackage("application/secret/bad", &bundlev1.KV{Key: "key", Type: "string", Value: []byte("garbage")}),
		}}
		op := Importer(srv.Client(), b, "", false, false, 1)
		require.Error(t, op.Run(context.Background()))
	})
}
