// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package jwe

import (
	"context"
	"encoding/base64"
	"reflect"
	"testing"

	"github.com/lestrrat-go/jwx/v4/jwa"
	"github.com/stretchr/testify/assert"
)

func mustDecodeBase64(in string) []byte {
	out, err := base64.URLEncoding.DecodeString(in)
	if err != nil {
		panic(err)
	}

	return out
}

func Test_jweTransformer_To(t *testing.T) {
	type fields struct {
		key               []byte
		keyAlgorithm      jwa.KeyEncryptionAlgorithm
		contentEncryption jwa.ContentEncryptionAlgorithm
	}
	type args struct {
		in0   context.Context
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
			name: "a128kw",
			fields: fields{
				key:               []byte("deterministic-key-for-test-00001"),
				keyAlgorithm:      jwa.A128KW(),
				contentEncryption: jwa.A128GCM(),
			},
			args: args{
				input: []byte("cleartext message"),
			},
			wantErr: false,
		},
		{
			name: "a192kw",
			fields: fields{
				key:               []byte("deterministic-key-for-test-00001"),
				keyAlgorithm:      jwa.A192KW(),
				contentEncryption: jwa.A128GCM(),
			},
			args: args{
				input: []byte("cleartext message"),
			},
			wantErr: false,
		},
		{
			name: "a256kw",
			fields: fields{
				key:               []byte("deterministic-key-for-test-00001"),
				keyAlgorithm:      jwa.A256KW(),
				contentEncryption: jwa.A256GCM(),
			},
			args: args{
				input: []byte("cleartext message"),
			},
			wantErr: false,
		},
		{
			name: "pbes2-hs256-a128kw",
			fields: fields{
				key:               []byte("deterministic-key-for-test-0001"),
				keyAlgorithm:      jwa.PBES2_HS256_A128KW(),
				contentEncryption: jwa.A128GCM(),
			},
			args: args{
				input: []byte("cleartext message"),
			},
			wantErr: false,
		},
		{
			name: "pbes2-hs384-a192kw",
			fields: fields{
				key:               []byte("deterministic-key-for-test-0001"),
				keyAlgorithm:      jwa.PBES2_HS384_A192KW(),
				contentEncryption: jwa.A192GCM(),
			},
			args: args{
				input: []byte("cleartext message"),
			},
			wantErr: false,
		},
		{
			name: "pbes2-hs512-a256kw",
			fields: fields{
				key:               []byte("deterministic-key-for-test-0001"),
				keyAlgorithm:      jwa.PBES2_HS512_A256KW(),
				contentEncryption: jwa.A256GCM(),
			},
			args: args{
				input: []byte("cleartext message"),
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := &jweTransformer{
				key:               tt.fields.key,
				keyAlgorithm:      tt.fields.keyAlgorithm,
				contentEncryption: tt.fields.contentEncryption,
			}
			_, err := d.To(tt.args.in0, tt.args.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("jweTransformer.To() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
		})
	}
}

func Test_jweTransformer_From(t *testing.T) {
	type fields struct {
		key               []byte
		keyAlgorithm      jwa.KeyEncryptionAlgorithm
		contentEncryption jwa.ContentEncryptionAlgorithm
	}
	type args struct {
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
			name: "empty",
			fields: fields{
				key: []byte(""),
			},
			args: args{
				input: []byte{},
			},
			wantErr: true,
		},
		// ---------------------------------------------------------------------
		{
			name: "valid",
			fields: fields{
				key:               mustDecodeBase64("abSOB6OHnFK1CHIm60OXsA=="),
				keyAlgorithm:      jwa.A128KW(),
				contentEncryption: jwa.A128GCM(),
			},
			args: args{
				input: []byte("eyJhbGciOiJBMTI4S1ciLCJlbmMiOiJBMTI4R0NNIn0.22-PjbJqsJ6TFVLhPwYJG3a0HZq0cAcf.zWKWg_GfycXIrVa9.6XvjKMvr2CjG.pcMO_ou5QqTa6u6PzDWFIg"),
			},
			wantErr: false,
			want:    []byte("cleartext"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := &jweTransformer{
				key:               tt.fields.key,
				keyAlgorithm:      tt.fields.keyAlgorithm,
				contentEncryption: tt.fields.contentEncryption,
			}
			got, err := d.From(context.Background(), tt.args.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("jweTransformer.From() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("jweTransformer.From() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_jweTransformer_Roundtrip(t *testing.T) {
	testcases := []struct {
		name              string
		key               []byte
		keyAlgorithm      jwa.KeyEncryptionAlgorithm
		contentEncryption jwa.ContentEncryptionAlgorithm
	}{
		{
			name:              "a128kw",
			key:               []byte("deterministickey"),
			keyAlgorithm:      jwa.A128KW(),
			contentEncryption: jwa.A128GCM(),
		},
		{
			name:              "pbes2-hs256-a128kw",
			key:               []byte("deterministic-key-for-test-0001"),
			keyAlgorithm:      jwa.PBES2_HS256_A128KW(),
			contentEncryption: jwa.A128GCM(),
		},
	}
	for _, tt := range testcases {
		t.Run(tt.name, func(t *testing.T) {
			d := &jweTransformer{
				key:               tt.key,
				keyAlgorithm:      tt.keyAlgorithm,
				contentEncryption: tt.contentEncryption,
			}
			encrypted, err := d.To(context.Background(), []byte("cleartext message"))
			assert.NoError(t, err)
			got, err := d.From(context.Background(), encrypted)
			assert.NoError(t, err)
			assert.Equal(t, []byte("cleartext message"), got)
		})
	}
}
