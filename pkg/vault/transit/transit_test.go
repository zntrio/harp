// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package transit

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/golang/mock/gomock"
	vaultApi "github.com/hashicorp/vault/api"

	"zntr.io/harp/v2/pkg/vault/logical"
	"zntr.io/harp/v2/test/vaulttest"
)

func Test_New(t *testing.T) {
	srv := vaulttest.NewServer()
	defer srv.Close()

	svc, err := New(srv.Client(), "transit", "key1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if svc == nil {
		t.Fatal("expected a service")
	}
}

func Test_Encrypt(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		logicalMock := logical.NewMockLogical(ctrl)
		logicalMock.EXPECT().Write(gomock.Any(), gomock.Any()).Return(&vaultApi.Secret{
			Data: map[string]any{"ciphertext": "CT"},
		}, nil)

		svc := &service{logical: logicalMock, mountPath: "transit", keyName: "key1"}
		ct, err := svc.Encrypt(context.Background(), []byte("hello"))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if string(ct) != "CT" {
			t.Fatalf("unexpected ciphertext: %s", ct)
		}
	})

	t.Run("write error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		logicalMock := logical.NewMockLogical(ctrl)
		logicalMock.EXPECT().Write(gomock.Any(), gomock.Any()).Return(nil, fmt.Errorf("boom"))

		svc := &service{logical: logicalMock, mountPath: "transit", keyName: "key1"}
		if _, err := svc.Encrypt(context.Background(), []byte("hello")); err == nil ||
			!strings.Contains(err.Error(), "unable to encrypt") {
			t.Fatalf("expected write error, got %v", err)
		}
	})

	t.Run("unwrap error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		logicalMock := logical.NewMockLogical(ctrl)
		logicalMock.EXPECT().Write(gomock.Any(), gomock.Any()).Return(&vaultApi.Secret{
			WrapInfo: &vaultApi.SecretWrapInfo{Token: "WRAP"},
		}, nil)
		logicalMock.EXPECT().Unwrap("WRAP").Return(nil, fmt.Errorf("boom"))

		svc := &service{logical: logicalMock, mountPath: "transit", keyName: "key1"}
		if _, err := svc.Encrypt(context.Background(), []byte("hello")); err == nil ||
			!strings.Contains(err.Error(), "unable to unwrap") {
			t.Fatalf("expected unwrap error, got %v", err)
		}
	})

	t.Run("could not encrypt", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		logicalMock := logical.NewMockLogical(ctrl)
		logicalMock.EXPECT().Write(gomock.Any(), gomock.Any()).Return(&vaultApi.Secret{
			Data: map[string]any{},
		}, nil)

		svc := &service{logical: logicalMock, mountPath: "transit", keyName: "key1"}
		if _, err := svc.Encrypt(context.Background(), []byte("hello")); err == nil ||
			!strings.Contains(err.Error(), "could not encrypt") {
			t.Fatalf("expected could-not-encrypt error, got %v", err)
		}
	})
}

func Test_Decrypt(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		logicalMock := logical.NewMockLogical(ctrl)
		// base64("hello")
		logicalMock.EXPECT().Write(gomock.Any(), gomock.Any()).Return(&vaultApi.Secret{
			Data: map[string]any{"plaintext": "aGVsbG8="},
		}, nil)

		svc := &service{logical: logicalMock, mountPath: "transit", keyName: "key1"}
		pt, err := svc.Decrypt(context.Background(), []byte("CT"))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if string(pt) != "hello" {
			t.Fatalf("unexpected plaintext: %s", pt)
		}
	})

	t.Run("write error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		logicalMock := logical.NewMockLogical(ctrl)
		logicalMock.EXPECT().Write(gomock.Any(), gomock.Any()).Return(nil, fmt.Errorf("boom"))

		svc := &service{logical: logicalMock, mountPath: "transit", keyName: "key1"}
		if _, err := svc.Decrypt(context.Background(), []byte("CT")); err == nil ||
			!strings.Contains(err.Error(), "unable to decrypt") {
			t.Fatalf("expected write error, got %v", err)
		}
	})

	t.Run("unwrap error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		logicalMock := logical.NewMockLogical(ctrl)
		logicalMock.EXPECT().Write(gomock.Any(), gomock.Any()).Return(&vaultApi.Secret{
			WrapInfo: &vaultApi.SecretWrapInfo{Token: "WRAP"},
		}, nil)
		logicalMock.EXPECT().Unwrap("WRAP").Return(nil, fmt.Errorf("boom"))

		svc := &service{logical: logicalMock, mountPath: "transit", keyName: "key1"}
		if _, err := svc.Decrypt(context.Background(), []byte("CT")); err == nil ||
			!strings.Contains(err.Error(), "unable to unwrap") {
			t.Fatalf("expected unwrap error, got %v", err)
		}
	})

	t.Run("could not decrypt", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		logicalMock := logical.NewMockLogical(ctrl)
		logicalMock.EXPECT().Write(gomock.Any(), gomock.Any()).Return(&vaultApi.Secret{
			Data: map[string]any{},
		}, nil)

		svc := &service{logical: logicalMock, mountPath: "transit", keyName: "key1"}
		if _, err := svc.Decrypt(context.Background(), []byte("CT")); err == nil ||
			!strings.Contains(err.Error(), "could not decrypt") {
			t.Fatalf("expected could-not-decrypt error, got %v", err)
		}
	})

	t.Run("base64 error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		logicalMock := logical.NewMockLogical(ctrl)
		logicalMock.EXPECT().Write(gomock.Any(), gomock.Any()).Return(&vaultApi.Secret{
			Data: map[string]any{"plaintext": "not-base64!!!"},
		}, nil)

		svc := &service{logical: logicalMock, mountPath: "transit", keyName: "key1"}
		if _, err := svc.Decrypt(context.Background(), []byte("CT")); err == nil ||
			!strings.Contains(err.Error(), "unable to decode secret") {
			t.Fatalf("expected base64 error, got %v", err)
		}
	})
}
