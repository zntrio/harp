// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package key

import (
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/hpke"
	"crypto/mldsa"
	"crypto/sha512"
	"encoding/base64"
	"errors"
	"fmt"
	"math/big"
	"strings"

	"zntr.io/harp/v2/pkg/sdk/security/crypto"
	"zntr.io/harp/v2/pkg/sdk/security/crypto/extra25519"
)

const (
	V1IdentityPublicKeyPrefix = "v1.ipk."
	V2IdentityPublicKeyPrefix = "v2.ipk."
	V3IdentityPublicKeyPrefix = "v3.ipk."
	V3SigningPublicKeyPrefix  = "v3.spk."
	hpkePublicKeySize         = 1665 // ML-KEM-1024 ek (1568) + P-384 point (97)
	hpkePrivateKeySize        = 32   // hybrid KEM seed
)

// -----------------------------------------------------------------------------

type Key struct {
	version  uint32
	key      any
	identity bool
	public   bool
}

func FromString(input string) (*Key, error) {
	switch {
	// Ed25519 public key
	case strings.HasPrefix(input, V1IdentityPublicKeyPrefix):
		// Decode public key
		pk, err := base64.RawURLEncoding.DecodeString(input[7:])
		if err != nil {
			return nil, fmt.Errorf("unable to decode public key: %w", err)
		}
		if len(pk) != ed25519.PublicKeySize {
			return nil, errors.New("invalid public key size")
		}

		// Return wrapped key
		return &Key{
			version:  1,
			key:      ed25519.PublicKey(pk),
			identity: true,
			public:   true,
		}, nil

	// EC P-384 public key
	case strings.HasPrefix(input, V2IdentityPublicKeyPrefix):
		// Decode public key
		pkRaw, err := base64.RawURLEncoding.DecodeString(input[7:])
		if err != nil {
			return nil, fmt.Errorf("unable to decode public key: %w", err)
		}
		// Rebuild the public key from the compressed point
		pk, err := crypto.PublicKeyFromCompressed(elliptic.P384(), pkRaw)
		if err != nil {
			return nil, errors.New("unable to unmarshal the public key")
		}

		// Return wrapped key
		return &Key{
			version:  2,
			key:      pk,
			identity: true,
			public:   true,
		}, nil

	// HPKE hybrid sealing public key (v3)
	case strings.HasPrefix(input, V3IdentityPublicKeyPrefix):
		// Decode public key
		pkRaw, err := base64.RawURLEncoding.DecodeString(input[7:])
		if err != nil {
			return nil, fmt.Errorf("unable to decode public key: %w", err)
		}
		if len(pkRaw) != hpkePublicKeySize {
			return nil, errors.New("invalid public key size")
		}
		pk, err := hpke.MLKEM1024P384().NewPublicKey(pkRaw)
		if err != nil {
			return nil, fmt.Errorf("invalid public key: %w", err)
		}

		// Return wrapped key
		return &Key{
			version:  3,
			key:      pk,
			identity: true,
			public:   true,
		}, nil

	// ML-DSA-65 signing public key (v3)
	case strings.HasPrefix(input, V3SigningPublicKeyPrefix):
		// Decode public key
		pkRaw, err := base64.RawURLEncoding.DecodeString(input[7:])
		if err != nil {
			return nil, fmt.Errorf("unable to decode public key: %w", err)
		}
		if len(pkRaw) != mldsa.MLDSA65PublicKeySize {
			return nil, errors.New("invalid public key size")
		}
		pk, err := mldsa.NewPublicKey(mldsa.MLDSA65(), pkRaw)
		if err != nil {
			return nil, fmt.Errorf("invalid public key: %w", err)
		}

		// Return wrapped key
		return &Key{
			version:  3,
			key:      pk,
			identity: true,
			public:   true,
		}, nil

	// Unrecognized
	default:
	}

	// Default to error
	return nil, fmt.Errorf("unrecognized key %q", input)
}

// -----------------------------------------------------------------------------

func (k *Key) Verify(message, signature []byte) bool {
	switch keyRaw := k.key.(type) {
	case *ecdsa.PublicKey:
		// Unpack signature
		r := new(big.Int).SetBytes(signature[:48])
		s := new(big.Int).SetBytes(signature[48:])

		// Compute digest
		digest := sha512.Sum384(message)

		// Verify signature
		return ecdsa.Verify(keyRaw, digest[:], r, s)
	case ed25519.PublicKey:
		// Verify the signature
		return ed25519.Verify(keyRaw, message, signature)
	case *mldsa.PublicKey:
		// Verify the signature
		return mldsa.Verify(keyRaw, message, signature, nil) == nil
	default:
	}

	return false
}

func (k *Key) String() string {
	var payload []byte
	switch keyRaw := k.key.(type) {
	case *ecdsa.PublicKey:
		compressed, err := crypto.CompressedPublicKey(keyRaw)
		if err != nil {
			return ""
		}
		payload = compressed
	case ed25519.PublicKey:
		payload = keyRaw
	case hpke.PublicKey:
		payload = keyRaw.Bytes()
	case *mldsa.PublicKey:
		return fmt.Sprintf("%s%s", V3SigningPublicKeyPrefix, base64.RawURLEncoding.EncodeToString(keyRaw.Bytes()))
	default:
		return ""
	}

	return fmt.Sprintf("v%d.ipk.%s", k.version, base64.RawURLEncoding.EncodeToString(payload))
}

func (k *Key) SealingKey() string {
	var payload []byte
	switch keyRaw := k.key.(type) {
	case *ecdsa.PublicKey:
		compressed, err := crypto.CompressedPublicKey(keyRaw)
		if err != nil {
			return ""
		}
		payload = compressed
	case ed25519.PublicKey:
		// Convert Ed25519 to X25519
		var pkRaw [32]byte
		if !extra25519.PublicKeyToCurve25519(&pkRaw, keyRaw) {
			return ""
		}
		payload = pkRaw[:]
	case hpke.PublicKey:
		// The v3 sealing key is the HPKE public key itself
		payload = keyRaw.Bytes()
	default:
		return ""
	}

	return fmt.Sprintf("v%d.sk.%s", k.version, base64.RawURLEncoding.EncodeToString(payload))
}
