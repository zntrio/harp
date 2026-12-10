// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package v1

import (
	"crypto/rand"
	"encoding/base64"
	"testing"

	"github.com/awnumar/memguard"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/stretchr/testify/assert"
	"golang.org/x/crypto/nacl/box"
	"google.golang.org/protobuf/proto"
	containerv1 "zntr.io/harp/v2/api/gen/go/harp/container/v1"
	"zntr.io/harp/v2/pkg/container/seal"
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
		{
			name: "empty container with public keys",
			args: args{
				container: &containerv1.Container{
					Headers: &containerv1.Header{},
				},
				peersPublicKey: []string{
					"v1.sk.qKXPnUP6-2Bb_4nYnmxOXyCdN4IV3AR5HooB33N3g2E",
					"v1.sk.sYp90gC29yKfUUtr50pMR4Faf7c3d4-YX4xZsbwAs10",
				},
			},
			wantErr: false,
		},
		{
			name: "valid container with public keys",
			args: args{
				container: &containerv1.Container{
					Headers: &containerv1.Header{},
					Raw:     memguard.NewBufferRandom(1024).Bytes(),
				},
				peersPublicKey: []string{
					"v1.sk.qKXPnUP6-2Bb_4nYnmxOXyCdN4IV3AR5HooB33N3g2E",
					"v1.sk.sYp90gC29yKfUUtr50pMR4Faf7c3d4-YX4xZsbwAs10",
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
		{
			name: "empty container with public keys",
			args: args{
				container: &containerv1.Container{
					Headers: &containerv1.Header{},
				},
				peersPublicKey: []string{
					"v1.sk.qKXPnUP6-2Bb_4nYnmxOXyCdN4IV3AR5HooB33N3g2E",
					"v1.sk.sYp90gC29yKfUUtr50pMR4Faf7c3d4-YX4xZsbwAs10",
				},
			},
			wantErr: false,
		},
		{
			name: "valid container with public keys",
			args: args{
				container: &containerv1.Container{
					Headers: &containerv1.Header{},
					Raw:     memguard.NewBufferRandom(1024).Bytes(),
				},
				peersPublicKey: []string{
					"v1.sk.qKXPnUP6-2Bb_4nYnmxOXyCdN4IV3AR5HooB33N3g2E",
					"v1.sk.sYp90gC29yKfUUtr50pMR4Faf7c3d4-YX4xZsbwAs10",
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
				t.Errorf("SealWithPSK() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
		})
	}
}

// -----------------------------------------------------------------------------

func Test_Seal_Unseal(t *testing.T) {
	adapter := New()

	publicKey1, privateKey1, err := adapter.GenerateKey()
	assert.NoError(t, err)

	input := &containerv1.Container{
		Headers: &containerv1.Header{
			ContentEncoding: "gzip",
			ContentType:     "application/vnd.harp.v1.Bundle",
		},
		Raw: memguard.NewBufferRandom(1024).Bytes(),
	}

	sealed, err := adapter.Seal(rand.Reader, input, publicKey1)
	if err != nil {
		t.Fatalf("unable to seal container: %v", err)
	}

	unsealed, err := adapter.Unseal(sealed, memguard.NewBufferFromBytes([]byte(privateKey1)))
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

	publicKey1, privateKey1, err := adapter.GenerateKey()
	assert.NoError(t, err)

	input := &containerv1.Container{
		Headers: &containerv1.Header{
			ContentEncoding: "gzip",
			ContentType:     "application/vnd.harp.v1.Bundle",
		},
		Raw: memguard.NewBufferRandom(1024).Bytes(),
	}

	sealed, err := adapter.SealWithPSK(rand.Reader, input, psk, publicKey1)
	if err != nil {
		t.Fatalf("unable to seal container: %v", err)
	}

	unsealed, err := adapter.UnsealWithPSK(sealed, memguard.NewBufferFromBytes([]byte(privateKey1)), psk)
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

func Fuzz_UnSeal(f *testing.F) {
	// Memguard buffer is excluded from fuzz for random race condition error
	// investigation will be done in a separated thread.
	identity := memguard.NewBufferRandom(32)

	adapter := New()

	// Making sure the function never panics
	headersSeed, err := proto.Marshal(&containerv1.Header{})
	if err != nil {
		panic(err)
	}

	f.Add(headersSeed, []byte{0x00, 0x00})
	f.Fuzz(func(t *testing.T, headersB, raw []byte) {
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
		adapter.Unseal(&input, identity)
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

func validEncodedPubKey(t *testing.T) string {
	t.Helper()
	pk, _, err := box.GenerateKey(rand.Reader)
	assert.NoError(t, err)
	return PublicKeyPrefix + base64.RawURLEncoding.EncodeToString(pk[:])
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
		assert.Contains(t, err.Error(), "unable to generate payload key")
	})

	t.Run("invalid psk", func(t *testing.T) {
		container := &containerv1.Container{Headers: &containerv1.Header{}}
		psk := memguard.NewBufferFromBytes(make([]byte, 65))
		_, err := a.SealWithPSK(rand.Reader, container, psk, validEncodedPubKey(t))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to stretch preshared key")
	})
}

func Test_unseal_Errors(t *testing.T) {
	a := &adapter{}
	identity := memguard.NewBufferFromBytes([]byte("some-identity"))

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

	t.Run("invalid private key base64", func(t *testing.T) {
		container := &containerv1.Container{Headers: &containerv1.Header{
			ContentType:         containerSealedContentType,
			EncryptionPublicKey: make([]byte, publicKeySize),
		}}
		badIdentity := memguard.NewBufferFromBytes([]byte(PrivateKeyPrefix + "!!!not-base64!!!"))
		_, err := a.unseal(container, badIdentity, nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to decode private key")
	})

	t.Run("invalid private key length", func(t *testing.T) {
		container := &containerv1.Container{Headers: &containerv1.Header{
			ContentType:         containerSealedContentType,
			EncryptionPublicKey: make([]byte, publicKeySize),
		}}
		shortKey := memguard.NewBufferFromBytes(
			[]byte(PrivateKeyPrefix + base64.RawURLEncoding.EncodeToString([]byte("short"))))
		_, err := a.unseal(container, shortKey, nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid identity private key length")
	})
}
