// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package paseto

import (
	"context"
	"reflect"
	"testing"

	"github.com/lestrrat-go/jwx/v4/jwk"
	"github.com/stretchr/testify/assert"
)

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

func Test_pasetoTransformer_To(t *testing.T) {
	type fields struct {
		key any
	}
	type args struct {
		ctx   context.Context
		input []byte
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		want    []byte
		wantErr bool
	}{
		{
			name:    "nil",
			wantErr: true,
		},
		{
			name: "nil key",
			fields: fields{
				key: nil,
			},
			wantErr: true,
		},
		{
			name: "invalid key",
			fields: fields{
				key: nil,
			},
			args: args{
				ctx:   context.Background(),
				input: []byte("test"),
			},
			wantErr: true,
		},
		{
			name: "public key",
			fields: fields{
				key: mustPublicKey(mustDecodeJWK(ed25519PrivateJWK)),
			},
			args: args{
				ctx:   context.Background(),
				input: []byte("test"),
			},
			wantErr: true,
		},
		// ---------------------------------------------------------------------
		{
			name: "valid - v4",
			fields: fields{
				key: mustRawKey(mustDecodeJWK(ed25519PrivateJWK)),
			},
			args: args{
				ctx:   context.Background(),
				input: []byte("test"),
			},
			wantErr: false,
			want:    []byte("v4.public.dGVzdAFYwDsZk_qaPetgB1JoOKeti0f87J2ZUWZlmE1d4TQgrbxYqhNYO7pf8H_5RtpILRUi6E1WJXchECtI1-9-Nwk"),
		},
		{
			name: "valid - v3",
			fields: fields{
				key: mustRawKey(mustDecodeJWK(p384PrivateJWK)),
			},
			args: args{
				ctx:   context.Background(),
				input: []byte("test"),
			},
			wantErr: false,
			want:    []byte("v3.public.dGVzdMaYCiv2p7mNiMmPpHSyZYTuzsGuudFfsjrZsN2j7FErediyHHqnTJdc4DrpDNpupfSc3Q0GreKbX4JNr_FrhV4UFaLEFw_Z3ZPcs_4I-pn3o9DwvlU9fmWqMd9m5QxFZw"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := &pasetoTransformer{
				key: tt.fields.key,
			}
			got, err := d.To(tt.args.ctx, tt.args.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("pasetoTransformer.To() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("pasetoTransformer.To() = %v, want %v", string(got), tt.want)
			}
		})
	}
}

func Test_pasetoTransformer_Roundtrip(t *testing.T) {
	testcases := []struct {
		name       string
		privateKey jwk.Key
	}{
		{
			name:       "ed25519",
			privateKey: mustDecodeJWK(ed25519PrivateJWK),
		},
		{
			name:       "p384",
			privateKey: mustDecodeJWK(p384PrivateJWK),
		},
	}
	for _, tt := range testcases {
		t.Run(tt.name, func(t *testing.T) {
			signer := &pasetoTransformer{
				key: mustRawKey(tt.privateKey),
			}

			verifier := &pasetoTransformer{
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
