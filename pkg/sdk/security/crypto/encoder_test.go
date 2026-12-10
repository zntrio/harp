// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package crypto

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	_ "golang.org/x/crypto/blake2b"
	"zntr.io/harp/v2/pkg/sdk/security/crypto/bech32"
)

func TestToJWK(t *testing.T) {
	priv, pub, err := generateKeyPair("rsa")
	if err != nil {
		t.Error("unable to generate rsa key")
		return
	}

	tests := []struct {
		name    string
		args    any
		want    string
		wantErr bool
	}{
		{
			name:    "nil",
			args:    nil,
			wantErr: true,
		},
		{
			name:    "private",
			args:    priv,
			wantErr: false,
		},
		{
			name:    "public",
			args:    pub,
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ToJWK(tt.args)
			if (err != nil) != tt.wantErr {
				t.Errorf("ToJWK() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
		})
	}
}

func TestToPEM(t *testing.T) {
	rsaPriv, rsaPub, err := generateKeyPair("rsa")
	if err != nil {
		t.Error("unable to generate rsa key")
		return
	}

	ecPriv, ecPub, err := generateKeyPair("ec")
	if err != nil {
		t.Error("unable to generate ec key")
		return
	}

	edPriv, edPub, err := generateKeyPair("ssh")
	if err != nil {
		t.Error("unable to generate ssh key")
		return
	}

	tests := []struct {
		name    string
		args    any
		want    string
		wantErr bool
	}{
		{
			name:    "nil",
			args:    nil,
			wantErr: true,
		},
		{
			name:    "RSA private",
			args:    rsaPriv,
			wantErr: false,
		},
		{
			name:    "RSA public",
			args:    rsaPub,
			wantErr: false,
		},
		{
			name:    "EC private",
			args:    ecPriv,
			wantErr: false,
		},
		{
			name:    "EC public",
			args:    ecPub,
			wantErr: false,
		},
		{
			name:    "SSH private",
			args:    edPriv,
			wantErr: false,
		},
		{
			name:    "SSH public",
			args:    edPub,
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ToPEM(tt.args)
			if (err != nil) != tt.wantErr {
				t.Errorf("ToPEM() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
		})
	}
}

func TestEncryptPEM(t *testing.T) {
	_, rsaPriv, err := generateKeyPair("rsa")
	if err != nil {
		t.Error("unable to generate rsa key")
		return
	}

	rsaPrivPem, err := ToPEM(rsaPriv)
	if err != nil {
		t.Error("unable to generate rsa key PEM")
		return
	}

	type args struct {
		pemData    string
		passphrase string
	}
	tests := []struct {
		name    string
		args    args
		want    string
		wantErr bool
	}{
		{
			name:    "nil",
			args:    args{},
			wantErr: true,
		},
		{
			name: "nil pem data",
			args: args{
				pemData:    "",
				passphrase: "foo",
			},
			wantErr: true,
		},
		{
			name: "empty passphrase",
			args: args{
				pemData:    rsaPrivPem,
				passphrase: "",
			},
			wantErr: true,
		},
		{
			name: "passphrase too short",
			args: args{
				pemData:    rsaPrivPem,
				passphrase: "foo",
			},
			wantErr: true,
		},
		{
			name: "valid",
			args: args{
				pemData:    rsaPrivPem,
				passphrase: "clash-cement-plywood-repeater-shrubbery-landscape-aghast-sulfur",
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := EncryptPEM(tt.args.pemData, tt.args.passphrase)
			if (err != nil) != tt.wantErr {
				t.Errorf("EncryptPEM() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
		})
	}
}

func TestToSSH(t *testing.T) {
	rsaPub, rsaPriv, err := generateKeyPair("rsa")
	if err != nil {
		t.Error("unable to generate rsa key")
		return
	}

	ecPub, ecPriv, err := generateKeyPair("ec")
	if err != nil {
		t.Error("unable to generate ec key")
		return
	}

	edPub, edPriv, err := generateKeyPair("ssh")
	if err != nil {
		t.Error("unable to generate ssh key")
		return
	}

	tests := []struct {
		name    string
		args    any
		want    string
		wantErr bool
	}{
		{
			name:    "nil",
			args:    nil,
			wantErr: true,
		},
		{
			name:    "RSA private",
			args:    rsaPriv,
			wantErr: false,
		},
		{
			name:    "RSA public",
			args:    rsaPub,
			wantErr: false,
		},
		{
			name:    "EC private",
			args:    ecPriv,
			wantErr: false,
		},
		{
			name:    "EC public",
			args:    ecPub,
			wantErr: false,
		},
		{
			name:    "SSH private",
			args:    edPriv,
			wantErr: false,
		},
		{
			name:    "SSH public",
			args:    edPub,
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ToSSH(tt.args)
			if (err != nil) != tt.wantErr {
				t.Errorf("ToSSH() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
		})
	}
}

func TestFromJWK(t *testing.T) {
	type args struct {
		jwk string
	}
	tests := []struct {
		name    string
		args    args
		want    any
		wantErr bool
	}{
		{
			name:    "blank",
			wantErr: true,
		},
		{
			name: "valid - private",
			args: args{
				jwk: `{	"kty": "EC", "d": "KtNle6xh0XBGhJbJEzP-5TiWdB6_dVkoWeWeo-VUVUI", "crv": "P-256", "x": "eoZzawRZk9sL9pkNYIKJJU34FyckdDAQg7LM2z0wez4", "y": "3Z6Z3vv1QQmQ3S5_4aeFnqrENhOBmBreXGYsbbLTLh8"	}`,
			},
			wantErr: false,
		},
		{
			name: "valid - public",
			args: args{
				jwk: `{	"kty": "EC", "crv": "P-256", "x": "eoZzawRZk9sL9pkNYIKJJU34FyckdDAQg7LM2z0wez4", "y": "3Z6Z3vv1QQmQ3S5_4aeFnqrENhOBmBreXGYsbbLTLh8"	}`,
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := FromJWK(tt.args.jwk)
			if (err != nil) != tt.wantErr {
				t.Errorf("FromJWK() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
		})
	}
}

func TestEncryptJWE(t *testing.T) {
	type args struct {
		key     string
		payload any
	}
	tests := []struct {
		name    string
		args    args
		want    string
		wantErr bool
	}{
		{
			name:    "blank",
			wantErr: false,
		},
		{
			name: "claims",
			args: args{
				key: "test",
				payload: map[string]any{
					"sub": "test",
				},
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := EncryptJWE(tt.args.key, tt.args.payload)
			if (err != nil) != tt.wantErr {
				t.Errorf("EncryptJWE() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
		})
	}
}

func Test_EncryptDecryptJWE(t *testing.T) {
	claims := map[string]any{
		"sub": "test",
	}

	jwe, err := EncryptJWE("test", claims)
	if err != nil {
		t.Fatalf("unable to encrypt claims: %v", err)
	}

	got, err := DecryptJWE("test", jwe)
	if err != nil {
		t.Fatalf("unable to decrypt claims: %v", err)
	}

	if report := cmp.Diff(claims, got); report != "" {
		t.Errorf("%s", report)
	}
}

func TestToJWS(t *testing.T) {
	_, ecPriv, err := generateKeyPair("ec")
	if err != nil {
		t.Error("unable to generate ec key")
		return
	}

	type args struct {
		payload any
		privkey any
	}
	tests := []struct {
		name    string
		args    args
		want    string
		wantErr bool
	}{
		{
			name: "blank",
			args: args{
				privkey: ecPriv,
			},
			wantErr: false,
		},
		{
			name: "claims",
			args: args{
				privkey: ecPriv,
				payload: map[string]any{
					"sub": "test",
				},
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ToJWS(tt.args.payload, tt.args.privkey)
			if (err != nil) != tt.wantErr {
				t.Errorf("ToJWS() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
		})
	}
}

func selfSignedCert(t *testing.T) *x509.Certificate {
	t.Helper()
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("unable to generate key: %v", err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "test"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &priv.PublicKey, priv)
	if err != nil {
		t.Fatalf("unable to create certificate: %v", err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatalf("unable to parse certificate: %v", err)
	}
	return cert
}

func Test_KeyToBytes(t *testing.T) {
	rsaPub, rsaPriv, err := generateKeyPair("rsa")
	if err != nil {
		t.Fatalf("unable to generate rsa: %v", err)
	}
	ecPub, ecPriv, err := generateKeyPair("ec")
	if err != nil {
		t.Fatalf("unable to generate ec: %v", err)
	}
	edPub, edPriv, err := generateKeyPair("ssh")
	if err != nil {
		t.Fatalf("unable to generate ed25519: %v", err)
	}

	cases := []struct {
		name string
		key  any
	}{
		{name: "rsa private", key: rsaPriv},
		{name: "rsa public", key: rsaPub},
		{name: "ec private", key: ecPriv},
		{name: "ec public", key: ecPub},
		{name: "ed25519 private", key: edPriv},
		{name: "ed25519 public", key: edPub},
	}
	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			btes, err := KeyToBytes(c.key)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(btes) == 0 {
				t.Fatal("expected non-empty bytes")
			}
		})
	}

	t.Run("nil", func(t *testing.T) {
		if _, err := KeyToBytes(nil); err == nil ||
			!strings.Contains(err.Error(), "unable to encode nil key") {
			t.Fatalf("expected nil key error, got %v", err)
		}
	})

	t.Run("unsupported", func(t *testing.T) {
		if _, err := KeyToBytes("not-a-key"); err == nil ||
			!strings.Contains(err.Error(), "given key type is not supported") {
			t.Fatalf("expected unsupported error, got %v", err)
		}
	})
}

func Test_ToJWK_Gaps(t *testing.T) {
	t.Run("nil", func(t *testing.T) {
		if _, err := ToJWK(nil); err == nil ||
			!strings.Contains(err.Error(), "unable to encode nil key") {
			t.Fatalf("expected nil key error, got %v", err)
		}
	})

	t.Run("ec", func(t *testing.T) {
		_, priv, err := generateKeyPair("ec")
		if err != nil {
			t.Fatalf("unable to generate ec: %v", err)
		}
		if _, err := ToJWK(priv); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("ed25519", func(t *testing.T) {
		_, priv, err := generateKeyPair("ssh")
		if err != nil {
			t.Fatalf("unable to generate ed25519: %v", err)
		}
		if _, err := ToJWK(priv); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("unsupported", func(t *testing.T) {
		if _, err := ToJWK("not-a-key"); err == nil {
			t.Fatal("expected an error for an unsupported key")
		}
	})
}

func Test_FromJWK_Gaps(t *testing.T) {
	t.Run("parse error", func(t *testing.T) {
		if _, err := FromJWK("not-a-jwk"); err == nil ||
			!strings.Contains(err.Error(), "unable to decode JWK") {
			t.Fatalf("expected decode error, got %v", err)
		}
	})

	t.Run("private key", func(t *testing.T) {
		_, priv, err := generateKeyPair("ec")
		if err != nil {
			t.Fatalf("unable to generate ec: %v", err)
		}
		jwkStr, err := ToJWK(priv)
		if err != nil {
			t.Fatalf("unable to encode JWK: %v", err)
		}
		got, err := FromJWK(jwkStr)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got == nil {
			t.Fatal("expected a key")
		}
	})

	t.Run("public key", func(t *testing.T) {
		pub, _, err := generateKeyPair("ec")
		if err != nil {
			t.Fatalf("unable to generate ec: %v", err)
		}
		jwkStr, err := ToJWK(pub)
		if err != nil {
			t.Fatalf("unable to encode JWK: %v", err)
		}
		got, err := FromJWK(jwkStr)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got == nil {
			t.Fatal("expected a key")
		}
	})

	t.Run("symmetric oct key", func(t *testing.T) {
		// A minimal oct JWK: neither public nor private.
		jwkStr := `{"kty":"oct","k":"c2VjcmV0c2VjcmV0"}`
		got, err := FromJWK(jwkStr)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got == nil {
			t.Fatal("expected a key")
		}
	})
}

func Test_ToPEM_Gaps(t *testing.T) {
	t.Run("nil", func(t *testing.T) {
		if _, err := ToPEM(nil); err == nil ||
			!strings.Contains(err.Error(), "unable to encode nil key") {
			t.Fatalf("expected nil key error, got %v", err)
		}
	})

	t.Run("unsupported", func(t *testing.T) {
		if _, err := ToPEM("not-a-key"); err == nil ||
			!strings.Contains(err.Error(), "unable to serialize input as PEM") {
			t.Fatalf("expected serialize error, got %v", err)
		}
	})
}

func Test_ToSSH_Gaps(t *testing.T) {
	rsaPub, rsaPriv, err := generateKeyPair("rsa")
	if err != nil {
		t.Fatalf("unable to generate rsa: %v", err)
	}
	ecPub, _, err := generateKeyPair("ec")
	if err != nil {
		t.Fatalf("unable to generate ec: %v", err)
	}
	edPub, edPriv, err := generateKeyPair("ssh")
	if err != nil {
		t.Fatalf("unable to generate ed25519: %v", err)
	}

	cases := []struct {
		name string
		key  any
	}{
		{name: "rsa public", key: rsaPub},
		{name: "ec public", key: ecPub},
		{name: "ed25519 public", key: edPub},
		{name: "rsa private", key: rsaPriv},
		{name: "ed25519 private", key: edPriv},
	}
	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			if _, err := ToSSH(c.key); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}

	t.Run("nil", func(t *testing.T) {
		if _, err := ToSSH(nil); err == nil ||
			!strings.Contains(err.Error(), "unable to encode nil key") {
			t.Fatalf("expected nil key error, got %v", err)
		}
	})
}

func Test_ToJWS_Gaps(t *testing.T) {
	payload := map[string]string{"sub": "test"}

	cases := []struct {
		name    string
		keyType string
	}{
		{name: "rsa", keyType: "rsa"},
		{name: "ec p256", keyType: "ec"},
		{name: "ec p384", keyType: "ec:high"},
		{name: "ec p521", keyType: "ec:strong"},
		{name: "ed25519", keyType: "ssh"},
	}
	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			_, priv, err := generateKeyPair(c.keyType)
			if err != nil {
				t.Fatalf("unable to generate key: %v", err)
			}
			if _, err := ToJWS(payload, priv); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}

	t.Run("unsupported key", func(t *testing.T) {
		if _, err := ToJWS(payload, "not-a-key"); err == nil ||
			!strings.Contains(err.Error(), "this private key type is not supported") {
			t.Fatalf("expected unsupported error, got %v", err)
		}
	})

	t.Run("marshal error", func(t *testing.T) {
		_, priv, err := generateKeyPair("ec")
		if err != nil {
			t.Fatalf("unable to generate ec: %v", err)
		}
		// A func cannot be marshaled to JSON.
		if _, err := ToJWS(func() {}, priv); err == nil ||
			!strings.Contains(err.Error(), "unable to marshal payload as json") {
			t.Fatalf("expected marshal error, got %v", err)
		}
	})
}

func Test_ParseJWT_And_VerifyJWT(t *testing.T) {
	_, priv, err := generateKeyPair("ec")
	if err != nil {
		t.Fatalf("unable to generate ec: %v", err)
	}
	ecPriv := priv.(*ecdsa.PrivateKey)
	payload := map[string]string{"sub": "test", "iss": "harp"}

	token, err := ToJWS(payload, ecPriv)
	if err != nil {
		t.Fatalf("unable to sign: %v", err)
	}

	t.Run("parse", func(t *testing.T) {
		got, err := ParseJWT(token)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got == nil {
			t.Fatal("expected claims")
		}
	})

	t.Run("verify", func(t *testing.T) {
		got, err := VerifyJWT(token, &ecPriv.PublicKey)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got == nil {
			t.Fatal("expected claims")
		}
	})

	t.Run("parse invalid", func(t *testing.T) {
		if _, err := ParseJWT("not-a-token"); err == nil ||
			!strings.Contains(err.Error(), "unable to parse input token") {
			t.Fatalf("expected parse error, got %v", err)
		}
	})

	t.Run("verify invalid", func(t *testing.T) {
		if _, err := VerifyJWT("not-a-token", &ecPriv.PublicKey); err == nil {
			t.Fatal("expected a parse error")
		}
	})

	t.Run("verify wrong key", func(t *testing.T) {
		_, otherPriv, err := generateKeyPair("ec")
		if err != nil {
			t.Fatalf("unable to generate ec: %v", err)
		}
		other := otherPriv.(*ecdsa.PrivateKey)
		if _, err := VerifyJWT(token, &other.PublicKey); err == nil {
			t.Fatal("expected a verification error")
		}
	})
}

func Test_Bech32Decode(t *testing.T) {
	data := []byte{0x01, 0x02, 0x03, 0xff}
	encoded, err := bech32.Encode("hrp", data)
	if err != nil {
		t.Fatalf("unable to encode: %v", err)
	}

	got, err := Bech32Decode(encoded)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got == nil {
		t.Fatal("expected a decoded value")
	}

	t.Run("invalid", func(t *testing.T) {
		if _, err := Bech32Decode("not!!bech32"); err == nil ||
			!strings.Contains(err.Error(), "unable to decode Bech32") {
			t.Fatalf("expected decode error, got %v", err)
		}
	})
}

func Test_ToTLSA(t *testing.T) {
	cert := selfSignedCert(t)

	cases := []struct {
		name     string
		selector uint8
		mtype    uint8
	}{
		{name: "raw/raw", selector: 0, mtype: 0},
		{name: "spki/sha256", selector: 1, mtype: 1},
		{name: "spki/sha512", selector: 1, mtype: 2},
		{name: "raw/sha256", selector: 0, mtype: 1},
	}
	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			out, err := ToTLSA(c.selector, c.mtype, cert)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if out == "" {
				t.Fatal("expected a non-empty TLSA record")
			}
		})
	}

	t.Run("unknown selector", func(t *testing.T) {
		if _, err := ToTLSA(9, 0, cert); err == nil ||
			!strings.Contains(err.Error(), "unknown TLSA selector") {
			t.Fatalf("expected selector error, got %v", err)
		}
	})

	t.Run("unknown mtype", func(t *testing.T) {
		if _, err := ToTLSA(0, 9, cert); err == nil ||
			!strings.Contains(err.Error(), "unknown TLSA matching type") {
			t.Fatalf("expected mtype error, got %v", err)
		}
	})
}

func Test_EncryptJWE_MarshalError(t *testing.T) {
	// A func cannot be marshaled to JSON.
	if _, err := EncryptJWE("a-passphrase-with-enough-length", func() {}); err == nil ||
		!strings.Contains(err.Error(), "unable to marshal content") {
		t.Fatalf("expected marshal error, got %v", err)
	}
}

func Test_DecryptJWE_WrongKey(t *testing.T) {
	token, err := EncryptJWE("a-passphrase-with-enough-length", map[string]string{"a": "b"})
	if err != nil {
		t.Fatalf("unable to encrypt: %v", err)
	}
	if _, err := DecryptJWE("a-completely-different-passphrase", token); err == nil ||
		!strings.Contains(err.Error(), "unable to decrypt JWE") {
		t.Fatalf("expected decrypt error, got %v", err)
	}
}

func Test_EncryptPEM_ParseError(t *testing.T) {
	// A passphrase of at least 32 characters, but invalid PEM data.
	passphrase := "this-passphrase-is-definitely-long-enough"
	if _, err := EncryptPEM("not a pem", passphrase); err == nil ||
		!strings.Contains(err.Error(), "unable to parse input PEM data") {
		t.Fatalf("expected parse error, got %v", err)
	}
}

func FuzzFromJWK(f *testing.F) {
	// Making sure FromJWK never panics
	f.Add(`{"kty": "EC", "crv": "P-256", "x": "eoZzawRZk9sL9pkNYIKJJU34FyckdDAQg7LM2z0wez4", "y": "3Z6Z3vv1QQmQ3S5_4aeFnqrENhOBmBreXGYsbbLTLh8"}`)
	f.Fuzz(func(t *testing.T, jwkStr string) {
		// Execute
		FromJWK(jwkStr)
	})
}

func FuzzParseJWT(f *testing.F) {
	// Making sure ParseJWT never panics
	_, priv, err := generateKeyPair("ec")
	if err != nil {
		panic(err)
	}

	seedToken, err := ToJWS(map[string]string{"sub": "test", "iss": "harp"}, priv.(*ecdsa.PrivateKey))
	if err != nil {
		panic(err)
	}

	f.Add(seedToken)
	f.Fuzz(func(t *testing.T, token string) {
		// Execute
		ParseJWT(token)
	})
}

func FuzzDecryptJWE(f *testing.F) {
	// Making sure DecryptJWE never panics
	seedToken, err := EncryptJWE("a-passphrase-with-enough-length", map[string]string{"a": "b"})
	if err != nil {
		panic(err)
	}

	f.Add("a-passphrase-with-enough-length", seedToken)
	f.Fuzz(func(t *testing.T, key, token string) {
		// Execute
		DecryptJWE(key, token)
	})
}
