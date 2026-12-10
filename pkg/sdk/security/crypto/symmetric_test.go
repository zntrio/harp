// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package crypto

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestKey(t *testing.T) {
	tests := []struct {
		name    string
		args    string
		want    string
		wantErr bool
	}{
		{
			name:    "nil",
			args:    "",
			wantErr: true,
		},
		{
			name:    "invalid",
			args:    "foo",
			wantErr: true,
		},
		{
			name:    "aes-128",
			args:    "aes:128",
			wantErr: false,
		},
		{
			name:    "aes-256",
			args:    "aes:256",
			wantErr: false,
		},
		{
			name:    "secretbox",
			args:    "secretbox",
			wantErr: false,
		},
		{
			name:    "fernet",
			args:    "fernet",
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Key(tt.args)
			if (err != nil) != tt.wantErr {
				t.Errorf("Key() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
		})
	}
}

func Test_Key(t *testing.T) {
	for _, keyType := range []string{
		"aes:128", "aes:192", "aes:256",
		"aes:siv", "secretbox", "chacha20", "fernet",
	} {
		keyType := keyType
		t.Run(keyType, func(t *testing.T) {
			key, err := Key(keyType)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if key == "" {
				t.Fatal("expected a non-empty key")
			}
			// Every non-fernet key is base64-encoded.
			if keyType != "fernet" {
				if _, err := base64.StdEncoding.DecodeString(key); err != nil {
					t.Fatalf("key is not valid base64: %v", err)
				}
			}
		})
	}
}

func Test_Key_Invalid(t *testing.T) {
	if _, err := Key("not-a-keytype"); err == nil ||
		!strings.Contains(err.Error(), "invalid keytype") {
		t.Fatalf("expected invalid keytype error, got %v", err)
	}
}
