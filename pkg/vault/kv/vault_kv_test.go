// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package kv

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/hashicorp/go-cleanhttp"
	vaultApi "github.com/hashicorp/vault/api"

	"zntr.io/harp/v2/pkg/vault/logical"
)

func newTestClient(t *testing.T, handler http.HandlerFunc) *vaultApi.Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	client, err := vaultApi.NewClient(&vaultApi.Config{
		Address:    server.URL,
		Timeout:    time.Second * 1,
		MaxRetries: 1,
		HttpClient: &http.Client{Transport: cleanhttp.DefaultTransport(), Timeout: time.Second * 2},
	})
	if err != nil {
		t.Fatalf("unable to create client: %v", err)
	}
	return client
}

func Test_KVV1_ReadVersion(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	logicalMock := logical.NewMockLogical(ctrl)
	logicalMock.EXPECT().Read("application/foo").Return(&vaultApi.Secret{
		Data: map[string]any{"key": "value"},
	}, nil)

	underTest := V1(logicalMock, "secrets")
	data, _, err := underTest.ReadVersion(context.Background(), "application/foo", 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if data["key"] != "value" {
		t.Fatalf("unexpected data: %v", data)
	}
}

func Test_KVV2_ReadVersion(t *testing.T) {
	t.Run("version zero uses Read", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		logicalMock := logical.NewMockLogical(ctrl)
		logicalMock.EXPECT().Read("secrets/data/application/foo").Return(&vaultApi.Secret{
			Data: map[string]any{
				"data":     map[string]any{"key": "value"},
				"metadata": map[string]any{},
			},
		}, nil)

		underTest := V2(logicalMock, "secrets/", false)
		data, _, err := underTest.ReadVersion(context.Background(), "application/foo", 0)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if data["key"] != "value" {
			t.Fatalf("unexpected data: %v", data)
		}
	})

	t.Run("version positive uses ReadWithData", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		logicalMock := logical.NewMockLogical(ctrl)
		logicalMock.EXPECT().
			ReadWithData("secrets/data/application/foo", map[string][]string{"version": {"2"}}).
			Return(&vaultApi.Secret{
				Data: map[string]any{
					"data":     map[string]any{"key": "value"},
					"metadata": map[string]any{},
				},
			}, nil)

		underTest := V2(logicalMock, "secrets/", false)
		if _, _, err := underTest.ReadVersion(context.Background(), "application/foo", 2); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("query error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		logicalMock := logical.NewMockLogical(ctrl)
		logicalMock.EXPECT().Read(gomock.Any()).Return(nil, fmt.Errorf("foo"))

		underTest := V2(logicalMock, "secrets/", false)
		if _, _, err := underTest.ReadVersion(context.Background(), "application/foo", 0); err == nil {
			t.Fatal("expected an error")
		}
	})

	t.Run("custom metadata enabled", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		logicalMock := logical.NewMockLogical(ctrl)
		logicalMock.EXPECT().Read("secrets/data/application/foo").Return(&vaultApi.Secret{
			Data: map[string]any{
				"data":     map[string]any{"key": "value"},
				"metadata": map[string]any{},
			},
		}, nil)
		logicalMock.EXPECT().Read("secrets/metadata/application/foo").Return(&vaultApi.Secret{
			Data: map[string]any{
				"custom_metadata": map[string]any{"owner": "team"},
			},
		}, nil)

		underTest := V2(logicalMock, "secrets/", true)
		_, meta, err := underTest.ReadVersion(context.Background(), "application/foo", 0)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if _, ok := meta["custom_metadata"]; !ok {
			t.Fatalf("expected custom_metadata in meta: %v", meta)
		}
	})
}

func Test_Builder_Options(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/sys/internal/ui/mounts/application" {
			w.WriteHeader(200)
			fmt.Fprintf(w, `{"data":{"type":"kv", "path":"application/", "options":{"version": "2"}}}`)
			return
		}
		w.WriteHeader(400)
	})

	svc, err := New(client, "application", WithVaultMetatadata(true), WithContext(context.Background()))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if svc == nil {
		t.Fatal("expected a service")
	}
}

func Test_SecretGetter_NewError(t *testing.T) {
	// A preflight response whose version is not a string makes New fail.
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		fmt.Fprintf(w, `{"data":{"path":"application/", "options":{"version": 123}}}`)
	})

	getter := SecretGetter(context.Background(), client)
	if _, err := getter("application/foo"); err == nil ||
		!strings.Contains(err.Error(), "unable to prepare vault reader") {
		t.Fatalf("expected reader-prep error, got %v", err)
	}
}

func Test_isKVv2_Branches(t *testing.T) {
	tests := []struct {
		name          string
		preflightCode int
		preflightResp string
		wantV2        bool
		wantErr       bool
	}{
		{name: "404 defaults to v1", preflightCode: 404, preflightResp: `{}`, wantV2: false},
		{name: "version 2", preflightCode: 200, preflightResp: `{"data":{"path":"application/", "options":{"version": "2"}}}`, wantV2: true},
		{name: "version 1", preflightCode: 200, preflightResp: `{"data":{"path":"application/", "options":{"version": "1"}}}`, wantV2: false},
		{name: "version empty", preflightCode: 200, preflightResp: `{"data":{"path":"application/", "options":{"version": ""}}}`, wantV2: false},
		{name: "options missing", preflightCode: 200, preflightResp: `{"data":{"path":"application/"}}`, wantV2: false},
		{name: "options nil", preflightCode: 200, preflightResp: `{"data":{"path":"application/", "options":null}}`, wantV2: false},
		{name: "options not a map", preflightCode: 200, preflightResp: `{"data":{"path":"application/", "options":"notamap"}}`, wantV2: false},
		{name: "version missing in options", preflightCode: 200, preflightResp: `{"data":{"path":"application/", "options":{}}}`, wantV2: false},
		{name: "version nil in options", preflightCode: 200, preflightResp: `{"data":{"path":"application/", "options":{"version":null}}}`, wantV2: false},
		{name: "version not a string", preflightCode: 200, preflightResp: `{"data":{"path":"application/", "options":{"version": 123}}}`, wantErr: true},
		{name: "path not a string", preflightCode: 200, preflightResp: `{"data":{"path":123, "options":{"version": "2"}}}`, wantErr: true},
		{name: "malformed json", preflightCode: 200, preflightResp: `not json`, wantErr: true},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.preflightCode)
				fmt.Fprint(w, tt.preflightResp)
			})
			_, isV2, err := isKVv2(context.Background(), "application", client)
			if (err != nil) != tt.wantErr {
				t.Fatalf("isKVv2 error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && isV2 != tt.wantV2 {
				t.Fatalf("isV2 = %v, want %v", isV2, tt.wantV2)
			}
		})
	}
}
