// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

// Package v3 implements the HARP container sealing strategy version 3, built
// on hybrid post-quantum cryptography: HPKE (RFC 9180) with the hybrid KEM
// MLKEM1024-P384 for key agreement, and ML-DSA-65 (FIPS 204) for the
// ephemeral container signature.
package v3

import (
	"crypto/hpke"
	"crypto/mldsa"

	"zntr.io/harp/v2/pkg/container/seal"
)

const (
	SealVersion = 3
)

const (
	containerSealedContentType = "application/vnd.harp.v1.SealedContainer"

	// hpkePublicKeySize is the serialized size of the MLKEM1024-P384 public
	// key: ML-KEM-1024 encapsulation key (1568) + P-384 uncompressed point (97).
	hpkePublicKeySize = 1665
	// hpkePrivateKeySize is the hybrid KEM seed (SerializePrivateKey output).
	hpkePrivateKeySize = 32

	payloadKeySize = 32

	// ML-DSA-65 (FIPS 204) sizes.
	mldsaPublicKeySize = 1952
	mldsaSignatureSize = 3309

	identifierSize = 32
	nonceSize      = 12 // AES-GCM nonce
	tagSize        = 16 // AES-GCM tag

	messageLimit = 64 * 1024 * 1024
)

// Ciphersuite HPKE-10-KE as registered by draft-ietf-jose-hpke-pq-pqt:
// MLKEM1024-P384 + SHAKE256 + AES-256-GCM.
var (
	hpkeKEM     = hpke.MLKEM1024P384()
	hpkeKDF     = hpke.SHAKE256()
	hpkeAEAD    = hpke.AES256GCM()
	mldsaParams = mldsa.MLDSA65()
)

// Domain separation strings.
const (
	infoDomain       = "harp v3 sealed container"
	identifierDomain = "harp v3 recipient identifier"
	signatureDomain  = "harp pq encrypted signature"
)

// -----------------------------------------------------------------------------

func New() seal.Strategy {
	return &adapter{}
}

type adapter struct{}
