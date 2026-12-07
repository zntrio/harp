// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package v3

import (
	"crypto/hpke"
	"crypto/mldsa"
	"errors"
	"fmt"
	"io"

	"github.com/awnumar/memguard"
	containerv1 "zntr.io/harp/v2/api/gen/go/harp/container/v1"
	"zntr.io/harp/v2/pkg/sdk/types"
)

// Seal a secret container with identities.
func (a *adapter) Seal(rand io.Reader, container *containerv1.Container, encodedPeersPublicKey ...string) (*containerv1.Container, error) {
	return a.seal(rand, container, nil, encodedPeersPublicKey...)
}

// Seal a secret container with identities and preshared key.
func (a *adapter) SealWithPSK(rand io.Reader, container *containerv1.Container, preSharedKey *memguard.LockedBuffer, encodedPeersPublicKey ...string) (*containerv1.Container, error) {
	return a.seal(rand, container, preSharedKey, encodedPeersPublicKey...)
}

func (a *adapter) seal(rand io.Reader, container *containerv1.Container, preSharedKey *memguard.LockedBuffer, encodedPeersPublicKey ...string) (*containerv1.Container, error) {
	// Check parameters
	if types.IsNil(container) {
		return nil, fmt.Errorf("unable to process nil container")
	}
	if types.IsNil(container.Headers) {
		return nil, fmt.Errorf("unable to process nil container headers")
	}
	if len(encodedPeersPublicKey) == 0 {
		return nil, fmt.Errorf("unable to process empty public keys")
	}

	// Convert public keys
	peersPublicKey, err := a.publicKeys(encodedPeersPublicKey...)
	if err != nil {
		return nil, fmt.Errorf("unable to convert peer public keys: %w", err)
	}

	// Generate payload encryption key
	var payloadKey [payloadKeySize]byte
	if _, err := io.ReadFull(rand, payloadKey[:]); err != nil {
		return nil, fmt.Errorf("unable to generate payload key for encryption")
	}

	// Generate ephemeral signing key
	sigPriv, err := mldsa.GenerateKey(mldsaParams)
	if err != nil {
		return nil, fmt.Errorf("unable to generate signing keypair: %w", err)
	}

	// Encrypt the signing public key under the payload key
	sigPub := sigPriv.PublicKey().Bytes()
	encryptedPubSig, err := encrypt(rand, sigPub, &payloadKey)
	if err != nil {
		return nil, fmt.Errorf("unable to encrypt public signing key: %w", err)
	}

	// Prepare sealed container. v3 has no ephemeral ECDH key: the payload key
	// travels wrapped per recipient through HPKE key encapsulation.
	containerHeaders := &containerv1.Header{
		ContentType:  containerSealedContentType,
		ContainerBox: encryptedPubSig,
		Recipients:   []*containerv1.Recipient{},
		SealVersion:  SealVersion,
	}

	// Bind the preshared key into the HPKE context
	info := sealInfo(preSharedKey)

	// Process recipients
	for _, peerPublicKey := range peersPublicKey {
		// Wrap the payload key for the recipient
		encCt, err := hpke.Seal(peerPublicKey, hpkeKDF, hpkeAEAD, info, payloadKey[:])
		if err != nil {
			return nil, fmt.Errorf("unable to seal container recipient: %w", err)
		}

		// Calculate identifier
		identifier, err := recipientIdentifier(peerPublicKey.Bytes())
		if err != nil {
			return nil, fmt.Errorf("unable to derive key identifier: %w", err)
		}

		// Append to container
		containerHeaders.Recipients = append(containerHeaders.Recipients, &containerv1.Recipient{
			Identifier: identifier,
			Key:        encCt,
		})
	}

	// Sanity check
	if len(containerHeaders.Recipients) == 0 {
		return nil, errors.New("unable to seal a container without recipients")
	}

	// Sign given container
	content, containerSig, err := signContainer(sigPriv, containerHeaders, container)
	if err != nil {
		return nil, fmt.Errorf("unable to sign container data: %w", err)
	}

	// Encrypt payload
	encryptedPayload, err := encrypt(rand, append(containerSig, content...), &payloadKey)
	if err != nil {
		return nil, fmt.Errorf("unable to encrypt container data: %w", err)
	}

	// No error
	return &containerv1.Container{
		Headers: containerHeaders,
		Raw:     encryptedPayload,
	}, nil
}
