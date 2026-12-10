// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package v3

import (
	"crypto/hpke"
	"crypto/mldsa"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
	"testing"

	"github.com/awnumar/memguard"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
	adapter := New()

	// Generate a peer sealing key in-test: the 1665-byte v3 public key is
	// too large to pin as a literal.
	peerPublicKey, _, err := adapter.GenerateKey()
	require.NoError(t, err)

	type args struct {
		container      *containerv1.Container
		peersPublicKey []string
	}
	tests := []struct {
		name    string
		args    args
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
				peersPublicKey: []string{peerPublicKey},
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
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
	adapter := New()

	peerPublicKey, _, err := adapter.GenerateKey()
	require.NoError(t, err)

	type args struct {
		container      *containerv1.Container
		peersPublicKey []string
	}
	tests := []struct {
		name    string
		args    args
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
				peersPublicKey: []string{peerPublicKey},
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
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

func Test_Seal_Unseal_WrongIdentity(t *testing.T) {
	adapter := New()

	pubKey, _, err := adapter.GenerateKey()
	assert.NoError(t, err)
	_, otherPrivKey, err := adapter.GenerateKey()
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

	_, err = adapter.Unseal(sealed, memguard.NewBufferFromBytes([]byte(otherPrivKey)))
	assert.Error(t, err)
}

func Test_Seal_Unseal_WithoutPSK(t *testing.T) {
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

	_, err = adapter.UnsealWithPSK(sealed, memguard.NewBufferFromBytes([]byte(privKey)), nil)
	assert.Error(t, err)
}

// Test_Seal_Unseal_InvalidSignature builds a sealed container whose AEAD
// envelope is valid but whose inner signature was produced by a different
// ephemeral key than the one sealed into the container box. Unseal must reject
// it at the signature check.
func Test_Seal_Unseal_InvalidSignature(t *testing.T) {
	a := &adapter{}

	pubKey, privKey, err := a.GenerateKey()
	require.NoError(t, err)

	input := &containerv1.Container{
		Headers: &containerv1.Header{
			ContentEncoding: "gzip",
			ContentType:     "application/vnd.harp.v1.Bundle",
		},
		Raw: []byte{0x00, 0x00},
	}

	// Replicate the seal flow with the internal helpers.
	var payloadKey [payloadKeySize]byte
	_, err = io.ReadFull(rand.Reader, payloadKey[:])
	require.NoError(t, err)

	// The signing public key sealed into the container box belongs to sigPriv.
	sigPriv, err := mldsa.GenerateKey(mldsaParams)
	require.NoError(t, err)
	encryptedPubSig, err := encrypt(rand.Reader, sigPriv.PublicKey().Bytes(), &payloadKey)
	require.NoError(t, err)

	// Sign with a different ephemeral key than the one in the container box.
	wrongPriv, err := mldsa.GenerateKey(mldsaParams)
	require.NoError(t, err)

	containerHeaders := &containerv1.Header{
		ContentType:  containerSealedContentType,
		ContainerBox: encryptedPubSig,
		Recipients:   []*containerv1.Recipient{},
		SealVersion:  SealVersion,
	}

	peersPublicKey, err := a.publicKeys(pubKey)
	require.NoError(t, err)
	info := sealInfo(nil)
	for _, peerPublicKey := range peersPublicKey {
		encCt, errSeal := hpke.Seal(peerPublicKey, hpkeKDF, hpkeAEAD, info, payloadKey[:])
		require.NoError(t, errSeal)
		id := recipientIdentifier(peerPublicKey.Bytes())
		containerHeaders.Recipients = append(containerHeaders.Recipients, &containerv1.Recipient{
			Identifier: id,
			Key:        encCt,
		})
	}

	content, containerSig, err := signContainer(wrongPriv, containerHeaders, input)
	require.NoError(t, err)

	encryptedPayload, err := encrypt(rand.Reader, append(containerSig, content...), &payloadKey)
	require.NoError(t, err)

	sealed := &containerv1.Container{
		Headers: containerHeaders,
		Raw:     encryptedPayload,
	}

	// Unseal must fail: the signature does not verify against the box key.
	_, err = a.Unseal(sealed, memguard.NewBufferFromBytes([]byte(privKey)))
	assert.Error(t, err)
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

type failReader struct{}

func (failReader) Read([]byte) (int, error) { return 0, errors.New("read failed") }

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

func Test_publicKeys_Errors(t *testing.T) {
	a := &adapter{}

	t.Run("bad prefix", func(t *testing.T) {
		_, err := a.publicKeys("wrong-prefix-key")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unsupported public key")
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

	t.Run("invalid hpke key", func(t *testing.T) {
		_, err := a.publicKeys(PublicKeyPrefix + base64.RawURLEncoding.EncodeToString(make([]byte, hpkePublicKeySize)))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid public key")
	})
}

func Test_encrypt_Errors(t *testing.T) {
	t.Run("rand error", func(t *testing.T) {
		_, err := encrypt(failReader{}, []byte("payload"), &[payloadKeySize]byte{})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to generate random encryption nonce")
	})

	t.Run("value too large", func(t *testing.T) {
		huge := make([]byte, messageLimit+1)
		_, err := encrypt(failReader{}, huge, &[payloadKeySize]byte{})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "value too large")
	})
}

func Test_decrypt_Errors(t *testing.T) {
	t.Run("too short", func(t *testing.T) {
		_, err := decrypt([]byte("short"), &[payloadKeySize]byte{})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "ciphered text too short")
	})

	t.Run("invalid content", func(t *testing.T) {
		// A well-sized but garbage envelope fails GCM authentication.
		ciphertext := make([]byte, nonceSize+tagSize+4)
		_, err := decrypt(ciphertext, &[payloadKeySize]byte{})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid ciphered content")
	})
}

func Test_computeHeaderHash_Nil(t *testing.T) {
	_, err := computeHeaderHash(nil)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "nil headers")
}

func Test_seal_RandError(t *testing.T) {
	a := &adapter{}
	pubKey, _, err := a.GenerateKey()
	assert.NoError(t, err)

	container := &containerv1.Container{Headers: &containerv1.Header{}}
	_, err = a.seal(failReader{}, container, nil, pubKey)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unable to generate payload key")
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

	t.Run("invalid private key base64", func(t *testing.T) {
		container := &containerv1.Container{Headers: &containerv1.Header{
			ContentType: containerSealedContentType,
		}}
		badIdentity := memguard.NewBufferFromBytes([]byte(PrivateKeyPrefix + "!!!not-base64!!!"))
		_, err := a.unseal(container, badIdentity, nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to decode private key")
	})

	t.Run("invalid private key length", func(t *testing.T) {
		container := &containerv1.Container{Headers: &containerv1.Header{
			ContentType: containerSealedContentType,
		}}
		shortKey := memguard.NewBufferFromBytes(
			[]byte(PrivateKeyPrefix + base64.RawURLEncoding.EncodeToString([]byte("short"))))
		_, err := a.unseal(container, shortKey, nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid identity private key length")
	})
}
