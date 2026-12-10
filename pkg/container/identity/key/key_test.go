// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package key

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// errReader fails every read.
type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, errors.New("boom") }

func Test_Generators(t *testing.T) {
	t.Run("legacy", func(t *testing.T) {
		jwk, pub, err := Legacy(rand.Reader)
		assert.NoError(t, err)
		assert.NotNil(t, jwk)
		assert.NotEmpty(t, pub)
	})

	t.Run("ed25519", func(t *testing.T) {
		jwk, pub, err := Ed25519(rand.Reader)
		assert.NoError(t, err)
		assert.NotNil(t, jwk)
		assert.True(t, strings.HasPrefix(pub, V1IdentityPublicKeyPrefix))
	})

	t.Run("p384", func(t *testing.T) {
		jwk, pub, err := P384(rand.Reader)
		assert.NoError(t, err)
		assert.NotNil(t, jwk)
		assert.True(t, strings.HasPrefix(pub, V2IdentityPublicKeyPrefix))
	})

	t.Run("pqc", func(t *testing.T) {
		jwk, pub, err := PQC(rand.Reader)
		assert.NoError(t, err)
		assert.NotNil(t, jwk)
		assert.True(t, strings.HasPrefix(pub, V3IdentityPublicKeyPrefix))
		assert.NotNil(t, jwk.Sealing)
		assert.NotNil(t, jwk.Signing)
	})
}

func Test_Generators_InvalidRandom(t *testing.T) {
	gens := map[string]func(io.Reader) (*JSONWebKey, string, error){
		"legacy":  Legacy,
		"ed25519": Ed25519,
		"p384":    P384,
		"pqc":     PQC,
	}
	for name, gen := range gens {
		t.Run(name, func(t *testing.T) {
			jwk, pub, err := gen(errReader{})
			assert.Error(t, err)
			assert.Nil(t, jwk)
			assert.Empty(t, pub)
		})
	}
}

func Test_FromString(t *testing.T) {
	_, v1pub, _ := Ed25519(rand.Reader)
	_, v2pub, _ := P384(rand.Reader)
	pqcJWK, v3pub, _ := PQC(rand.Reader)

	t.Run("v1 ed25519", func(t *testing.T) {
		k, err := FromString(v1pub)
		assert.NoError(t, err)
		assert.NotNil(t, k)
		assert.Equal(t, uint32(1), k.version)
	})

	t.Run("v2 p384", func(t *testing.T) {
		k, err := FromString(v2pub)
		assert.NoError(t, err)
		assert.NotNil(t, k)
		assert.Equal(t, uint32(2), k.version)
	})

	t.Run("v3 hpke", func(t *testing.T) {
		k, err := FromString(v3pub)
		assert.NoError(t, err)
		assert.NotNil(t, k)
		assert.Equal(t, uint32(3), k.version)
	})

	t.Run("v3 mldsa signing", func(t *testing.T) {
		k, err := FromString(V3SigningPublicKeyPrefix + pqcJWK.Signing.Pub)
		assert.NoError(t, err)
		assert.NotNil(t, k)
		assert.Equal(t, uint32(3), k.version)
	})

	t.Run("invalid base64", func(t *testing.T) {
		_, err := FromString(V1IdentityPublicKeyPrefix + "!!!bad!!!")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to decode public key")
	})

	t.Run("invalid size", func(t *testing.T) {
		_, err := FromString(V1IdentityPublicKeyPrefix + base64.RawURLEncoding.EncodeToString([]byte("short")))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid public key size")
	})

	t.Run("unrecognized", func(t *testing.T) {
		_, err := FromString("unknown-prefix")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unrecognized key")
	})
}

func Test_Sign(t *testing.T) {
	t.Run("ed25519", func(t *testing.T) {
		jwk, _, _ := Ed25519(rand.Reader)
		sig, err := jwk.Sign([]byte("message"))
		assert.NoError(t, err)
		assert.NotEmpty(t, sig)
	})

	t.Run("p384", func(t *testing.T) {
		jwk, _, _ := P384(rand.Reader)
		sig, err := jwk.Sign([]byte("message"))
		assert.NoError(t, err)
		assert.NotEmpty(t, sig)
	})

	t.Run("pqc mldsa", func(t *testing.T) {
		jwk, _, _ := PQC(rand.Reader)
		sig, err := jwk.Sign([]byte("message"))
		assert.NoError(t, err)
		assert.NotEmpty(t, sig)
	})

	t.Run("pqc missing signing key", func(t *testing.T) {
		jwk := &JSONWebKey{Sealing: &PQCJWK{}}
		_, err := jwk.Sign([]byte("message"))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "missing signing key")
	})

	t.Run("invalid base64 private", func(t *testing.T) {
		jwk := &JSONWebKey{D: "!!!bad!!!", Crv: "Ed25519"}
		_, err := jwk.Sign([]byte("message"))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to decode private key")
	})

	t.Run("ed25519 invalid size", func(t *testing.T) {
		jwk := &JSONWebKey{D: base64.RawURLEncoding.EncodeToString([]byte("short")), Crv: "Ed25519"}
		_, err := jwk.Sign([]byte("message"))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid private key size")
	})
}

