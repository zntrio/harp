// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package jwe

import (
	"context"
	"fmt"

	"github.com/lestrrat-go/jwx/v4/jwa"
	"github.com/lestrrat-go/jwx/v4/jwe"
	"zntr.io/harp/v2/pkg/sdk/types"
	"zntr.io/harp/v2/pkg/sdk/value"
)

// PBKDF2SaltSize is the default size of the salt for PBKDF2, 128-bit salt.
const PBKDF2SaltSize = 16

// PBKDF2Iterations is the PBKDF2 iteration count used when encrypting.
// It follows the jwx/v4 default and OWASP guidance for PBES2-HS256+A128KW.
// NOTE: jwx/v3 consumers enforce a 10000-iteration ceiling and will reject
// tokens produced here; acceptable once v3 consumers are retired.
const PBKDF2Iterations = 600000

// maxPBES2Count is the highest PBKDF2 iteration count accepted when
// decrypting. It covers tokens produced with earlier defaults of this
// transformer (500001) and by jwx/v4 producers (up to 1000000).
const maxPBES2Count = 1000000

// transformer returns a JWE encryption transformer.
func transformer(key any, keyAlgorithm jwa.KeyEncryptionAlgorithm, contentEncryption jwa.ContentEncryptionAlgorithm) (value.Transformer, error) {
	if types.IsNil(key) {
		return nil, fmt.Errorf("jwe: encryption key must not be nil")
	}

	// jwx requires []byte keys for AES-KW and PBES2 algorithms.
	var keyBytes []byte
	switch k := key.(type) {
	case []byte:
		keyBytes = k
	case string:
		keyBytes = []byte(k)
	default:
		return nil, fmt.Errorf("jwe: unsupported encryption key type %T", key)
	}

	// Return decorator constructor
	return &jweTransformer{
		key:               keyBytes,
		keyAlgorithm:      keyAlgorithm,
		contentEncryption: contentEncryption,
	}, nil
}

// -----------------------------------------------------------------------------

type jweTransformer struct {
	key               []byte
	keyAlgorithm      jwa.KeyEncryptionAlgorithm
	contentEncryption jwa.ContentEncryptionAlgorithm
}

func (d *jweTransformer) To(_ context.Context, input []byte) ([]byte, error) {
	// Encrypt the input as a compact JWE token
	out, err := jwe.Encrypt(input,
		jwe.WithKey(d.keyAlgorithm, d.key),
		jwe.WithContentEncryption(d.contentEncryption),
		jwe.WithPBES2Count(PBKDF2Iterations),
	)
	if err != nil {
		return nil, fmt.Errorf("jwe: unable to encrypt identity keypair: %w", err)
	}

	// No error
	return out, nil
}

func (d *jweTransformer) From(_ context.Context, input []byte) ([]byte, error) {
	// Decrypt the JWE token. The PBES2 count ceiling is raised so tokens
	// encrypted with earlier defaults (500001) remain decryptable.
	payload, err := jwe.Decrypt(input,
		jwe.WithKey(d.keyAlgorithm, d.key),
		jwe.WithMaxPBES2Count(maxPBES2Count),
	)
	if err != nil {
		return nil, fmt.Errorf("jwe: unable to decrypt JWE token: %w", err)
	}

	// No error
	return payload, nil
}
