// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package v2

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"testing"

	"github.com/awnumar/memguard"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/stretchr/testify/assert"
	"google.golang.org/protobuf/proto"
	containerv1 "zntr.io/harp/v2/api/gen/go/harp/container/v1"
	"zntr.io/harp/v2/pkg/container/seal"
	"zntr.io/harp/v2/pkg/sdk/security/crypto"
)

var (
	opt = cmp.FilterPath(
		func(p cmp.Path) bool {
			// Remove ignoring of the fields below once go-cmp is able to ignore generated fields.
			// See https://github.com/google/go-cmp/issues/153
			ignoreXXXCache :=
				p.String() == "XXX_sizecache" ||
					p.String() == "Headers.XXX_sizecache"
			return ignoreXXXCache
		}, cmp.Ignore())

	ignoreOpts = []cmp.Option{
		cmpopts.IgnoreUnexported(containerv1.Container{}),
		cmpopts.IgnoreUnexported(containerv1.Header{}),
		opt,
	}
)

// -----------------------------------------------------------------------------

func TestSeal(t *testing.T) {
	type args struct {
		container      *containerv1.Container
		peersPublicKey []string
	}
	tests := []struct {
		name    string
		args    args
		want    *containerv1.Container
		wantErr bool
	}{
		{
			name:    "nil",
			wantErr: true,
		},
		{
			name: "empty container",
			args: args{
				container: &containerv1.Container{},
			},
			wantErr: true,
		},
		{
			name: "empty container headers",
			args: args{
				container: &containerv1.Container{
					Headers: &containerv1.Header{},
				},
			},
			wantErr: true,
		},
		// ---------------------------------------------------------------------
		{
			name: "valid",
			args: args{
				container: &containerv1.Container{
					Headers: &containerv1.Header{},
					Raw:     []byte{0x01, 0x02, 0x03, 0x04},
				},
				peersPublicKey: []string{
					"v2.sk.AuSjVpMZben6n9fXiaDj8bMjSvhcZ9n7c82VOt7v9_UBzZJaMLamkQUFAVp_9frpAg",
					"v2.sk.A0V1xCxGNtVAE9EVhaKi-pIADhd1in8xV_FI5Y0oHSHLAkew9gDAqiALSd6VgvBCbQ",
				},
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			adapter := New()
			_, err := adapter.Seal(rand.Reader, tt.args.container, tt.args.peersPublicKey...)
			if (err != nil) != tt.wantErr {
				t.Errorf("Seal() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
		})
	}
}

func TestSealWithPSK(t *testing.T) {
	psk := memguard.NewBufferRandom(64)

	type args struct {
		container      *containerv1.Container
		peersPublicKey []string
	}
	tests := []struct {
		name    string
		args    args
		want    *containerv1.Container
		wantErr bool
	}{
		{
			name:    "nil",
			wantErr: true,
		},
		{
			name: "empty container",
			args: args{
				container: &containerv1.Container{},
			},
			wantErr: true,
		},
		{
			name: "empty container headers",
			args: args{
				container: &containerv1.Container{
					Headers: &containerv1.Header{},
				},
			},
			wantErr: true,
		},
		// ---------------------------------------------------------------------
		{
			name: "valid",
			args: args{
				container: &containerv1.Container{
					Headers: &containerv1.Header{},
					Raw:     []byte{0x01, 0x02, 0x03, 0x04},
				},
				peersPublicKey: []string{
					"v2.sk.AuSjVpMZben6n9fXiaDj8bMjSvhcZ9n7c82VOt7v9_UBzZJaMLamkQUFAVp_9frpAg",
					"v2.sk.A0V1xCxGNtVAE9EVhaKi-pIADhd1in8xV_FI5Y0oHSHLAkew9gDAqiALSd6VgvBCbQ",
				},
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			adapter := New()
			_, err := adapter.SealWithPSK(rand.Reader, tt.args.container, psk, tt.args.peersPublicKey...)
			if (err != nil) != tt.wantErr {
				t.Errorf("Seal() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
		})
	}
}

// -----------------------------------------------------------------------------

func Test_Seal_Unseal(t *testing.T) {
	adapter := New()

	pubKey, privKey, err := adapter.GenerateKey()
	assert.NoError(t, err)

	input := &containerv1.Container{
		Headers: &containerv1.Header{
			ContentEncoding: "gzip",
			ContentType:     "application/vnd.harp.v1.Bundle",
		},
		Raw: []byte{0x00, 0x00},
	}

	sealed, err := adapter.Seal(rand.Reader, input, pubKey)
	if err != nil {
		t.Fatalf("unable to seal container: %v", err)
	}

	unsealed, err := adapter.Unseal(sealed, memguard.NewBufferFromBytes([]byte(privKey)))
	if err != nil {
		t.Fatalf("unable to unseal container: %v", err)
	}

	if diff := cmp.Diff(unsealed, input, ignoreOpts...); diff != "" {
		t.Errorf("Seal/Unseal()\n-got/+want\ndiff %s", diff)
	}
}

func Test_Seal_Unseal_WithPSK(t *testing.T) {
	psk := memguard.NewBufferRandom(64)
	adapter := New()

	pubKey, privKey, err := adapter.GenerateKey()
	assert.NoError(t, err)

	input := &containerv1.Container{
		Headers: &containerv1.Header{
			ContentEncoding: "gzip",
			ContentType:     "application/vnd.harp.v1.Bundle",
		},
		Raw: []byte{0x00, 0x00},
	}

	sealed, err := adapter.SealWithPSK(rand.Reader, input, psk, pubKey)
	if err != nil {
		t.Fatalf("unable to seal container: %v", err)
	}

	unsealed, err := adapter.UnsealWithPSK(sealed, memguard.NewBufferFromBytes([]byte(privKey)), psk)
	if err != nil {
		t.Fatalf("unable to unseal container: %v", err)
	}

	if diff := cmp.Diff(unsealed, input, ignoreOpts...); diff != "" {
		t.Errorf("Seal/Unseal()\n-got/+want\ndiff %s", diff)
	}
}

func Fuzz_Seal(f *testing.F) {
	adapter := New()

	// Making sure the function never panics
	headersSeed, err := proto.Marshal(&containerv1.Header{})
	if err != nil {
		panic(err)
	}

	f.Add(headersSeed, []byte{0x00, 0x00}, "")
	f.Fuzz(func(t *testing.T, headersB, raw []byte, publicKey string) {
		var headers containerv1.Header

		// Prepare arguments
		if err := proto.Unmarshal(headersB, &headers); err != nil {
			return
		}

		input := containerv1.Container{
			Headers: &headers,
			Raw:     raw,
		}

		// Execute
		adapter.Seal(rand.Reader, &input, publicKey)
	})
}

// -----------------------------------------------------------------------------.
func benchmarkSeal(container *containerv1.Container, peersPublicKeys []string, b *testing.B) {
	adapter := New()
	for n := 0; n < b.N; n++ {
		_, err := adapter.Seal(rand.Reader, container, peersPublicKeys...)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func Benchmark_Seal(b *testing.B) {
	publicKey, _, err := New().GenerateKey()
	assert.NoError(b, err)

	input := &containerv1.Container{
		Headers: &containerv1.Header{
			ContentEncoding: "gzip",
			ContentType:     "application/vnd.harp.v1.Bundle",
		},
		Raw: make([]byte, 1024),
	}

	benchmarkSeal(input, []string{publicKey}, b)
}

type failReader struct{}

func (failReader) Read([]byte) (int, error) { return 0, errors.New("read failed") }

// validCompressedPubKey returns a well-formed compressed P-384 public key.
func validCompressedPubKey(t *testing.T) []byte {
	t.Helper()
	priv, err := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	assert.NoError(t, err)
	pub, err := crypto.CompressedPublicKey(&priv.PublicKey)
	assert.NoError(t, err)
	return pub
}

// validEncodedPubKey returns a well-formed, encoded X25519 public key.
func validEncodedPubKey(t *testing.T) string {
	t.Helper()
	return PublicKeyPrefix + base64.RawURLEncoding.EncodeToString(validCompressedPubKey(t))
}

func Test_publicKeys_Errors(t *testing.T) {
	a := &adapter{}

	t.Run("bad prefix", func(t *testing.T) {
		_, err := a.publicKeys("wrong-prefix-key")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unsuppored public key")
	})

	t.Run("bad base64", func(t *testing.T) {
		_, err := a.publicKeys(PublicKeyPrefix + "!!!not-base64!!!")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to decode public key")
	})

	t.Run("bad length", func(t *testing.T) {
		_, err := a.publicKeys(PublicKeyPrefix + base64.RawURLEncoding.EncodeToString([]byte("short")))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid public key length")
	})

	t.Run("invalid compressed point", func(t *testing.T) {
		_, err := a.publicKeys(PublicKeyPrefix + base64.RawURLEncoding.EncodeToString(make([]byte, publicKeySize)))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid public key")
	})
}

func Test_GenerateKey_Errors(t *testing.T) {
	a := &adapter{}

	t.Run("short master key", func(t *testing.T) {
		short := memguard.NewBufferFromBytes(make([]byte, 16))
		_, _, err := a.GenerateKey(seal.WithDeterministicKey(short, "target"))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "master key must be 32 bytes")
	})

	t.Run("failing random source", func(t *testing.T) {
		_, _, err := a.GenerateKey(seal.WithRandom(failReader{}))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to generate container key")
	})
}

func Test_seal_Errors(t *testing.T) {
	a := &adapter{}

	t.Run("failing rand", func(t *testing.T) {
		container := &containerv1.Container{Headers: &containerv1.Header{}}
		_, err := a.seal(failReader{}, container, nil, validEncodedPubKey(t))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to generate encryption key")
	})
}

func Test_unseal_Errors(t *testing.T) {
	a := &adapter{}
	identity := memguard.NewBufferFromBytes([]byte("some-identity"))
	validPub := validCompressedPubKey(t)

	t.Run("nil identity", func(t *testing.T) {
		container := &containerv1.Container{Headers: &containerv1.Header{}}
		_, err := a.unseal(container, nil, nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "without container key")
	})

	t.Run("content type mismatch", func(t *testing.T) {
		container := &containerv1.Container{Headers: &containerv1.Header{ContentType: "wrong"}}
		_, err := a.unseal(container, identity, nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to unseal container")
	})

	t.Run("invalid public size", func(t *testing.T) {
		container := &containerv1.Container{Headers: &containerv1.Header{
			ContentType:         containerSealedContentType,
			EncryptionPublicKey: []byte("short"),
		}}
		_, err := a.unseal(container, identity, nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid container public size")
	})

	t.Run("invalid compressed point", func(t *testing.T) {
		container := &containerv1.Container{Headers: &containerv1.Header{
			ContentType:         containerSealedContentType,
			EncryptionPublicKey: make([]byte, publicKeySize),
		}}
		_, err := a.unseal(container, identity, nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid container signing public key")
	})

	t.Run("invalid private key base64", func(t *testing.T) {
		container := &containerv1.Container{Headers: &containerv1.Header{
			ContentType:         containerSealedContentType,
			EncryptionPublicKey: validPub,
		}}
		badIdentity := memguard.NewBufferFromBytes([]byte(PrivateKeyPrefix + "!!!not-base64!!!"))
		_, err := a.unseal(container, badIdentity, nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to decode private key")
	})

	t.Run("invalid private key length", func(t *testing.T) {
		container := &containerv1.Container{Headers: &containerv1.Header{
			ContentType:         containerSealedContentType,
			EncryptionPublicKey: validPub,
		}}
		shortKey := memguard.NewBufferFromBytes(
			[]byte(PrivateKeyPrefix + base64.RawURLEncoding.EncodeToString([]byte("short"))))
		_, err := a.unseal(container, shortKey, nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid identity private key length")
	})

	t.Run("invalid identity private key", func(t *testing.T) {
		container := &containerv1.Container{Headers: &containerv1.Header{
			ContentType:         containerSealedContentType,
			EncryptionPublicKey: validPub,
		}}
		// 48 zero bytes decode but are not a valid raw P-384 scalar.
		zeroKey := memguard.NewBufferFromBytes(
			[]byte(PrivateKeyPrefix + base64.RawURLEncoding.EncodeToString(make([]byte, privateKeySize))))
		_, err := a.unseal(container, zeroKey, nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid identity private key")
	})
}
