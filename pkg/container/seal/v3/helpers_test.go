// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package v3

import (
	"crypto/rand"
	"testing"

	"github.com/awnumar/memguard"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	containerv1 "zntr.io/harp/v2/api/gen/go/harp/container/v1"
)

func Test_sealInfo(t *testing.T) {
	info := sealInfo(nil)
	assert.Equal(t, []byte(infoDomain), info)

	psk := memguard.NewBufferFromBytes([]byte("preshared-key-material"))
	info = sealInfo(psk)
	assert.Equal(t, append([]byte(infoDomain), psk.Bytes()...), info)
	assert.NotEqual(t, []byte(infoDomain), info)
}

func Test_encrypt_decrypt(t *testing.T) {
	var key [payloadKeySize]byte
	_, err := rand.Read(key[:])
	require.NoError(t, err)

	plaintext := []byte("the quick brown fox jumps over the lazy dog")

	ciphertext, err := encrypt(rand.Reader, plaintext, &key)
	require.NoError(t, err)

	decrypted, err := decrypt(ciphertext, &key)
	require.NoError(t, err)
	assert.Equal(t, plaintext, decrypted)

	// Tampered ciphertext must not open
	tampered := append([]byte{}, ciphertext...)
	tampered[len(tampered)-1] ^= 0x01
	_, err = decrypt(tampered, &key)
	assert.Error(t, err)

	// Truncated ciphertext must not open
	_, err = decrypt(ciphertext[:nonceSize], &key)
	assert.Error(t, err)
}

func Test_recipientIdentifier(t *testing.T) {
	a := &adapter{}

	pub1, _, err := a.GenerateKey()
	require.NoError(t, err)
	pub2, _, err := a.GenerateKey()
	require.NoError(t, err)

	pks1, err := a.publicKeys(pub1)
	require.NoError(t, err)
	pks2, err := a.publicKeys(pub2)
	require.NoError(t, err)

	id1, err := recipientIdentifier(pks1[0].Bytes())
	require.NoError(t, err)
	assert.Len(t, id1, identifierSize)

	// Deterministic
	id1Again, err := recipientIdentifier(pks1[0].Bytes())
	require.NoError(t, err)
	assert.Equal(t, id1, id1Again)

	// Different keys, different identifiers
	id2, err := recipientIdentifier(pks2[0].Bytes())
	require.NoError(t, err)
	assert.NotEqual(t, id1, id2)
}

func Test_computeProtectedHash(t *testing.T) {
	headerHash := make([]byte, 64)
	content := []byte("container content")

	protected := computeProtectedHash(headerHash, content)

	// Domain separation prefix
	assert.Equal(t, byte(signatureDomain[len(signatureDomain)-1]), protected[len(signatureDomain)-1])
	assert.Equal(t, byte(0x00), protected[len(signatureDomain)])

	// Deterministic
	assert.Equal(t, protected, computeProtectedHash(headerHash, content))

	// Content binding
	other := computeProtectedHash(headerHash, []byte("other content"))
	assert.NotEqual(t, protected, other)
}

func Test_computeHeaderHash(t *testing.T) {
	headers := &containerv1.Header{
		ContentType: containerSealedContentType,
		SealVersion: SealVersion,
	}

	hash, err := computeHeaderHash(headers)
	require.NoError(t, err)
	assert.Len(t, hash, 64)

	// Deterministic
	hashAgain, err := computeHeaderHash(headers)
	require.NoError(t, err)
	assert.Equal(t, hash, hashAgain)

	// Nil headers
	_, err = computeHeaderHash(nil)
	assert.Error(t, err)
}
