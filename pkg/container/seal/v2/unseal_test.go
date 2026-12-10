// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT
package v2

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"testing"

	"github.com/awnumar/memguard"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	containerv1 "zntr.io/harp/v2/api/gen/go/harp/container/v1"
)

// Test_Seal_Unseal_InvalidSignature builds a sealed container whose AEAD
// envelope is valid but whose inner signature was produced by a different
// ephemeral key than the one sealed into the container box. Unseal must reject
// it at the signature check.
func Test_Seal_Unseal_InvalidSignature(t *testing.T) {
	a := &adapter{}

	pubKey, privKey, err := a.GenerateKey()
	require.NoError(t, err)

	input := &containerv1.Container{
		Headers: &containerv1.Header{
			ContentEncoding: "gzip",
			ContentType:     "application/vnd.harp.v1.Bundle",
		},
		Raw: []byte{0x00, 0x00},
	}

	// Replicate the seal flow with the internal helpers.
	payloadKey, err := generatedEncryptionKey(rand.Reader)
	require.NoError(t, err)

	// The signing public key sealed into the container box belongs to sigPriv.
	sigPriv, encryptedPubSig, err := prepareSignature(rand.Reader, payloadKey)
	require.NoError(t, err)
	_ = sigPriv

	// Sign with a different ephemeral key than the one in the container box.
	wrongPriv, err := ecdsa.GenerateKey(signatureCurve, rand.Reader)
	require.NoError(t, err)

	encPriv, err := ecdsa.GenerateKey(encryptionCurve, rand.Reader)
	require.NoError(t, err)

	containerHeaders := &containerv1.Header{
		ContentType:         containerSealedContentType,
		EncryptionPublicKey: elliptic.MarshalCompressed(encPriv.Curve, encPriv.PublicKey.X, encPriv.PublicKey.Y),
		ContainerBox:        encryptedPubSig,
		Recipients:          []*containerv1.Recipient{},
		SealVersion:         SealVersion,
	}

	peersPublicKey, err := a.publicKeys(pubKey)
	require.NoError(t, err)
	for _, peerPublicKey := range peersPublicKey {
		recipient, errPack := packRecipient(rand.Reader, payloadKey, encPriv, peerPublicKey, nil)
		require.NoError(t, errPack)
		containerHeaders.Recipients = append(containerHeaders.Recipients, recipient)
	}

	content, containerSig, err := signContainer(wrongPriv, containerHeaders, input)
	require.NoError(t, err)

	encryptedPayload, err := encrypt(rand.Reader, append(containerSig, content...), payloadKey)
	require.NoError(t, err)

	sealed := &containerv1.Container{
		Headers: containerHeaders,
		Raw:     encryptedPayload,
	}

	// Unseal must fail: the signature does not verify against the box key.
	_, err = a.Unseal(sealed, memguard.NewBufferFromBytes([]byte(privKey)))
	assert.Error(t, err)
}
