// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package key

import (
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/hpke"
	"crypto/mldsa"
	"encoding/base64"
	"fmt"
	"io"

	"zntr.io/harp/v2/pkg/sdk/security/crypto"
	"zntr.io/harp/v2/pkg/sdk/security/crypto/deterministicecdsa"

	"golang.org/x/crypto/nacl/box"
)

func Legacy(random io.Reader) (*JSONWebKey, string, error) {
	// Generate X25519 keys as identity
	pub, priv, err := box.GenerateKey(random)
	if err != nil {
		return nil, "", fmt.Errorf("unable to generate identity keypair: %w", err)
	}

	// Wrap as JWK
	return &JSONWebKey{
		Kty: "OKP",
		Crv: "X25519",
		X:   base64.RawURLEncoding.EncodeToString(pub[:]),
		D:   base64.RawURLEncoding.EncodeToString(priv[:]),
	}, base64.RawURLEncoding.EncodeToString(pub[:]), err
}

func Ed25519(random io.Reader) (*JSONWebKey, string, error) {
	// Generate ed25519 keys as identity
	pub, priv, err := ed25519.GenerateKey(random)
	if err != nil {
		return nil, "", fmt.Errorf("unable to generate identity keypair: %w", err)
	}

	// Wrap as JWK
	return &JSONWebKey{
		Kty: "OKP",
		Crv: "Ed25519",
		X:   base64.RawURLEncoding.EncodeToString(pub[:]),
		D:   base64.RawURLEncoding.EncodeToString(priv[:]),
	}, fmt.Sprintf("v1.ipk.%s", base64.RawURLEncoding.EncodeToString(pub[:])), err
}

func P384(random io.Reader) (*JSONWebKey, string, error) {
	// Generate ecdsa P-384 keys as identity
	priv, err := deterministicecdsa.GenerateKey(elliptic.P384(), random)
	if err != nil {
		return nil, "", fmt.Errorf("unable to generate identity keypair: %w", err)
	}

	// Marshall as compressed point
	pub, err := crypto.CompressedPublicKey(&priv.PublicKey)
	if err != nil {
		return nil, "", fmt.Errorf("unable to marshal the identity public key: %w", err)
	}

	// Extract the uncompressed coordinates and the private scalar
	uncompressed, err := priv.PublicKey.Bytes()
	if err != nil {
		return nil, "", fmt.Errorf("unable to marshal the identity public key: %w", err)
	}
	d, err := priv.Bytes()
	if err != nil {
		return nil, "", fmt.Errorf("unable to marshal the identity private key: %w", err)
	}
	element := (len(uncompressed) - 1) / 2

	// Wrap as JWK
	return &JSONWebKey{
		Kty: "EC",
		Crv: "P-384",
		X:   base64.RawURLEncoding.EncodeToString(uncompressed[1 : 1+element]),
		Y:   base64.RawURLEncoding.EncodeToString(uncompressed[1+element:]),
		D:   base64.RawURLEncoding.EncodeToString(d),
	}, fmt.Sprintf("v2.ipk.%s", base64.RawURLEncoding.EncodeToString(pub)), err
}

func PQC(random io.Reader) (*JSONWebKey, string, error) {
	// Generate the HPKE hybrid sealing keypair from the random source
	hpkeSeed := make([]byte, hpkePrivateKeySize)
	if _, err := io.ReadFull(random, hpkeSeed); err != nil {
		return nil, "", fmt.Errorf("unable to generate sealing keypair: %w", err)
	}
	hpkePriv, err := hpke.MLKEM1024P384().NewPrivateKey(hpkeSeed)
	if err != nil {
		return nil, "", fmt.Errorf("unable to generate sealing keypair: %w", err)
	}
	hpkePub := hpkePriv.PublicKey().Bytes()

	// Generate the ML-DSA-65 signing keypair from the random source
	mlSeed := make([]byte, mldsa.PrivateKeySize)
	if _, err := io.ReadFull(random, mlSeed); err != nil {
		return nil, "", fmt.Errorf("unable to generate signing keypair: %w", err)
	}
	mlPriv, err := mldsa.NewPrivateKey(mldsa.MLDSA65(), mlSeed)
	if err != nil {
		return nil, "", fmt.Errorf("unable to generate signing keypair: %w", err)
	}
	mlPub := mlPriv.PublicKey().Bytes()

	// Wrap as JWK: both sub-pairs are RFC 9964 AKP JWKs
	return &JSONWebKey{
		Kty: "PQC",
		Sealing: &PQCJWK{
			Kty:  "AKP",
			Alg:  "HPKE-10-KE",
			Pub:  base64.RawURLEncoding.EncodeToString(hpkePub),
			Priv: base64.RawURLEncoding.EncodeToString(hpkeSeed),
		},
		Signing: &PQCJWK{
			Kty:  "AKP",
			Alg:  "ML-DSA-65",
			Pub:  base64.RawURLEncoding.EncodeToString(mlPub),
			Priv: base64.RawURLEncoding.EncodeToString(mlSeed),
		},
	}, fmt.Sprintf("v3.ipk.%s", base64.RawURLEncoding.EncodeToString(hpkePub)), nil
}
