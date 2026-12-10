// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package encryption

import (
	"context"
	"strings"
	"testing"

	"zntr.io/harp/v2/pkg/sdk/value"
)

func Test_Register_DuplicatePanics(t *testing.T) {
	factory := func(string) (value.Transformer, error) { return nil, nil }
	Register("unittestprefix", factory)

	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected a panic on duplicate registration")
		}
	}()
	Register("unittestprefix", factory)
}

func Test_contextKey_String(t *testing.T) {
	const prefix = "zntr.io/harp/v2/pkg/sdk/value/encryption#"
	if !strings.HasPrefix(contextKeyNonce.String(), prefix) {
		t.Fatalf("unexpected nonce key string: %s", contextKeyNonce.String())
	}
	if !strings.HasPrefix(contextKeyAAD.String(), prefix) {
		t.Fatalf("unexpected aad key string: %s", contextKeyAAD.String())
	}
}

func Test_NonceAndAAD(t *testing.T) {
	ctx := context.Background()

	if _, ok := Nonce(ctx); ok {
		t.Fatal("expected no nonce by default")
	}
	if _, ok := AdditionalData(ctx); ok {
		t.Fatal("expected no aad by default")
	}

	ctx = WithNonce(ctx, []byte("nonce"))
	ctx = WithAdditionalData(ctx, []byte("aad"))

	nonce, ok := Nonce(ctx)
	if !ok || string(nonce) != "nonce" {
		t.Fatalf("unexpected nonce: %q %v", nonce, ok)
	}
	aad, ok := AdditionalData(ctx)
	if !ok || string(aad) != "aad" {
		t.Fatalf("unexpected aad: %q %v", aad, ok)
	}
}
