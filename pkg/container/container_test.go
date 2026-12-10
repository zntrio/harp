// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package container

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"testing"

	"github.com/awnumar/memguard"
	"github.com/stretchr/testify/assert"

	containerv1 "zntr.io/harp/v2/api/gen/go/harp/container/v1"
	"zntr.io/harp/v2/pkg/container/identity/key"
	v1 "zntr.io/harp/v2/pkg/container/seal/v1"
	"zntr.io/harp/v2/pkg/sdk/security/crypto/extra25519"
)

// buildStream writes the container magic, version and raw content to a buffer.
func buildStream(t *testing.T, magic uint32, version uint16, content []byte) *bytes.Buffer {
	t.Helper()
	buf := &bytes.Buffer{}
	assert.NoError(t, binary.Write(buf, binary.BigEndian, magic))
	assert.NoError(t, binary.Write(buf, binary.BigEndian, version))
	if len(content) > 0 {
		_, err := buf.Write(content)
		assert.NoError(t, err)
	}
	return buf
}

func Test_Options(t *testing.T) {
	t.Run("WithPreSharedKey", func(t *testing.T) {
		opts := &Options{}
		psk := memguard.NewBufferFromBytes([]byte("psk"))
		WithPreSharedKey(psk)(opts)
		assert.Equal(t, psk, opts.psk)
	})

	t.Run("WithPeerPublicKeys", func(t *testing.T) {
		opts := &Options{}
		peers := []string{"v1.sk.aaaa"}
		WithPeerPublicKeys(peers)(opts)
		assert.Equal(t, peers, opts.peersPublicKey)
	})
}

func Test_IsSealed(t *testing.T) {
	t.Run("nil container", func(t *testing.T) {
		assert.False(t, IsSealed(nil))
	})

	t.Run("nil headers", func(t *testing.T) {
		assert.False(t, IsSealed(&containerv1.Container{}))
	})

	t.Run("not sealed content type", func(t *testing.T) {
		c := &containerv1.Container{Headers: &containerv1.Header{ContentType: "other", SealVersion: 1}}
		assert.False(t, IsSealed(c))
	})

	t.Run("seal version zero", func(t *testing.T) {
		c := &containerv1.Container{Headers: &containerv1.Header{ContentType: containerSealedContentType, SealVersion: 0}}
		assert.False(t, IsSealed(c))
	})

	t.Run("sealed", func(t *testing.T) {
		c := &containerv1.Container{Headers: &containerv1.Header{ContentType: containerSealedContentType, SealVersion: 1}}
		assert.True(t, IsSealed(c))
	})
}

func Test_Load_Errors(t *testing.T) {
	t.Run("nil reader", func(t *testing.T) {
		_, err := Load(nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "nil reader")
	})

	t.Run("invalid magic", func(t *testing.T) {
		_, err := Load(buildStream(t, 0xDEADBEEF, containerVersion, []byte("x")))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid magic signature")
	})

	t.Run("invalid version", func(t *testing.T) {
		_, err := Load(buildStream(t, containerMagic, 0x9999, []byte("x")))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid container version")
	})

	t.Run("empty content", func(t *testing.T) {
		_, err := Load(buildStream(t, containerMagic, containerVersion, nil))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "container is empty")
	})

	t.Run("invalid protobuf", func(t *testing.T) {
		_, err := Load(buildStream(t, containerMagic, containerVersion, []byte{0xFF, 0xFF, 0xFF}))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to decode content as container")
	})
}

func Test_Dump_Errors(t *testing.T) {
	t.Run("nil writer", func(t *testing.T) {
		err := Dump(nil, &containerv1.Container{})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "nil writer")
	})

	t.Run("nil container", func(t *testing.T) {
		err := Dump(&bytes.Buffer{}, nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "nil container")
	})
}

