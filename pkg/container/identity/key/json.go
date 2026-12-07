// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package key

import (
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/mldsa"
	"crypto/rand"
	"crypto/sha512"
	"encoding/base64"
	"errors"
	"fmt"
	"math/big"

	"zntr.io/harp/v2/pkg/sdk/security/crypto/extra25519"
)

// PQCJWK is one nested key pair inside a v3 identity blob, serialised as an
// RFC 9964 "AKP" JWK. Alg is the ciphersuite id: "HPKE-10-KE" for the sealing
// pair, "ML-DSA-65" for the signing pair. Pub/Priv are base64url (no padding).
type PQCJWK struct {
	Kty  string `json:"kty"`
	Alg  string `json:"alg"`
	Pub  string `json:"pub"`
	Priv string `json:"priv"`
}

// JSONWebKey holds internal container key attributes.
type JSONWebKey struct {
	Kty     string  `json:"kty"`
	Crv     string  `json:"crv"`
	X       string  `json:"x,omitempty"`
	Y       string  `json:"y,omitempty"`
	D       string  `json:"d,omitempty"`
	Sealing *PQCJWK `json:"sealing,omitempty"`
	Signing *PQCJWK `json:"signing,omitempty"`
}

func (k *JSONWebKey) Sign(message []byte) (string, error) {
	var sig []byte

	// v3 identity: ML-DSA-65 signing key
	if k.Sealing != nil || k.Signing != nil {
		if k.Signing == nil {
			return "", errors.New("invalid identity: missing signing key")
		}
		seed, err := base64.RawURLEncoding.DecodeString(k.Signing.Priv)
		if err != nil {
			return "", fmt.Errorf("unable to decode private key: %w", err)
		}
		if len(seed) != mldsa.PrivateKeySize {
			return "", errors.New("invalid private key size")
		}
		sk, err := mldsa.NewPrivateKey(mldsa.MLDSA65(), seed)
		if err != nil {
			return "", fmt.Errorf("unable to decode private key: %w", err)
		}
		sig, err = sk.Sign(nil, message, nil)
		if err != nil {
			return "", fmt.Errorf("unable to sign the identity: %w", err)
		}

		// Encode the signature
		return base64.RawURLEncoding.EncodeToString(sig), nil
	}

	// Decode private key
	d, err := base64.RawURLEncoding.DecodeString(k.D)
	if err != nil {
		return "", fmt.Errorf("unable to decode private key: %w", err)
	}

	switch k.Crv {
	case "Ed25519":
		if len(d) != ed25519.PrivateKeySize {
			return "", errors.New("invalid private key size")
		}

		// Sign the message
		sig = ed25519.Sign(ed25519.PrivateKey(d), message)
	case "P-384":
		if len(d) != 48 {
			return "", errors.New("invalid private key size")
		}

		// Rebuild the private key
		var sk ecdsa.PrivateKey
		sk.Curve = elliptic.P384()
		sk.D = new(big.Int).SetBytes(d)

		// Go 1.27's ecdsa.Sign routes through the FIPS path, which dereferences
		// the public key. Restore X/Y from the JWK (present in every generated
		// P-384 key) to avoid a nil-dereference panic.
		if x, err := base64.RawURLEncoding.DecodeString(k.X); err == nil {
			sk.PublicKey.X = new(big.Int).SetBytes(x)
		}
		if y, err := base64.RawURLEncoding.DecodeString(k.Y); err == nil {
			sk.PublicKey.Y = new(big.Int).SetBytes(y)
		}

		digest := sha512.Sum384(message)
		r, s, err := ecdsa.Sign(rand.Reader, &sk, digest[:])
		if err != nil {
			return "", fmt.Errorf("unable to sign the identity: %w", err)
		}

		// Assemble the signature
		sig = append(r.Bytes(), s.Bytes()...)
	}

	// Encode the signature
	return base64.RawURLEncoding.EncodeToString(sig), nil
}

// RecoveryKey returns the private encryption key from the private identity key.
func (k *JSONWebKey) RecoveryKey() (string, error) {
	// v3 identity: the sealing key is the recovery key
	if k.Sealing != nil {
		return fmt.Sprintf("v3.ck.%s", k.Sealing.Priv), nil
	}

	// Decode private key
	privKeyRaw, err := base64.RawURLEncoding.DecodeString(k.D)
	if err != nil {
		return "", errors.New("invalid identity, private key is invalid")
	}

	switch k.Crv {
	case "X25519": // Legacy keys
		return base64.RawURLEncoding.EncodeToString(privKeyRaw), nil
	case "Ed25519":
		// Convert Ed25519 private key to x25519 key.
		var sk [32]byte
		extra25519.PrivateKeyToCurve25519(&sk, privKeyRaw)
		return fmt.Sprintf("v1.ck.%s", base64.RawURLEncoding.EncodeToString(sk[:])), nil
	case "P-384":
		// FIPS compliant sealing process use ECDSA P-384 key.
		return fmt.Sprintf("v2.ck.%s", base64.RawURLEncoding.EncodeToString(privKeyRaw)), nil
	default:
	}

	// Unhandled key
	return "", fmt.Errorf("unhandled private key format %q", k.Crv)
}
