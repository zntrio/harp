// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package crypto

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"strings"
	"testing"
)

func Test_CompressedPublicKey_RoundTrip(t *testing.T) {
	curves := []struct {
		name  string
		curve elliptic.Curve
		size  int
	}{
		{name: "p256", curve: elliptic.P256(), size: 33},
		{name: "p384", curve: elliptic.P384(), size: 49},
		{name: "p521", curve: elliptic.P521(), size: 67},
	}
	for _, c := range curves {
		c := c
		t.Run(c.name, func(t *testing.T) {
			priv, err := ecdsa.GenerateKey(c.curve, rand.Reader)
			if err != nil {
				t.Fatalf("unable to generate key: %v", err)
			}
			compressed, err := CompressedPublicKey(&priv.PublicKey)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(compressed) != c.size {
				t.Fatalf("compressed length = %d, want %d", len(compressed), c.size)
			}

			pub, err := PublicKeyFromCompressed(c.curve, compressed)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if pub.X.Cmp(priv.PublicKey.X) != 0 || pub.Y.Cmp(priv.PublicKey.Y) != 0 {
				t.Fatal("round-trip mismatch")
			}
		})
	}
}

func Test_CompressedPublicKey_Invalid(t *testing.T) {
	// A zero-value key is not a valid point on any curve.
	if _, err := CompressedPublicKey(&ecdsa.PublicKey{}); err == nil {
		t.Fatal("expected an error for a zero-value key")
	}
}

func Test_PublicKeyFromCompressed_Invalid(t *testing.T) {
	if _, err := PublicKeyFromCompressed(elliptic.P256(), []byte("invalid")); err == nil ||
		!strings.Contains(err.Error(), "invalid compressed public key") {
		t.Fatalf("expected invalid compressed key error, got %v", err)
	}
}
