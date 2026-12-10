// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package raw

import (
	"context"
	"strings"
	"testing"

	"github.com/lestrrat-go/jwx/v4/jwk"
	"github.com/stretchr/testify/assert"
	"zntr.io/harp/v2/pkg/sdk/value/signature"
)

var p256PrivateJWK = []byte(`{
    "kty": "EC",
    "d": "sXCIy5HxtyG24MTl3hsgLDqi0dd33WAB_Rae1I_o2Is",
    "crv": "P-256",
    "x": "ykS0SN-EaFIVQUBC7norE9yYAN0ZFxSYYP6p0iofMxw",
    "y": "faQhXipqrhZeHIPFzJEYlxVvCdezZnJs2mKxnraO8_M"
}`)

var p384PrivateJWK = []byte(`{
    "kty": "EC",
    "d": "7YcsmkNxmZdzGyb46ZeDb2I1yr-ja1iw9gspGjq7UDqQ6a61h_ES8c4uU__adkFV",
    "crv": "P-384",
    "x": "dWLSo6PTkL1G68bzTwY3zzrL_QX-pwvP9HUPpQGeSFmj20EWOtfvXXKDrCR0jnJD",
    "y": "lFvTFechH_KmbOEvycryCHy23Cm1qekJYAtn7T_TELpm7zsY290NYlvqDKesGeXx"
}`)

var p521PrivateJWK = []byte(`{
    "kty": "EC",
    "d": "AIqIPpDjCGGwdG1usjkOkzovnv0SMiMgfLTn938E_gp4NBEyQVy4myOilDAEKrxPWw8f1u3FLKhGza-yxevMnfnr",
    "crv": "P-521",
    "x": "AVfi6aKylpZU334mETb2lNO5Ckpzp_L06WG4UQpiFxQMdxxKeldRJTxgt3FCYg5rXbUcKB2vm7Yq1Mxl3CHeBGQ8",
    "y": "AQQurRdp6oLjLbOTosM2cnu91dBL2YShDnqXbaUyFlGYoUJB6LPwwph9Uu0qHKCeK6QxZmHWxST2iky7ObEfM8GC"
}`)

var ed25519PrivateJWK = []byte(`{
    "kty": "OKP",
    "d": "ytOw6kKTTVJUKCnX5HgmhsGguNFQ18ECIS2C-ujJv-s",
    "crv": "Ed25519",
    "x": "K5i0d37-eRk8-EPwo2bpcmM-HGmzLiqRtWnk7oR3FCs"
}`)

func mustDecodeJWK(input []byte) jwk.Key {
	k, err := jwk.ParseKey(input)
	if err != nil {
		panic(err)
	}

	return k
}

func mustRawKey(k jwk.Key) any {
	raw, err := jwk.Export[any](k)
	if err != nil {
		panic(err)
	}

	return raw
}

func mustPublicKey(k jwk.Key) any {
	pub, err := k.PublicKey()
	if err != nil {
		panic(err)
	}

	return mustRawKey(pub)
}

// -----------------------------------------------------------------------------.
func Test_rawTransformer_Roundtrip(t *testing.T) {
	testcases := []struct {
		name       string
		privateKey jwk.Key
	}{
		{
			name:       "ed25519",
			privateKey: mustDecodeJWK(ed25519PrivateJWK),
		},
		{
			name:       "p256",
			privateKey: mustDecodeJWK(p256PrivateJWK),
		},
		{
			name:       "p384",
			privateKey: mustDecodeJWK(p384PrivateJWK),
		},
		{
			name:       "p521",
			privateKey: mustDecodeJWK(p521PrivateJWK),
		},
	}
	for _, tt := range testcases {
		t.Run(tt.name, func(t *testing.T) {
			signer := &rawTransformer{
				key: mustRawKey(tt.privateKey),
			}

			verifier := &rawTransformer{
				key: mustPublicKey(tt.privateKey),
			}

			// Prepare context
			ctx := context.Background()
			input := []byte("test")

			signed, err := signer.To(ctx, input)
			assert.NoError(t, err)

			payload, err := verifier.From(ctx, signed)
			assert.NoError(t, err)

			assert.Equal(t, input, payload)
		})
	}
}

func Test_rawTransformer_PreHashed(t *testing.T) {
	testcases := []struct {
		name       string
		privateKey jwk.Key
		input      []byte
	}{
		{
			name:       "p256",
			privateKey: mustDecodeJWK(p256PrivateJWK),
			input:      []byte("00000000000000000000000000000000"),
		},
		{
			name:       "p384",
			privateKey: mustDecodeJWK(p384PrivateJWK),
			input:      []byte("000000000000000000000000000000000000000000000000"),
		},
		{
			name:       "p521",
			privateKey: mustDecodeJWK(p521PrivateJWK),
			input:      []byte("0000000000000000000000000000000000000000000000000000000000000000"),
		},
	}
	for _, tt := range testcases {
		t.Run(tt.name, func(t *testing.T) {
			signer := &rawTransformer{
				key: mustRawKey(tt.privateKey),
			}

			verifier := &rawTransformer{
				key: mustPublicKey(tt.privateKey),
			}

			// Prepare context
			ctx := signature.WithInputPreHashed(context.Background(), true)

			signed, err := signer.To(ctx, tt.input)
			assert.NoError(t, err)

			payload, err := verifier.From(ctx, signed)
			assert.NoError(t, err)

			assert.Equal(t, tt.input, payload)
		})
	}
}

