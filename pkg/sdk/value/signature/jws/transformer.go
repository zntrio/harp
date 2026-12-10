// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package jws

import (
	"context"
	"fmt"

	"github.com/lestrrat-go/jwx/v4/jwa"
	"github.com/lestrrat-go/jwx/v4/jws"
	"zntr.io/harp/v2/pkg/sdk/types"
	"zntr.io/harp/v2/pkg/sdk/value/signature"
)

type jwsTransformer struct {
	key any
	alg jwa.SignatureAlgorithm
}

// -----------------------------------------------------------------------------

func (d *jwsTransformer) To(ctx context.Context, input []byte) ([]byte, error) {
	if types.IsNil(d.key) {
		return nil, fmt.Errorf("jws: signer key must not be nil")
	}

	var subopts []jws.WithKeySuboption

	// If not deterministic add nonce in the protected header
	if !signature.IsDeterministic(ctx) {
		nonce, err := (&nonceSource{}).Nonce()
		if err != nil {
			return nil, fmt.Errorf("jws: unable to generate nonce: %w", err)
		}
		headers := jws.NewHeaders()
		if err := headers.Set("nonce", nonce); err != nil {
			return nil, fmt.Errorf("jws: unable to set nonce header: %w", err)
		}
		subopts = append(subopts, jws.WithProtectedHeaders(headers))
	}

	// Sign input
	out, err := jws.Sign(input, jws.WithKey(d.alg, d.key, subopts...))
	if err != nil {
		return nil, fmt.Errorf("jws: unable to sign the content: %w", err)
	}

	// No error
	return out, nil
}

func (d *jwsTransformer) From(ctx context.Context, input []byte) ([]byte, error) {
	// Verify signature (parse + verify is a single jwx call)
	payload, err := jws.Verify(input, jws.WithKey(d.alg, d.key))
	if err != nil {
		return nil, fmt.Errorf("jws: unable to validate signature: %w", err)
	}

	// No error
	return payload, nil
}