func Test_Verify(t *testing.T) {
	t.Run("ed25519", func(t *testing.T) {
		jwk, pub, _ := Ed25519(rand.Reader)
		msg := []byte("message")
		sig, err := jwk.Sign(msg)
		assert.NoError(t, err)
		sigRaw, err := base64.RawURLEncoding.DecodeString(sig)
		assert.NoError(t, err)
		k, err := FromString(pub)
		assert.NoError(t, err)
		assert.True(t, k.Verify(msg, sigRaw))
	})

	t.Run("p384", func(t *testing.T) {
		jwk, pub, _ := P384(rand.Reader)
		msg := []byte("message")
		sig, err := jwk.Sign(msg)
		assert.NoError(t, err)
		sigRaw, err := base64.RawURLEncoding.DecodeString(sig)
		assert.NoError(t, err)
		k, err := FromString(pub)
		assert.NoError(t, err)
		assert.True(t, k.Verify(msg, sigRaw))
	})

	t.Run("pqc mldsa", func(t *testing.T) {
		jwk, _, _ := PQC(rand.Reader)
		msg := []byte("message")
		sig, err := jwk.Sign(msg)
		assert.NoError(t, err)
		sigRaw, err := base64.RawURLEncoding.DecodeString(sig)
		assert.NoError(t, err)
		k, err := FromString(V3SigningPublicKeyPrefix + jwk.Signing.Pub)
		assert.NoError(t, err)
		assert.True(t, k.Verify(msg, sigRaw))
	})

	t.Run("wrong signature", func(t *testing.T) {
		_, pub, _ := Ed25519(rand.Reader)
		k, err := FromString(pub)
		assert.NoError(t, err)
		assert.False(t, k.Verify([]byte("message"), []byte("wrong")))
	})

	t.Run("unsupported key type", func(t *testing.T) {
		k := &Key{key: "unsupported"}
		assert.False(t, k.Verify([]byte("message"), []byte("sig")))
	})
}

func Test_String(t *testing.T) {
	_, v1pub, _ := Ed25519(rand.Reader)
	_, v2pub, _ := P384(rand.Reader)
	pqcJWK, _, _ := PQC(rand.Reader)

	t.Run("ed25519 round trip", func(t *testing.T) {
		k, err := FromString(v1pub)
		assert.NoError(t, err)
		assert.Equal(t, v1pub, k.String())
	})

	t.Run("p384 round trip", func(t *testing.T) {
		k, err := FromString(v2pub)
		assert.NoError(t, err)
		assert.Equal(t, v2pub, k.String())
	})

	t.Run("mldsa signing", func(t *testing.T) {
		k, err := FromString(V3SigningPublicKeyPrefix + pqcJWK.Signing.Pub)
		assert.NoError(t, err)
		assert.Equal(t, V3SigningPublicKeyPrefix+pqcJWK.Signing.Pub, k.String())
	})

	t.Run("unsupported", func(t *testing.T) {
		k := &Key{key: "unsupported"}
		assert.Empty(t, k.String())
	})
}

func Test_SealingKey(t *testing.T) {
	_, v1pub, _ := Ed25519(rand.Reader)
	_, v2pub, _ := P384(rand.Reader)

	t.Run("ed25519", func(t *testing.T) {
		k, err := FromString(v1pub)
		assert.NoError(t, err)
		assert.True(t, strings.HasPrefix(k.SealingKey(), "v1.sk."))
	})

	t.Run("p384", func(t *testing.T) {
		k, err := FromString(v2pub)
		assert.NoError(t, err)
		assert.True(t, strings.HasPrefix(k.SealingKey(), "v2.sk."))
	})

	t.Run("unsupported", func(t *testing.T) {
		k := &Key{key: "unsupported"}
		assert.Empty(t, k.SealingKey())
	})
}

func Test_RecoveryKey(t *testing.T) {
	t.Run("pqc sealing", func(t *testing.T) {
		jwk := &JSONWebKey{Sealing: &PQCJWK{Priv: "sealpriv"}}
		rk, err := jwk.RecoveryKey()
		assert.NoError(t, err)
		assert.Equal(t, "v3.ck.sealpriv", rk)
	})

	t.Run("legacy x25519", func(t *testing.T) {
		jwk := &JSONWebKey{D: base64.RawURLEncoding.EncodeToString([]byte("priv")), Crv: "X25519"}
		rk, err := jwk.RecoveryKey()
		assert.NoError(t, err)
		assert.NotEmpty(t, rk)
	})

	t.Run("ed25519", func(t *testing.T) {
		priv := make([]byte, ed25519.PrivateKeySize)
		jwk := &JSONWebKey{D: base64.RawURLEncoding.EncodeToString(priv), Crv: "Ed25519"}
		rk, err := jwk.RecoveryKey()
		assert.NoError(t, err)
		assert.True(t, strings.HasPrefix(rk, "v1.ck."))
	})

	t.Run("p384", func(t *testing.T) {
		jwk := &JSONWebKey{D: base64.RawURLEncoding.EncodeToString([]byte("priv")), Crv: "P-384"}
		rk, err := jwk.RecoveryKey()
		assert.NoError(t, err)
		assert.True(t, strings.HasPrefix(rk, "v2.ck."))
	})

	t.Run("invalid base64", func(t *testing.T) {
		jwk := &JSONWebKey{D: "!!!bad!!!", Crv: "Ed25519"}
		_, err := jwk.RecoveryKey()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "private key is invalid")
	})

	t.Run("unhandled format", func(t *testing.T) {
		jwk := &JSONWebKey{D: base64.RawURLEncoding.EncodeToString([]byte("x")), Crv: "Unknown"}
		_, err := jwk.RecoveryKey()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unhandled private key format")
	})
}
