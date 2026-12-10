// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package cubbyhole

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/golang/mock/gomock"
	vaultApi "github.com/hashicorp/vault/api"

	"zntr.io/harp/v2/pkg/vault/logical"
	"zntr.io/harp/v2/test/vaulttest"
)

// failingWriter always fails on Write.
type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

func Test_Cubbyhole_PutGet(t *testing.T) {
	srv := vaulttest.NewServer()
	defer srv.Close()

	svc, err := New(srv.Client(), "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	token, err := svc.Put(context.Background(), bytes.NewReader([]byte("hello")))
	if err != nil {
		t.Fatalf("Put: unexpected error: %v", err)
	}
	if token == "" {
		t.Fatal("expected a non-empty token")
	}

	var out bytes.Buffer
	if err := svc.Get(context.Background(), token, &out); err != nil {
		t.Fatalf("Get: unexpected error: %v", err)
	}
	if out.String() != "hello" {
		t.Fatalf("unexpected payload: %s", out.String())
	}
}

func Test_Cubbyhole_Get_WriteError(t *testing.T) {
	srv := vaulttest.NewServer()
	defer srv.Close()

	svc, err := New(srv.Client(), "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	token, err := svc.Put(context.Background(), bytes.NewReader([]byte("hello")))
	if err != nil {
		t.Fatalf("Put: unexpected error: %v", err)
	}

	if err := svc.Get(context.Background(), token, failingWriter{}); err == nil ||
		!strings.Contains(err.Error(), "unable to write result to the writer") {
		t.Fatalf("expected write error, got %v", err)
	}
}

func Test_Cubbyhole_Get_UnwrapError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	logicalMock := logical.NewMockLogical(ctrl)
	logicalMock.EXPECT().Unwrap("TOK").Return(nil, fmt.Errorf("boom"))

	svc := &service{logical: logicalMock, mountPath: "cubbyhole"}
	if err := svc.Get(context.Background(), "TOK", &bytes.Buffer{}); err == nil {
		t.Fatal("expected an error")
	}
}

func Test_Cubbyhole_Get_Base64Error(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	logicalMock := logical.NewMockLogical(ctrl)
	logicalMock.EXPECT().Unwrap("TOK").Return(&vaultApi.Secret{
		Data: map[string]any{"s": "not-base64!!!"},
	}, nil)

	svc := &service{logical: logicalMock, mountPath: "cubbyhole"}
	if err := svc.Get(context.Background(), "TOK", &bytes.Buffer{}); err == nil ||
		!strings.Contains(err.Error(), "invalid secret payload") {
		t.Fatalf("expected base64 error, got %v", err)
	}
}

func Test_addToCubbyhole(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		logicalMock := logical.NewMockLogical(ctrl)
		logicalMock.EXPECT().Write(gomock.Any(), gomock.Any()).Return(&vaultApi.Secret{}, nil)
		logicalMock.EXPECT().Read(gomock.Any()).Return(&vaultApi.Secret{
			WrapInfo: &vaultApi.SecretWrapInfo{Token: "TOK"},
		}, nil)

		token, err := addToCubbyhole(logicalMock, "cubbyhole", "secret")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if token != "TOK" {
			t.Fatalf("unexpected token: %s", token)
		}
	})

	t.Run("write error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		logicalMock := logical.NewMockLogical(ctrl)
		logicalMock.EXPECT().Write(gomock.Any(), gomock.Any()).Return(nil, fmt.Errorf("boom"))

		if _, err := addToCubbyhole(logicalMock, "cubbyhole", "secret"); err == nil ||
			!strings.Contains(err.Error(), "unable to write secret on vault") {
			t.Fatalf("expected write error, got %v", err)
		}
	})

	t.Run("read error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		logicalMock := logical.NewMockLogical(ctrl)
		logicalMock.EXPECT().Write(gomock.Any(), gomock.Any()).Return(&vaultApi.Secret{}, nil)
		logicalMock.EXPECT().Read(gomock.Any()).Return(nil, fmt.Errorf("boom"))

		if _, err := addToCubbyhole(logicalMock, "cubbyhole", "secret"); err == nil ||
			!strings.Contains(err.Error(), "unable to read the secret") {
			t.Fatalf("expected read error, got %v", err)
		}
	})
}

func Test_unWrap(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		logicalMock := logical.NewMockLogical(ctrl)
		logicalMock.EXPECT().Unwrap("TOK").Return(&vaultApi.Secret{
			Data: map[string]any{"s": "secret"},
		}, nil)

		got, err := unWrap(logicalMock, "TOK")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "secret" {
			t.Fatalf("unexpected secret: %s", got)
		}
	})

	t.Run("unwrap error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		logicalMock := logical.NewMockLogical(ctrl)
		logicalMock.EXPECT().Unwrap("TOK").Return(nil, fmt.Errorf("boom"))

		if _, err := unWrap(logicalMock, "TOK"); err == nil {
			t.Fatal("expected an error")
		}
	})

	t.Run("missing s attribute", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		logicalMock := logical.NewMockLogical(ctrl)
		logicalMock.EXPECT().Unwrap("TOK").Return(&vaultApi.Secret{
			Data: map[string]any{},
		}, nil)

		if _, err := unWrap(logicalMock, "TOK"); err == nil ||
			!strings.Contains(err.Error(), "not well formatted") {
			t.Fatalf("expected format error, got %v", err)
		}
	})

	t.Run("s not a string", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		logicalMock := logical.NewMockLogical(ctrl)
		logicalMock.EXPECT().Unwrap("TOK").Return(&vaultApi.Secret{
			Data: map[string]any{"s": 123},
		}, nil)

		if _, err := unWrap(logicalMock, "TOK"); err == nil ||
			!strings.Contains(err.Error(), "not a string") {
			t.Fatalf("expected type error, got %v", err)
		}
	})
}
