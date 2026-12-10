// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package jws

import (
	"bytes"
	"context"
	"encoding/base64"
	"strings"
	"testing"

	"github.com/lestrrat-go/jwx/v4/jwa"
)

func Test_jwsTransformer_From_Invalid(t *testing.T) {
	priv := mustDecodeJWK(p256PrivateJWK)
	signer := &jwsTransformer{key: priv, alg: jwa.ES256()}
	verifier := &jwsTransformer{key: mustPublicKey(priv), alg: jwa.ES256()}

	signed, err := signer.To(context.Background(), []byte("test"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Tamper with the signature segment (after the last dot).
	tampered := append([]byte(nil), signed...)
	idx := bytes.LastIndexByte(tampered, '.')
	if idx < 0 || idx == len(tampered)-1 {
		t.Fatal("unexpected JWS layout")
	}
	tampered[idx+1] ^= 0xFF

	if _, err := verifier.From(context.Background(), tampered); err == nil ||
		!strings.Contains(err.Error(), "unable to validate signature") {
		t.Fatalf("expected validation error, got %v", err)
	}
}

func TestTransformer_InvalidJWK(t *testing.T) {
	// Valid base64, but the decoded content is not a JWK.
	key := "jws:" + base64.RawURLEncoding.EncodeToString([]byte("not a json web key"))
	if _, err := Transformer(key); err == nil ||
		!strings.Contains(err.Error(), "unable to decode the transformer key") {
		t.Fatalf("expected JWK parse error, got %v", err)
	}
}
