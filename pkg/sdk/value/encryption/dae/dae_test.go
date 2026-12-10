// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package dae

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"hash"
	"strings"
	"testing"

	"zntr.io/harp/v2/pkg/sdk/value"
	"zntr.io/harp/v2/pkg/sdk/value/encryption"
)

func b64(n int, seed byte) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = seed + byte(i)
	}
	return base64.URLEncoding.EncodeToString(b)
}

func newGCM(t *testing.T) cipher.AEAD {
	t.Helper()
	block, err := aes.NewCipher(make([]byte, 32))
	if err != nil {
		t.Fatalf("unable to create block cipher: %v", err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		t.Fatalf("unable to create GCM: %v", err)
	}
	return aead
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
		{name: "aes-gcm", build: AESGCM, key: "dae-aes-gcm:" + b64(32, 1), msg: "dae aes-gcm"},
		{name: "aes-gcm-128", build: AESGCM, key: "dae-aes-gcm:" + b64(16, 2), msg: "dae aes128"},
		{name: "aes-gcm-192", build: AESGCM, key: "dae-aes-gcm:" + b64(24, 3), msg: "dae aes192"},
		{name: "aes-gcm-salt", build: AESGCM, key: "dae-aes-gcm:" + b64(32, 1) + ":" + b64(16, 9), msg: "dae aes-gcm salt"},
		{name: "aes-siv", build: AESSIV, key: "dae-aes-siv:" + b64(64, 4), msg: "dae aes-siv"},
		{name: "aes-pmac-siv", build: AESPMACSIV, key: "dae-aes-pmac-siv:" + b64(64, 5), msg: "dae aes-pmac-siv"},
		{name: "chacha", build: Chacha20Poly1305, key: "dae-chacha:" + b64(32, 6), msg: "dae chacha"},
		{name: "xchacha", build: XChacha20Poly1305, key: "dae-xchacha:" + b64(32, 7), msg: "dae xchacha"},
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

func Test_InvalidKeyLength(t *testing.T) {
	cases := []struct {
		name    string
		build   func(string) (value.Transformer, error)
		key     string
		wantErr string
	}{
		{name: "aes-gcm", build: AESGCM, key: "dae-aes-gcm:" + b64(15, 1), wantErr: "invalid key length"},
		{name: "aes-siv", build: AESSIV, key: "dae-aes-siv:" + b64(32, 4), wantErr: "invalid secret key length"},
		{name: "aes-pmac-siv", build: AESPMACSIV, key: "dae-aes-pmac-siv:" + b64(32, 5), wantErr: "invalid secret key length"},
		{name: "chacha", build: Chacha20Poly1305, key: "dae-chacha:" + b64(16, 6), wantErr: "invalid secret key length"},
		{name: "xchacha", build: XChacha20Poly1305, key: "dae-xchacha:" + b64(16, 7), wantErr: "invalid secret key length"},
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

func Test_decodeKey(t *testing.T) {
	t.Run("blank", func(t *testing.T) {
		if _, _, err := decodeKey(""); err == nil ||
			!strings.Contains(err.Error(), "input key must not be blank") {
			t.Fatalf("expected blank error, got %v", err)
		}
	})

	t.Run("too many parts", func(t *testing.T) {
		if _, _, err := decodeKey("a:b:c"); err == nil ||
			!strings.Contains(err.Error(), "unable to decode input key") {
			t.Fatalf("expected parts error, got %v", err)
		}
	})

	t.Run("invalid key base64", func(t *testing.T) {
		if _, _, err := decodeKey("!!!not-base64!!!"); err == nil ||
			!strings.Contains(err.Error(), "unable to decode key") {
			t.Fatalf("expected key decode error, got %v", err)
		}
	})

	t.Run("invalid salt base64", func(t *testing.T) {
		if _, _, err := decodeKey(b64(32, 1) + ":!!!not-base64!!!"); err == nil ||
			!strings.Contains(err.Error(), "unable to decode salt") {
			t.Fatalf("expected salt decode error, got %v", err)
		}
	})

	t.Run("without salt", func(t *testing.T) {
		k, salt, err := decodeKey(b64(32, 1))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(k) != 32 {
			t.Fatalf("expected 32-byte key, got %d", len(k))
		}
		if salt != nil {
			t.Fatal("expected nil salt")
		}
	})

	t.Run("with salt", func(t *testing.T) {
		k, salt, err := decodeKey(b64(32, 1) + ":" + b64(16, 9))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(k) != 32 || len(salt) != 16 {
			t.Fatalf("unexpected key/salt lengths: %d/%d", len(k), len(salt))
		}
	})
}

func Test_deriveKey(t *testing.T) {
	dk, err := deriveKey([]byte("secret"), []byte("salt"), nil, 64)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(dk) != 64 {
		t.Fatalf("expected 64-byte derived key, got %d", len(dk))
	}
}

func Test_HMAC_NonceDeriver(t *testing.T) {
	aead := newGCM(t)
	deriver := HMAC(sha256.New, []byte("key"))
	nonce, err := deriver([]byte("input"), aead)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(nonce) != aead.NonceSize() {
		t.Fatalf("nonce length = %d, want %d", len(nonce), aead.NonceSize())
	}
}

func Test_Keyed_NonceDeriver(t *testing.T) {
	aead := newGCM(t)

	t.Run("happy", func(t *testing.T) {
		khf := func([]byte) (hash.Hash, error) { return sha256.New(), nil }
		deriver := Keyed([]byte("key"), khf)
		nonce, err := deriver([]byte("input"), aead)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(nonce) != aead.NonceSize() {
			t.Fatalf("nonce length = %d, want %d", len(nonce), aead.NonceSize())
		}
	})

	t.Run("khf error", func(t *testing.T) {
		khf := func([]byte) (hash.Hash, error) { return nil, errors.New("boom") }
		deriver := Keyed([]byte("key"), khf)
		if _, err := deriver([]byte("input"), aead); err == nil ||
			!strings.Contains(err.Error(), "unable to initialize blake2b nonce deriver") {
			t.Fatalf("expected init error, got %v", err)
		}
	})
}

func Test_To_ValueTooLarge(t *testing.T) {
	tf, err := AESGCM("dae-aes-gcm:" + b64(32, 1))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	huge := make([]byte, 64*1024*1024+1)
	if _, err := tf.To(context.Background(), huge); err == nil ||
		!strings.Contains(err.Error(), "value too large") {
		t.Fatalf("expected value-too-large error, got %v", err)
	}
}

func Test_From_Errors(t *testing.T) {
	tf, err := AESGCM("dae-aes-gcm:" + b64(32, 1))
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

func Test_To_WithAdditionalData(t *testing.T) {
	tf, err := AESGCM("dae-aes-gcm:" + b64(32, 1))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	ctx := encryption.WithAdditionalData(context.Background(), []byte("aad"))
	encrypted, err := tf.To(ctx, []byte("hello"))
	if err != nil {
		t.Fatalf("To: unexpected error: %v", err)
	}
	wrongCtx := encryption.WithAdditionalData(context.Background(), []byte("wrong"))
	if _, err := tf.From(wrongCtx, encrypted); err == nil {
		t.Fatal("expected decryption with wrong AAD to fail")
	}
	decrypted, err := tf.From(ctx, encrypted)
	if err != nil {
		t.Fatalf("From: unexpected error: %v", err)
	}
	if string(decrypted) != "hello" {
		t.Fatalf("unexpected plaintext: %s", decrypted)
	}
}

func Test_InvalidBase64(t *testing.T) {
	cases := []struct {
		name  string
		build func(string) (value.Transformer, error)
		key   string
	}{
		{name: "aes-gcm", build: AESGCM, key: "dae-aes-gcm:!!!not-base64!!!"},
		{name: "aes-siv", build: AESSIV, key: "dae-aes-siv:!!!not-base64!!!"},
		{name: "aes-pmac-siv", build: AESPMACSIV, key: "dae-aes-pmac-siv:!!!not-base64!!!"},
		{name: "chacha", build: Chacha20Poly1305, key: "dae-chacha:!!!not-base64!!!"},
		{name: "xchacha", build: XChacha20Poly1305, key: "dae-xchacha:!!!not-base64!!!"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := c.build(c.key)
			if err == nil || !strings.Contains(err.Error(), "unable to decode transformer key") {
				t.Fatalf("expected decode error, got %v", err)
			}
		})
	}
}

func Test_deriveKey_EntropyLimit(t *testing.T) {
	// HKDF-SHA256 expands at most 255*32 bytes; requesting more surfaces the
	// underlying reader error.
	if _, err := deriveKey([]byte("secret"), []byte("salt"), nil, 9000); err == nil ||
		!strings.Contains(err.Error(), "unable to derive key") {
		t.Fatalf("expected derive error, got %v", err)
	}
}
