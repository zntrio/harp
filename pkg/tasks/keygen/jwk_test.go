// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package keygen

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/lestrrat-go/jwx/v4/jwa"
	"github.com/stretchr/testify/require"
	"zntr.io/harp/v2/pkg/tasks"
)

// errWriterProvider is a WriterProvider that always fails.
func errWriterProvider(err error) tasks.WriterProvider {
	return func(ctx context.Context) (io.Writer, error) { return nil, err }
}

func TestJWKTask_Run(t *testing.T) {
	t.Run("unknown algorithm", func(t *testing.T) {
		tsk := &JWKTask{SignatureAlgorithm: "NOPE", OutputWriter: errWriterProvider(nil)}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("hash algorithm unsupported", func(t *testing.T) {
		tsk := &JWKTask{SignatureAlgorithm: "HS256", OutputWriter: errWriterProvider(nil)}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("ec key size mismatch", func(t *testing.T) {
		tsk := &JWKTask{SignatureAlgorithm: "ES256", KeySize: 512, OutputWriter: errWriterProvider(nil)}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("rsa too short", func(t *testing.T) {
		tsk := &JWKTask{SignatureAlgorithm: "RS256", KeySize: 1024, OutputWriter: errWriterProvider(nil)}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("writer error", func(t *testing.T) {
		tsk := &JWKTask{SignatureAlgorithm: "ES256", OutputWriter: errWriterProvider(errors.New("boom"))}
		require.Error(t, tsk.Run(context.Background()))
	})

	for _, alg := range []string{"ES256", "ES384", "ES512", "EdDSA", "RS256", "PS256"} {
		t.Run("generates "+alg, func(t *testing.T) {
			var buf strings.Builder
			tsk := &JWKTask{
				SignatureAlgorithm: alg,
				KeyID:              "kid-1",
				OutputWriter:       func(ctx context.Context) (io.Writer, error) { return &buf, nil },
			}
			require.NoError(t, tsk.Run(context.Background()))

			var out map[string]any
			require.NoError(t, json.Unmarshal([]byte(buf.String()), &out))
			require.Equal(t, "kid-1", out["kid"])
			require.Equal(t, alg, out["alg"])
			require.Contains(t, out, "kty")
		})
	}
}

func TestJWKTask_keygenSig(t *testing.T) {
	tsk := &JWKTask{}
	_, _, err := tsk.keygenSig(jwa.NewSignatureAlgorithm("weird"), 0)
	require.Error(t, err)
}
