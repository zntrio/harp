// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package v3

import (
	"crypto/hmac"
	"crypto/hpke"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha512"
	"encoding/base64"
	"fmt"
	"io"
	"strings"

	"github.com/awnumar/memguard"
	"zntr.io/harp/v2/pkg/container/seal"
)

const (
	PublicKeyPrefix  = "v3.sk."
	PrivateKeyPrefix = "v3.ck."
)

// GenerateKey creates an HPKE hybrid key pair used as container sealing key.
func (a *adapter) GenerateKey(fopts ...seal.GenerateOption) (publicKey, privateKey string, err error) {
	// Prepare defaults
	opts := &seal.GenerateOptions{
		DCKDMasterKey: nil,
		DCKDTarget:    "",
		RandomSource:  rand.Reader,
	}

	// Apply optional parameters
	for _, f := range fopts {
		f(opts)
	}

	// Derive the hybrid KEM private key
	var priv hpke.PrivateKey
	if opts.DCKDMasterKey != nil {
		// PBKDF2-SHA512(masterKey, HMAC-SHA-512('harp deterministic salt v3', Target), 250000, 32)
		// Don't clean bytes, already done by memguard.
		masterKey := opts.DCKDMasterKey.Bytes()
		if len(masterKey) < 32 {
			return "", "", fmt.Errorf("the master key must be 32 bytes long at least")
		}

		// Generate deterministic salt
		h := hmac.New(sha512.New, []byte("harp deterministic salt v3"))
		h.Write([]byte(opts.DCKDTarget))
		salt := h.Sum(nil)
		defer memguard.WipeBytes(salt)

		// Derive the hybrid KEM seed from the master key
		ikm, errDerive := pbkdf2.Key(sha512.New, string(masterKey[:32]), salt, 250000, hpkePrivateKeySize)
		if errDerive != nil {
			return "", "", fmt.Errorf("unable to derive container key: %w", errDerive)
		}
		defer memguard.WipeBytes(ikm)

		priv, err = hpkeKEM.DeriveKeyPair(ikm)
		if err != nil {
			return "", "", fmt.Errorf("unable to generate container key: %w", err)
		}
	} else {
		// Read the hybrid KEM seed from the random source
		seed := make([]byte, hpkePrivateKeySize)
		if _, errRead := io.ReadFull(opts.RandomSource, seed); errRead != nil {
			return "", "", fmt.Errorf("unable to generate container key: %w", errRead)
		}

		priv, err = hpkeKEM.NewPrivateKey(seed)
		if err != nil {
			return "", "", fmt.Errorf("unable to generate container key: %w", err)
		}
	}

	// Encode keys: the private key serializes to the 32-byte seed on all
	// derivation paths (GenerateKey, NewPrivateKey, DeriveKeyPair).
	seed, err := priv.Bytes()
	if err != nil {
		return "", "", fmt.Errorf("unable to serialize container key: %w", err)
	}

	encodedPub := append([]byte(PublicKeyPrefix), base64.RawURLEncoding.EncodeToString(priv.PublicKey().Bytes())...)
	encodedPriv := append([]byte(PrivateKeyPrefix), base64.RawURLEncoding.EncodeToString(seed)...)

	// No error
	return string(encodedPub), string(encodedPriv), nil
}

// PublicKeys return the appropriate key format used by the sealing strategy.
func (a *adapter) publicKeys(keys ...string) ([]hpke.PublicKey, error) {
	res := []hpke.PublicKey{}

	for _, key := range keys {
		// Check key prefix
		if !strings.HasPrefix(key, PublicKeyPrefix) {
			return nil, fmt.Errorf("unsupported public key %q for v3 seal algorithm", key)
		}

		// Remove prefix if exists
		key = strings.TrimPrefix(key, PublicKeyPrefix)

		// Decode key
		keyRaw, err := base64.RawURLEncoding.DecodeString(key)
		if err != nil {
			return nil, fmt.Errorf("unable to decode public key %q: %w", key, err)
		}

		// Public key sanity checks
		if len(keyRaw) != hpkePublicKeySize {
			return nil, fmt.Errorf("invalid public key length for key %q", key)
		}

		// Deserialize the hybrid public key
		pub, err := hpkeKEM.NewPublicKey(keyRaw)
		if err != nil {
			return nil, fmt.Errorf("invalid public key %q: %w", key, err)
		}

		// Append it to sealing keys
		res = append(res, pub)
	}

	// No error
	return res, nil
}
