// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package v3

import (
	"crypto/hpke"
	"crypto/mldsa"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"github.com/awnumar/memguard"
	"google.golang.org/protobuf/proto"
	containerv1 "zntr.io/harp/v2/api/gen/go/harp/container/v1"
	"zntr.io/harp/v2/pkg/sdk/security"
	"zntr.io/harp/v2/pkg/sdk/types"
)

// Unseal a sealed container with the given identity.
func (a *adapter) Unseal(container *containerv1.Container, identity *memguard.LockedBuffer) (*containerv1.Container, error) {
	return a.unseal(container, identity, nil)
}

// Unseal a sealed container with the given identity and the given preshared key.
func (a *adapter) UnsealWithPSK(container *containerv1.Container, identity, preSharedKey *memguard.LockedBuffer) (*containerv1.Container, error) {
	return a.unseal(container, identity, preSharedKey)
}

//nolint:funlen,gocyclo // To refactor
func (a *adapter) unseal(container *containerv1.Container, identity, preSharedKey *memguard.LockedBuffer) (*containerv1.Container, error) {
	// Check parameters
	if types.IsNil(container) {
		return nil, fmt.Errorf("unable to process nil container")
	}
	if types.IsNil(container.Headers) {
		return nil, fmt.Errorf("unable to process nil container headers")
	}
	if identity == nil {
		return nil, fmt.Errorf("unable to process without container key")
	}

	// Check headers
	if container.Headers.ContentType != containerSealedContentType {
		return nil, fmt.Errorf("unable to unseal container")
	}

	// Decode private key
	privRaw, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(identity.String(), PrivateKeyPrefix))
	if err != nil {
		return nil, fmt.Errorf("unable to decode private key: %w", err)
	}
	if len(privRaw) != hpkePrivateKeySize {
		return nil, fmt.Errorf("invalid identity private key length")
	}
	priv, err := hpkeKEM.NewPrivateKey(privRaw)
	if err != nil {
		return nil, fmt.Errorf("invalid identity private key: %w", err)
	}

	// Bind the preshared key into the HPKE context
	info := sealInfo(preSharedKey)

	// Precompute identifier
	identifier, err := recipientIdentifier(priv.PublicKey().Bytes())
	if err != nil {
		return nil, fmt.Errorf("unable to derive key identifier: %w", err)
	}

	// Find the matching recipient
	var matched *containerv1.Recipient
	for _, r := range container.Headers.Recipients {
		if security.SecureCompare(identifier, r.Identifier) {
			matched = r
			break
		}
	}
	if matched == nil {
		return nil, errors.New("no recipient found")
	}

	// Unwrap the payload key
	payloadKeyRaw, err := hpke.Open(priv, hpkeKDF, hpkeAEAD, info, matched.Key)
	if err != nil {
		return nil, fmt.Errorf("unable to open recipient encryption key: %w", err)
	}
	if len(payloadKeyRaw) != payloadKeySize {
		return nil, fmt.Errorf("invalid encryption key size")
	}
	var payloadKey [payloadKeySize]byte
	copy(payloadKey[:], payloadKeyRaw)

	// Decrypt signing public key
	containerSignKeyRaw, err := decrypt(container.Headers.ContainerBox, &payloadKey)
	if err != nil {
		return nil, fmt.Errorf("invalid container key")
	}
	if len(containerSignKeyRaw) != mldsaPublicKeySize {
		return nil, fmt.Errorf("invalid signature key size")
	}
	sigPub, err := mldsa.NewPublicKey(mldsaParams, containerSignKeyRaw)
	if err != nil {
		return nil, fmt.Errorf("invalid signature key: %w", err)
	}

	// Compute headers hash
	headerHash, err := computeHeaderHash(container.Headers)
	if err != nil {
		return nil, fmt.Errorf("unable to compute header hash: %w", err)
	}

	// Decrypt payload
	payloadRaw, err := decrypt(container.Raw, &payloadKey)
	if err != nil || len(payloadRaw) < mldsaSignatureSize {
		return nil, fmt.Errorf("invalid ciphered content")
	}

	// Extract signature / content
	detachedSig := payloadRaw[:mldsaSignatureSize]
	content := payloadRaw[mldsaSignatureSize:]

	// Compute protected content hash over the extracted content
	protectedHash := computeProtectedHash(headerHash, content)

	// Validate signature
	if err := mldsa.Verify(sigPub, protectedHash, detachedSig, nil); err != nil {
		return nil, fmt.Errorf("unable to verify protected content")
	}

	// Unmarshal inner container
	out := &containerv1.Container{}
	if err := proto.Unmarshal(content, out); err != nil {
		return nil, fmt.Errorf("unable to unpack inner content: %w", err)
	}

	// No error
	return out, nil
}
