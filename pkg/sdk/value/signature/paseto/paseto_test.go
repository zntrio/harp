// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package paseto

import (
	"context"
	"strings"
	"testing"
)

func Test_pasetoTransformer_From_UnsupportedKey(t *testing.T) {
	d := &pasetoTransformer{key: "not-a-key"}
	if _, err := d.From(context.Background(), []byte("x")); err == nil ||
		!strings.Contains(err.Error(), "key is not supported") {
		t.Fatalf("expected unsupported-key error, got %v", err)
	}
}

func Test_pasetoTransformer_From_Invalid(t *testing.T) {
	priv := mustDecodeJWK(ed25519PrivateJWK)
	signer := &pasetoTransformer{key: mustRawKey(priv)}
	verifier := &pasetoTransformer{key: mustPublicKey(priv)}

	signed, err := signer.To(context.Background(), []byte("test"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Tamper with the token.
	tampered := append([]byte(nil), signed...)
	tampered[len(tampered)-1] ^= 0xFF

	if _, err := verifier.From(context.Background(), tampered); err == nil {
		t.Fatal("expected a verify error")
	}
}
