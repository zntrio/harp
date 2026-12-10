// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package crypto

import (
	"crypto/ed25519"
	"crypto/rand"
	"strings"
	"testing"

	"zntr.io/harp/v2/build/fips"
)

// enableFIPS turns on harp's FIPS gating for the duration of a test. It is a
// no-op guard in case the package is ever built with the fips tag.
func enableFIPS(t *testing.T) {
	t.Helper()
	if fips.Enabled() {
		t.Skip("FIPS mode is compiled in; env toggling not applicable")
	}
	t.Setenv("HARP_FIPS_MODE", "1")
	if !fips.Enabled() {
		t.Fatal("expected FIPS mode to be enabled via env")
	}
}

func Test_ToJWK_FIPS(t *testing.T) {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("unable to generate ed25519: %v", err)
	}
	enableFIPS(t)
	if _, err := ToJWK(priv); err == nil ||
		!strings.Contains(err.Error(), "ed25519 key processing is disabled in FIPS Mode") {
		t.Fatalf("expected FIPS ed25519 error, got %v", err)
	}
}

func Test_FromJWK_FIPS(t *testing.T) {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("unable to generate ed25519: %v", err)
	}
	jwkStr, err := ToJWK(priv)
	if err != nil {
		t.Fatalf("unable to encode JWK: %v", err)
	}
	enableFIPS(t)
	if _, err := FromJWK(jwkStr); err == nil ||
		!strings.Contains(err.Error(), "ed25519 key processing is disabled in FIPS Mode") {
		t.Fatalf("expected FIPS ed25519 error, got %v", err)
	}
}

func Test_ToPEM_FIPS(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("unable to generate ed25519: %v", err)
	}
	enableFIPS(t)
	if _, err := ToPEM(priv); err == nil ||
		!strings.Contains(err.Error(), "ed25519 key processing is disabled in FIPS Mode") {
		t.Fatalf("expected FIPS ed25519 error, got %v", err)
	}
	if _, err := ToPEM(pub); err == nil {
		t.Fatal("expected FIPS ed25519 error for public key")
	}
}

func Test_KeyToBytes_FIPS(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("unable to generate ed25519: %v", err)
	}
	enableFIPS(t)
	if _, err := KeyToBytes(priv); err == nil ||
		!strings.Contains(err.Error(), "disabled in FIPS Mode") {
		t.Fatalf("expected FIPS ed25519 error, got %v", err)
	}
	if _, err := KeyToBytes(pub); err == nil {
		t.Fatal("expected FIPS ed25519 error for public key")
	}
}

func Test_ToSSH_FIPS(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("unable to generate ed25519: %v", err)
	}
	enableFIPS(t)
	if _, err := ToSSH(pub); err == nil ||
		!strings.Contains(err.Error(), "ed25519 public key processing is disabled in FIPS Mode") {
		t.Fatalf("expected FIPS ed25519 public error, got %v", err)
	}
	if _, err := ToSSH(priv); err == nil ||
		!strings.Contains(err.Error(), "ed25519 private key processing is disabled in FIPS Mode") {
		t.Fatalf("expected FIPS ed25519 private error, got %v", err)
	}
}

func Test_ToJWS_FIPS(t *testing.T) {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("unable to generate ed25519: %v", err)
	}
	enableFIPS(t)
	if _, err := ToJWS(map[string]string{"a": "b"}, priv); err == nil ||
		!strings.Contains(err.Error(), "signature with Ed25519 key is disabled in FIPS Mode") {
		t.Fatalf("expected FIPS ed25519 error, got %v", err)
	}
}

func Test_Keypair_FIPS(t *testing.T) {
	enableFIPS(t)
	if _, err := Keypair("ssh"); err == nil ||
		!strings.Contains(err.Error(), "ed25519 key processing is disabled in FIPS Mode") {
		t.Fatalf("expected FIPS ed25519 error, got %v", err)
	}
	if _, err := Keypair("naclbox"); err == nil ||
		!strings.Contains(err.Error(), "x25519 key processing is disabled in FIPS Mode") {
		t.Fatalf("expected FIPS x25519 error, got %v", err)
	}
}

func Test_Key_FIPS(t *testing.T) {
	enableFIPS(t)
	for _, keyType := range []string{"aes:siv", "secretbox", "chacha20"} {
		keyType := keyType
		t.Run(keyType, func(t *testing.T) {
			if _, err := Key(keyType); err == nil ||
				!strings.Contains(err.Error(), "disabled in FIPS Mode") {
				t.Fatalf("expected FIPS error for %s, got %v", keyType, err)
			}
		})
	}
}