func Test_rawTransformer_Roundtrip_WithDeterministic(t *testing.T) {
	testcases := []struct {
		name       string
		privateKey jwk.Key
	}{
		{
			name:       "p256",
			privateKey: mustDecodeJWK(p256PrivateJWK),
		},
		{
			name:       "p384",
			privateKey: mustDecodeJWK(p384PrivateJWK),
		},
		{
			name:       "p521",
			privateKey: mustDecodeJWK(p521PrivateJWK),
		},
	}
	for _, tt := range testcases {
		t.Run(tt.name, func(t *testing.T) {
			signer := &rawTransformer{
				key: mustRawKey(tt.privateKey),
			}

			verifier := &rawTransformer{
				key: mustPublicKey(tt.privateKey),
			}

			// Prepare context
			ctx := signature.WithDetermisticSignature(context.Background(), true)
			input := []byte("test")

			signed, err := signer.To(ctx, input)
			assert.NoError(t, err)

			payload, err := verifier.From(ctx, signed)
			assert.NoError(t, err)

			assert.Equal(t, input, payload)
		})
	}
}

func Test_To_NilKey(t *testing.T) {
	tf := &rawTransformer{key: nil}
	if _, err := tf.To(context.Background(), []byte("x")); err == nil ||
		!strings.Contains(err.Error(), "signer key must not be nil") {
		t.Fatalf("expected nil-key error, got %v", err)
	}
}

func Test_To_UnsupportedKey(t *testing.T) {
	tf := &rawTransformer{key: "not-a-key"}
	if _, err := tf.To(context.Background(), []byte("x")); err == nil ||
		!strings.Contains(err.Error(), "key is not supported") {
		t.Fatalf("expected unsupported-key error, got %v", err)
	}
}

func Test_To_Detached(t *testing.T) {
	signer := &rawTransformer{key: mustRawKey(mustDecodeJWK(p256PrivateJWK))}
	ctx := signature.WithDetachedSignature(context.Background(), true)
	sig, err := signer.To(ctx, []byte("test"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// A detached P256 signature is exactly 64 bytes (r || s), with no payload.
	if len(sig) != 64 {
		t.Fatalf("expected 64-byte detached signature, got %d", len(sig))
	}
}

func Test_To_InvalidPreHashLength(t *testing.T) {
	signer := &rawTransformer{key: mustRawKey(mustDecodeJWK(p256PrivateJWK))}
	ctx := signature.WithInputPreHashed(context.Background(), true)
	if _, err := signer.To(ctx, []byte("short")); err == nil ||
		!strings.Contains(err.Error(), "invalid pre-hash length") {
		t.Fatalf("expected pre-hash length error, got %v", err)
	}
}

func Test_From_UnsupportedKey(t *testing.T) {
	tf := &rawTransformer{key: "not-a-key"}
	if _, err := tf.From(context.Background(), []byte("x")); err == nil ||
		!strings.Contains(err.Error(), "key is not supported") {
		t.Fatalf("expected unsupported-key error, got %v", err)
	}
}

func Test_From_Ed25519_VerifyFail(t *testing.T) {
	priv := mustDecodeJWK(ed25519PrivateJWK)
	signer := &rawTransformer{key: mustRawKey(priv)}
	verifier := &rawTransformer{key: mustPublicKey(priv)}

	signed, err := signer.To(context.Background(), []byte("test"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	tampered := append([]byte(nil), signed...)
	tampered[0] ^= 0xFF
	if _, err := verifier.From(context.Background(), tampered); err == nil ||
		!strings.Contains(err.Error(), "unable to validate input signature") {
		t.Fatalf("expected validation error, got %v", err)
	}
}

func Test_From_Ecdsa_TooShort(t *testing.T) {
	priv := mustDecodeJWK(p256PrivateJWK)
	verifier := &rawTransformer{key: mustPublicKey(priv)}
	if _, err := verifier.From(context.Background(), []byte("short")); err == nil ||
		!strings.Contains(err.Error(), "too short signature") {
		t.Fatalf("expected too-short error, got %v", err)
	}
}

func Test_From_Ecdsa_VerifyFail(t *testing.T) {
	priv := mustDecodeJWK(p256PrivateJWK)
	signer := &rawTransformer{key: mustRawKey(priv)}
	verifier := &rawTransformer{key: mustPublicKey(priv)}

	signed, err := signer.To(context.Background(), []byte("test"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	tampered := append([]byte(nil), signed...)
	tampered[0] ^= 0xFF
	if _, err := verifier.From(context.Background(), tampered); err == nil ||
		!strings.Contains(err.Error(), "unable to validate input signature") {
		t.Fatalf("expected validation error, got %v", err)
	}
}

func Test_From_InvalidPreHashLength(t *testing.T) {
	priv := mustDecodeJWK(p256PrivateJWK)
	verifier := &rawTransformer{key: mustPublicKey(priv)}
	ctx := signature.WithInputPreHashed(context.Background(), true)

	// 64-byte signature followed by a digest of the wrong length.
	input := append(make([]byte, 64), []byte("short")...)
	if _, err := verifier.From(ctx, input); err == nil ||
		!strings.Contains(err.Error(), "invalid pre-hash length") {
		t.Fatalf("expected pre-hash length error, got %v", err)
	}
}

func Test_hashFromCurve_Unsupported(t *testing.T) {
	tf := &rawTransformer{}
	if _, err := tf.hashFromCurve(nil); err == nil ||
		!strings.Contains(err.Error(), "current curve is not supported") {
		t.Fatalf("expected unsupported-curve error, got %v", err)
	}
}

func Test_privateKeySizeFromCurve_Unsupported(t *testing.T) {
	tf := &rawTransformer{}
	if _, err := tf.privateKeySizeFromCurve(nil); err == nil ||
		!strings.Contains(err.Error(), "current curve is not supported") {
		t.Fatalf("expected unsupported-curve error, got %v", err)
	}
}
