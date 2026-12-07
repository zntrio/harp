// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package v3

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/mldsa"
	"crypto/sha512"
	"errors"
	"fmt"
	"io"

	"github.com/awnumar/memguard"
	"google.golang.org/protobuf/proto"
	containerv1 "zntr.io/harp/v2/api/gen/go/harp/container/v1"
)

// sealInfo builds the HPKE info parameter. The pre-shared key is bound into
// the HPKE context (Go's HPKE is base-mode only, with no PSK parameter), so a
// ciphertext sealed with a PSK only opens with the same PSK.
func sealInfo(psk *memguard.LockedBuffer) []byte {
	if psk == nil {
		return []byte(infoDomain)
	}
	return append([]byte(infoDomain), psk.Bytes()...)
}

// encrypt seals plaintext under the payload key with AES-256-GCM,
// serialising nonce || ciphertext || tag.
func encrypt(rand io.Reader, plaintext []byte, key *[payloadKeySize]byte) ([]byte, error) {
	// Check cleartext message size.
	if len(plaintext) > messageLimit {
		return nil, errors.New("value too large")
	}

	// Generate random nonce
	var nonce [nonceSize]byte
	if _, err := io.ReadFull(rand, nonce[:]); err != nil {
		return nil, fmt.Errorf("unable to generate random encryption nonce: %w", err)
	}

	// Prepare an AES-256-GCM cipher
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, fmt.Errorf("unable to prepare block cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("unable to prepare authenticated cipher: %w", err)
	}

	// Encrypt the payload: nonce || ciphertext || tag
	body := gcm.Seal(nonce[:], nonce[:], plaintext, nil)

	// No error
	return body, nil
}

// decrypt opens a nonce || ciphertext || tag envelope produced by encrypt.
func decrypt(ciphertext []byte, key *[payloadKeySize]byte) ([]byte, error) {
	// Check arguments
	if len(ciphertext) < nonceSize+tagSize {
		return nil, errors.New("ciphered text too short")
	}

	// Extract components
	nonce := ciphertext[:nonceSize]
	body := ciphertext[nonceSize:]

	// Prepare an AES-256-GCM cipher
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, fmt.Errorf("unable to prepare block cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("unable to prepare authenticated cipher: %w", err)
	}

	// Decrypt the payload
	plaintext, err := gcm.Open(nil, nonce, body, nil)
	if err != nil {
		return nil, errors.New("invalid ciphered content")
	}

	// No error
	return plaintext, nil
}

// recipientIdentifier derives the recipient identifier from the recipient
// sealing public key.
func recipientIdentifier(pubKey []byte) ([]byte, error) {
	mac := hmac.New(sha512.New, []byte(identifierDomain))
	mac.Write(pubKey)

	id := mac.Sum(nil)
	return id[:identifierSize], nil
}

// computeHeaderHash hashes the serialized container headers.
func computeHeaderHash(headers *containerv1.Header) ([]byte, error) {
	// Check arguments
	if headers == nil {
		return nil, errors.New("unable process with nil headers")
	}

	// Prepare signature
	header, err := proto.Marshal(headers)
	if err != nil {
		return nil, fmt.Errorf("unable to marshal container headers")
	}

	// Hash serialized proto
	hash := sha512.Sum512(header)

	// No error
	return hash[:], nil
}

// computeProtectedHash builds the message the ephemeral signing key signs.
func computeProtectedHash(headerHash, content []byte) []byte {
	// Prepare protected content
	protected := bytes.Buffer{}
	protected.Write([]byte(signatureDomain))
	protected.WriteByte(0x00)
	protected.Write(headerHash)
	contentHash := sha512.Sum512(content)
	protected.Write(contentHash[:])

	// No error
	return protected.Bytes()
}

// signContainer serializes and signs the given container with the ephemeral
// signing key.
func signContainer(sigPriv *mldsa.PrivateKey, headers *containerv1.Header, container *containerv1.Container) (content, containerSig []byte, err error) {
	// Serialize protobuf payload
	content, err = proto.Marshal(container)
	if err != nil {
		return nil, nil, fmt.Errorf("unable to encode container content: %w", err)
	}

	// Compute header hash
	headerHash, err := computeHeaderHash(headers)
	if err != nil {
		return nil, nil, fmt.Errorf("unable to compute header hash: %w", err)
	}

	// Compute protected content hash
	protectedHash := computeProtectedHash(headerHash, content)

	// Sign the protected content (nil opts: empty ML-DSA context)
	containerSig, err = sigPriv.Sign(nil, protectedHash, nil)
	if err != nil {
		return nil, nil, fmt.Errorf("unable to sign protected content: %w", err)
	}

	// No error
	return content, containerSig, nil
}
