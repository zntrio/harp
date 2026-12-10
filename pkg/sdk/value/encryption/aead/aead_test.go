// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package aead

import (
	"bytes"
	"context"
	"encoding/base64"
	"strings"
	"testing"

	"zntr.io/harp/v2/pkg/sdk/value"
	"zntr.io/harp/v2/pkg/sdk/value/encryption"
)

// b64key returns a base64url-encoded key of n bytes.
func b64key(n int) string {
	return base64.URLEncoding.EncodeToString(bytes.Repeat([]byte{0x01}, n))
}

func roundTrip(t *testing.T, tf value.Transformer, msg []byte) {
	t.Helper()
	ctx := context.Background()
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

func Test_RoundTrips(t *testing.T) {
	cases := []struct {
		name  string
		build func(string) (value.Transformer, error)
		key   string
		msg   string
	}{
		{name: "aes-gcm", build: AESGCM, key: "aes-gcm:" + b64key(32), msg: "aes-gcm secret"},
		{name: "aes-gcm-128", build: AESGCM, key: "aes-gcm:" + b64key(16), msg: "aes128 secret"},
		{name: "aes-gcm-192", build: AESGCM, key: "aes-gcm:" + b64key(24), msg: "aes192 secret"},
		{name: "aes-siv", build: AESSIV, key: "aes-siv:" + b64key(64), msg: "aes-siv secret"},
		{name: "aes-pmac-siv", build: AESPMACSIV, key: "aes-pmac-siv:" + b64key(64), msg: "aes-pmac-siv secret"},
		{name: "chacha", build: Chacha20Poly1305, key: "chacha:" + b64key(32), msg: "chacha secret"},
		{name: "xchacha", build: XChacha20Poly1305, key: "xchacha:" + b64key(32), msg: "xchacha secret"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tf, err := c.build(c.key)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			roundTrip(t, tf, []byte(c.msg))
		})
	}
}

func Test_InvalidKey(t *testing.T) {
	cases := []struct {
		name    string
		build   func(string) (value.Transformer, error)
		key     string
		wantErr string
	}{
		{name: "aes-gcm bad base64", build: AESGCM, key: "aes-gcm:!!!not-base64!!!", wantErr: "unable to decode transformer key"},
		{name: "aes-gcm bad length", build: AESGCM, key: "aes-gcm:" + b64key(15), wantErr: "invalid key length"},
		{name: "aes-siv bad length", build: AESSIV, key: "aes-siv:" + b64key(32), wantErr: "invalid secret key length"},
		{name: "aes-pmac-siv bad length", build: AESPMACSIV, key: "aes-pmac-siv:" + b64key(32), wantErr: "invalid secret key length"},
		{name: "chacha bad length", build: Chacha20Poly1305, key: "chacha:" + b64key(16), wantErr: "invalid secret key length"},
		{name: "xchacha bad length", build: XChacha20Poly1305, key: "xchacha:" + b64key(16), wantErr: "invalid secret key length"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := c.build(c.key)
			if err == nil || !strings.Contains(err.Error(), c.wantErr) {
				t.Fatalf("expected %q error, got %v", c.wantErr, err)
			}
		})
	}
}

func Test_DecryptErrors(t *testing.T) {
	tf, err := AESGCM("aes-gcm:" + b64key(32))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	ctx := context.Background()

	// Ciphertext shorter than the nonce.
	if _, err := tf.From(ctx, []byte("short")); err == nil ||
		!strings.Contains(err.Error(), "ciphered text too short") {
		t.Fatalf("expected too-short error, got %v", err)
	}

	// Tampered ciphertext fails to authenticate.
	encrypted, err := tf.To(ctx, []byte("hello"))
	if err != nil {
		t.Fatalf("To: unexpected error: %v", err)
	}
	tampered := append([]byte(nil), encrypted...)
	tampered[len(tampered)-1] ^= 0xFF
	if _, err := tf.From(ctx, tampered); err == nil ||
		!strings.Contains(err.Error(), "failed to decrypt") {
		t.Fatalf("expected decrypt failure, got %v", err)
	}
}

func Test_EncryptWithAdditionalData(t *testing.T) {
	// Additional data from the context is bound into the AEAD.
	tf, err := AESGCM("aes-gcm:" + b64key(32))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	ctx := encryption.WithAdditionalData(context.Background(), []byte("aad"))
	encrypted, err := tf.To(ctx, []byte("hello"))
	if err != nil {
		t.Fatalf("To: unexpected error: %v", err)
	}
	// Decrypting with a different AAD must fail.
	wrongCtx := encryption.WithAdditionalData(context.Background(), []byte("wrong"))
	if _, err := tf.From(wrongCtx, encrypted); err == nil {
		t.Fatal("expected decryption with wrong AAD to fail")
	}
	// Decrypting with the right AAD succeeds.
	decrypted, err := tf.From(ctx, encrypted)
	if err != nil {
		t.Fatalf("From: unexpected error: %v", err)
	}
	if string(decrypted) != "hello" {
		t.Fatalf("unexpected plaintext: %s", decrypted)
	}
}

func Test_ValueTooLarge(t *testing.T) {
	tf, err := AESGCM("aes-gcm:" + b64key(32))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// A plaintext larger than 64MB must be rejected.
	huge := make([]byte, 64*1024*1024+1)
	if _, err := tf.To(context.Background(), huge); err == nil ||
		!strings.Contains(err.Error(), "value too large") {
		t.Fatalf("expected value-too-large error, got %v", err)
	}
}