func Test_Unseal_Errors(t *testing.T) {
	t.Run("nil container", func(t *testing.T) {
		_, err := Unseal(nil, memguard.NewBufferFromBytes([]byte("id")))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "nil container")
	})

	t.Run("nil headers", func(t *testing.T) {
		_, err := Unseal(&containerv1.Container{}, memguard.NewBufferFromBytes([]byte("id")))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "nil container headers")
	})

	t.Run("nil identity", func(t *testing.T) {
		c := &containerv1.Container{Headers: &containerv1.Header{ContentType: containerSealedContentType, SealVersion: 1}}
		_, err := Unseal(c, nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "without container key")
	})

	t.Run("not a sealed container", func(t *testing.T) {
		c := &containerv1.Container{Headers: &containerv1.Header{ContentType: "other"}}
		_, err := Unseal(c, memguard.NewBufferFromBytes([]byte("id")))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to unseal container")
	})
}

func Test_Seal_Errors(t *testing.T) {
	t.Run("nil container", func(t *testing.T) {
		_, err := Seal(rand.Reader, nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "nil container")
	})

	t.Run("already sealed", func(t *testing.T) {
		c := &containerv1.Container{Headers: &containerv1.Header{ContentType: containerSealedContentType, SealVersion: 1}}
		_, err := Seal(rand.Reader, c)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "already sealed")
	})

	t.Run("invalid key", func(t *testing.T) {
		c := &containerv1.Container{Headers: &containerv1.Header{}}
		_, err := Seal(rand.Reader, c, WithPeerPublicKeys([]string{"invalid-key"}))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid key")
	})

	t.Run("mixed versions", func(t *testing.T) {
		c := &containerv1.Container{Headers: &containerv1.Header{}}
		_, err := Seal(rand.Reader, c, WithPeerPublicKeys([]string{"v1.sk.aaaa", "v2.sk.bbbb"}))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "mixed versions")
	})

	t.Run("unsupported algorithm", func(t *testing.T) {
		c := &containerv1.Container{Headers: &containerv1.Header{}}
		_, err := Seal(rand.Reader, c)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unsupported sealing algorithm")
	})
}

func Test_Seal_KeyConversion(t *testing.T) {
	t.Run("v1 identity key", func(t *testing.T) {
		_, pub, err := key.Ed25519(rand.Reader)
		assert.NoError(t, err)
		c := &containerv1.Container{Headers: &containerv1.Header{}}
		sealed, err := Seal(rand.Reader, c, WithPeerPublicKeys([]string{pub}))
		assert.NoError(t, err)
		assert.NotNil(t, sealed)
		assert.True(t, IsSealed(sealed))
	})

	t.Run("v2 identity key", func(t *testing.T) {
		_, pub, err := key.P384(rand.Reader)
		assert.NoError(t, err)
		c := &containerv1.Container{Headers: &containerv1.Header{}}
		sealed, err := Seal(rand.Reader, c, WithPeerPublicKeys([]string{pub}))
		assert.NoError(t, err)
		assert.NotNil(t, sealed)
		assert.True(t, IsSealed(sealed))
	})

	t.Run("v3 identity key", func(t *testing.T) {
		_, pub, err := key.PQC(rand.Reader)
		assert.NoError(t, err)
		c := &containerv1.Container{Headers: &containerv1.Header{}}
		sealed, err := Seal(rand.Reader, c, WithPeerPublicKeys([]string{pub}))
		assert.NoError(t, err)
		assert.NotNil(t, sealed)
		assert.True(t, IsSealed(sealed))
	})
}

func Test_SealUnseal_RoundTrip(t *testing.T) {
	jwk, pub, err := key.Ed25519(rand.Reader)
	assert.NoError(t, err)

	c := &containerv1.Container{Headers: &containerv1.Header{}, Raw: []byte("payload")}
	sealed, err := Seal(rand.Reader, c, WithPeerPublicKeys([]string{pub}))
	assert.NoError(t, err)
	assert.True(t, IsSealed(sealed))

	// Derive the x25519 sealing private key from the ed25519 identity private key.
	ed25519Priv, err := base64.RawURLEncoding.DecodeString(jwk.D)
	assert.NoError(t, err)
	var x25519Priv [32]byte
	extra25519.PrivateKeyToCurve25519(&x25519Priv, ed25519Priv)
	identity := memguard.NewBufferFromBytes(
		[]byte(v1.PrivateKeyPrefix + base64.RawURLEncoding.EncodeToString(x25519Priv[:])))

	unsealed, err := Unseal(sealed, identity)
	assert.NoError(t, err)
	assert.NotNil(t, unsealed)
}
