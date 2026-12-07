// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT
package v3

import (
	"crypto/hpke"
	"crypto/mldsa"
	"crypto/rand"
	"io"
	"testing"

	"github.com/awnumar/memguard"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	fuzz "github.com/google/gofuzz"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	containerv1 "zntr.io/harp/v2/api/gen/go/harp/container/v1"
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
		id, errID := recipientIdentifier(peerPublicKey.Bytes())
		require.NoError(t, errID)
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

func Test_Seal_Fuzz(t *testing.T) {
	adapter := New()

	// Making sure the function never panics
	for range 500 {
		f := fuzz.New()

		// Prepare arguments
		var (
			publicKey string
		)
		input := containerv1.Container{
			Headers: &containerv1.Header{},
			Raw:     []byte{0x00, 0x00},
		}

		f.Fuzz(&input.Headers)
		f.Fuzz(&input.Raw)
		f.Fuzz(&publicKey)

		// Execute
		adapter.Seal(rand.Reader, &input, publicKey)
	}
}
