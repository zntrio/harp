// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package branca

import (
	"bytes"
	"context"
	"encoding/base64"
	"strings"
	"testing"
)

// validKey returns a base64url-encoded 32-byte key, as required by branca.
func validKey() string {
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i)
	}
	return base64.URLEncoding.EncodeToString(key)
}

func Test_Transformer_RoundTrip(t *testing.T) {
	tf, err := Transformer("branca:" + validKey())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	ctx := context.Background()
	msg := []byte("branca secret message")

	encrypted, err := tf.To(ctx, msg)
	if err != nil {
		t.Fatalf("To: unexpected error: %v", err)
	}
	decrypted, err := tf.From(ctx, encrypted)
	if err != nil {
		t.Fatalf("From: unexpected error: %v", err)
	}
	if !bytes.Equal(decrypted, msg) {
		t.Fatalf("round-trip mismatch: got %q, want %q", decrypted, msg)
	}
}

func Test_Transformer_InvalidBase64(t *testing.T) {
	if _, err := Transformer("branca:!!!not-base64!!!"); err == nil ||
		!strings.Contains(err.Error(), "unable to decode key") {
		t.Fatalf("expected decode error, got %v", err)
	}
}

func Test_Transformer_InvalidKeyLength(t *testing.T) {
	short := base64.URLEncoding.EncodeToString(make([]byte, 16))
	if _, err := Transformer("branca:" + short); err == nil ||
		!strings.Contains(err.Error(), "unable to initialize the key") {
		t.Fatalf("expected key init error, got %v", err)
	}
}

func Test_Transformer_DecodeInvalidToken(t *testing.T) {
	tf, err := Transformer("branca:" + validKey())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := tf.From(context.Background(), []byte("not-a-branca-token")); err == nil ||
		!strings.Contains(err.Error(), "unable to decrypt branca token") {
		t.Fatalf("expected decrypt error, got %v", err)
	}
}
