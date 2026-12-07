// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package key

import (
	"bytes"
	"crypto/mldsa"
	"crypto/rand"
	"encoding/base64"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPQC_Generator(t *testing.T) {
	jwk, pub, err := PQC(rand.Reader)
	require.NoError(t, err)

	// Identity public key is the HPKE sealing key
	assert.True(t, strings.HasPrefix(pub, V3IdentityPublicKeyPrefix))

	// Sealing sub-pair: RFC 9964 AKP JWK
	require.NotNil(t, jwk.Sealing)
	assert.Equal(t, "AKP", jwk.Sealing.Kty)
	assert.Equal(t, "HPKE-10-KE", jwk.Sealing.Alg)
	hpkePubRaw, err := base64.RawURLEncoding.DecodeString(jwk.Sealing.Pub)
	require.NoError(t, err)
	assert.Len(t, hpkePubRaw, hpkePublicKeySize)
	hpkePrivRaw, err := base64.RawURLEncoding.DecodeString(jwk.Sealing.Priv)
	require.NoError(t, err)
	assert.Len(t, hpkePrivRaw, hpkePrivateKeySize)

	// Signing sub-pair: RFC 9964 AKP JWK
	require.NotNil(t, jwk.Signing)
	assert.Equal(t, "AKP", jwk.Signing.Kty)
	assert.Equal(t, "ML-DSA-65", jwk.Signing.Alg)
	mlPubRaw, err := base64.RawURLEncoding.DecodeString(jwk.Signing.Pub)
	require.NoError(t, err)
	assert.Len(t, mlPubRaw, mldsa.MLDSA65PublicKeySize)
	mlPrivRaw, err := base64.RawURLEncoding.DecodeString(jwk.Signing.Priv)
	require.NoError(t, err)
	assert.Len(t, mlPrivRaw, mldsa.PrivateKeySize)

	// The identity public key matches the sealing sub-pair
	assert.Equal(t, pub, V3IdentityPublicKeyPrefix+jwk.Sealing.Pub)
}

func TestPQC_Deterministic(t *testing.T) {
	jwk1, pub1, err := PQC(bytes.NewReader(make([]byte, 64)))
	require.NoError(t, err)
	jwk2, pub2, err := PQC(bytes.NewReader(make([]byte, 64)))
	require.NoError(t, err)

	assert.Equal(t, pub1, pub2)
	assert.Equal(t, jwk1.Sealing.Priv, jwk2.Sealing.Priv)
	assert.Equal(t, jwk1.Signing.Priv, jwk2.Signing.Priv)
}

func TestFromString_V3(t *testing.T) {
	jwk, pub, err := PQC(rand.Reader)
	require.NoError(t, err)

	t.Run("sealing public key", func(t *testing.T) {
		k, err := FromString(pub)
		require.NoError(t, err)
		assert.Equal(t, uint32(3), k.version)

		// String round-trip
		assert.Equal(t, pub, k.String())

		// SealingKey swaps the prefix on the same bytes
		sk := k.SealingKey()
		assert.True(t, strings.HasPrefix(sk, "v3.sk."))
		skRaw, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(sk, "v3.sk."))
		require.NoError(t, err)
		pubRaw, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(pub, V3IdentityPublicKeyPrefix))
		require.NoError(t, err)
		assert.Equal(t, pubRaw, skRaw)
	})

	t.Run("signing public key", func(t *testing.T) {
		spk := V3SigningPublicKeyPrefix + jwk.Signing.Pub
		k, err := FromString(spk)
		require.NoError(t, err)
		assert.Equal(t, uint32(3), k.version)

		// String round-trip
		assert.Equal(t, spk, k.String())

		// The signing key has no sealing conversion
		assert.Empty(t, k.SealingKey())
	})

	t.Run("invalid sizes", func(t *testing.T) {
		_, err := FromString(V3IdentityPublicKeyPrefix + "tooshort")
		assert.Error(t, err)
		_, err = FromString(V3SigningPublicKeyPrefix + "tooshort")
		assert.Error(t, err)
	})
}

func TestJSONWebKey_Sign_V3(t *testing.T) {
	jwk, _, err := PQC(rand.Reader)
	require.NoError(t, err)

	k, err := FromString(V3SigningPublicKeyPrefix + jwk.Signing.Pub)
	require.NoError(t, err)

	message := []byte("identity document")
	sig, err := jwk.Sign(message)
	require.NoError(t, err)

	sigRaw, err := base64.RawURLEncoding.DecodeString(sig)
	require.NoError(t, err)
	assert.Len(t, sigRaw, mldsa.MLDSA65SignatureSize)

	// The signing key verifies its own signature
	assert.True(t, k.Verify(message, sigRaw))
	assert.False(t, k.Verify([]byte("other message"), sigRaw))
}

func TestJSONWebKey_Sign_V3_MissingSigningKey(t *testing.T) {
	_, err := (&JSONWebKey{
		Kty: "PQC",
		Sealing: &PQCJWK{
			Kty:  "AKP",
			Alg:  "HPKE-10-KE",
			Pub:  strings.Repeat("A", hpkePublicKeySize*4/3),
			Priv: strings.Repeat("B", 44),
		},
	}).Sign([]byte("message"))
	assert.Error(t, err)
}

func TestJSONWebKey_RecoveryKey_V3(t *testing.T) {
	jwk, _, err := PQC(rand.Reader)
	require.NoError(t, err)

	rk, err := jwk.RecoveryKey()
	require.NoError(t, err)
	assert.Equal(t, "v3.ck."+jwk.Sealing.Priv, rk)
}
