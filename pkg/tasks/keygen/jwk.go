// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package keygen

import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/lestrrat-go/jwx/v4/jwa"
	"github.com/lestrrat-go/jwx/v4/jwk"
	"zntr.io/harp/v2/pkg/tasks"
)

// BundleDumpTask implements secret-container creation from a Bundle Dump.
type JWKTask struct {
	SignatureAlgorithm string
	KeySize            int
	KeyID              string
	OutputWriter       tasks.WriterProvider
}

// Run the task.
func (t *JWKTask) Run(ctx context.Context) error {
	var (
		writer io.Writer
		err    error
	)

	// Resolve the signature algorithm
	alg, ok := jwa.LookupSignatureAlgorithm(t.SignatureAlgorithm)
	if !ok {
		return fmt.Errorf("unable to generate key pair: unknown signature algorithm %q", t.SignatureAlgorithm)
	}

	// Generate key
	_, sk, err := t.keygenSig(alg, t.KeySize)
	if err != nil {
		return fmt.Errorf("unable to generate key pair: %w", err)
	}

	// Wrap as JWK
	jwkKey, err := jwk.Import[jwk.Key](sk)
	if err != nil {
		return fmt.Errorf("unable to encode JWK: %w", err)
	}
	if t.KeyID != "" {
		if err := jwkKey.Set("kid", t.KeyID); err != nil {
			return fmt.Errorf("unable to encode JWK: %w", err)
		}
	}
	if err := jwkKey.Set("alg", alg); err != nil {
		return fmt.Errorf("unable to encode JWK: %w", err)
	}

	// Create output writer
	writer, err = t.OutputWriter(ctx)
	if err != nil {
		return fmt.Errorf("unable to open output writer: %w", err)
	}

	// Encode as JSON
	if err := json.NewEncoder(writer).Encode(jwkKey); err != nil {
		return fmt.Errorf("unable to encode JWK: %w", err)
	}

	// No error
	return nil
}

// -----------------------------------------------------------------------------

// KeygenSig generates keypair for corresponding SignatureAlgorithm.
//
//nolint:gocyclo // to refactor
func (t *JWKTask) keygenSig(alg jwa.SignatureAlgorithm, bits int) (crypto.PublicKey, crypto.PrivateKey, error) {
	switch alg {
	case jwa.ES256(), jwa.ES384(), jwa.ES512(), jwa.EdDSA():
		keylen := map[jwa.SignatureAlgorithm]int{
			jwa.ES256(): 256,
			jwa.ES384(): 384,
			jwa.ES512(): 521, // sic!
			jwa.EdDSA(): 256,
		}
		if bits != 0 && bits != keylen[alg] {
			return nil, nil, errors.New("this `alg` does not support arbitrary key length")
		}
	case jwa.RS256(), jwa.RS384(), jwa.RS512(), jwa.PS256(), jwa.PS384(), jwa.PS512():
		if bits == 0 {
			bits = 2048
		}
		if bits < 2048 {
			return nil, nil, errors.New("too short key for RSA `alg`, 2048+ is required")
		}
	case jwa.HS256(), jwa.HS384(), jwa.HS512():
		return nil, nil, fmt.Errorf("can't generate crypto keys for %q signature", alg)
	}
	switch alg {
	case jwa.ES256():
		// The cryptographic operations are implemented using constant-time algorithms.
		key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			return nil, nil, err
		}
		pub := key.Public()
		return pub, key, err
	case jwa.ES384():
		// NB: The cryptographic operations do not use constant-time algorithms.
		key, err := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
		if err != nil {
			return nil, nil, err
		}
		pub := key.Public()
		return pub, key, err
	case jwa.ES512():
		// NB: The cryptographic operations do not use constant-time algorithms.
		key, err := ecdsa.GenerateKey(elliptic.P521(), rand.Reader)
		if err != nil {
			return nil, nil, err
		}
		pub := key.Public()
		return pub, key, err
	case jwa.EdDSA():
		pub, key, err := ed25519.GenerateKey(rand.Reader)
		return pub, key, err
	case jwa.RS256(), jwa.RS384(), jwa.RS512(), jwa.PS256(), jwa.PS384(), jwa.PS512():
		key, err := rsa.GenerateKey(rand.Reader, bits)
		if err != nil {
			return nil, nil, err
		}
		pub := key.Public()
		return pub, key, err
	case jwa.HS256(), jwa.HS384(), jwa.HS512():
		return nil, nil, fmt.Errorf("can't generate crypto keys for %q signature", alg)
	default:
		return nil, nil, errors.New("unknown signature algorithm provided")
	}
}
