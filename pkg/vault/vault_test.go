// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package vault

import (
	"context"
	"strings"
	"testing"

	"zntr.io/harp/v2/test/vaulttest"
)

func Test_CheckAuthentication(t *testing.T) {
	srv := vaulttest.NewServer()
	defer srv.Close()

	t.Run("happy", func(t *testing.T) {
		client := srv.Client()
		policies, err := CheckAuthentication(context.Background(), client)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(policies) != 1 || policies[0] != "default" {
			t.Fatalf("unexpected policies: %v", policies)
		}
	})

	t.Run("error", func(t *testing.T) {
		// A client bound to a server that is then closed.
		closed := vaulttest.NewServer()
		client := closed.Client()
		closed.Close()
		if _, err := CheckAuthentication(context.Background(), client); err == nil ||
			!strings.Contains(err.Error(), "error connecting to vault") {
			t.Fatalf("expected connection error, got %v", err)
		}
	})
}

func Test_FromVaultClient(t *testing.T) {
	srv := vaulttest.NewServer()
	defer srv.Close()
	// Register the "application" mount so the KV preflight succeeds.
	srv.PutSecret("application/secret/foo", map[string]any{"key": "value"})

	client := srv.Client()
	factory, err := FromVaultClient(client)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if factory == nil {
		t.Fatal("expected a factory")
	}
	if _, err := factory.KV("application"); err != nil {
		t.Fatalf("KV: unexpected error: %v", err)
	}
	if _, err := factory.Transit("transit", "key1"); err != nil {
		t.Fatalf("Transit: unexpected error: %v", err)
	}
	if _, err := factory.Cubbyhole(""); err != nil {
		t.Fatalf("Cubbyhole: unexpected error: %v", err)
	}
}

func Test_DefaultClient(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		srv := vaulttest.NewServer()
		defer srv.Close()
		t.Setenv("VAULT_ADDR", srv.URL())
		t.Setenv("VAULT_TOKEN", vaulttest.Token)

		factory, err := DefaultClient()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if factory == nil {
			t.Fatal("expected a factory")
		}
	})

	t.Run("error", func(t *testing.T) {
		t.Setenv("VAULT_ADDR", "ht%tp://invalid")
		if _, err := DefaultClient(); err == nil ||
			!strings.Contains(err.Error(), "unable to initialize vault client") {
			t.Fatalf("expected client init error, got %v", err)
		}
	})
}

func Test_TransformerKey(t *testing.T) {
	got := TransformerKey("transit", "/key1", AESGCM)
	if got != "vault:transit/key1:aesgcm" {
		t.Fatalf("TransformerKey = %q, want %q", got, "vault:transit/key1:aesgcm")
	}
}

func Test_FromKey(t *testing.T) {
	t.Run("invalid part count", func(t *testing.T) {
		if _, err := FromKey("vault:nocolon"); err == nil ||
			!strings.Contains(err.Error(), "key format error") {
			t.Fatalf("expected format error, got %v", err)
		}
	})

	t.Run("valid", func(t *testing.T) {
		srv := vaulttest.NewServer()
		defer srv.Close()
		t.Setenv("VAULT_ADDR", srv.URL())
		t.Setenv("VAULT_TOKEN", vaulttest.Token)
		if _, err := FromKey("vault:transit/key1:aesgcm"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})
}

func Test_Transformer(t *testing.T) {
	srv := vaulttest.NewServer()
	defer srv.Close()
	t.Setenv("VAULT_ADDR", srv.URL())
	t.Setenv("VAULT_TOKEN", vaulttest.Token)

	for _, enc := range []DataEncryption{AESGCM, Chacha20Poly1305, Secretbox} {
		enc := enc
		t.Run(string(enc), func(t *testing.T) {
			if _, err := Transformer("transit", "key1", enc); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}

	t.Run("unsupported", func(t *testing.T) {
		if _, err := Transformer("transit", "key1", "badenc"); err == nil ||
			!strings.Contains(err.Error(), "unsupported data encryption") {
			t.Fatalf("expected unsupported error, got %v", err)
		}
	})

	t.Run("client error", func(t *testing.T) {
		t.Setenv("VAULT_ADDR", "ht%tp://invalid")
		if _, err := Transformer("transit", "key1", AESGCM); err == nil ||
			!strings.Contains(err.Error(), "unable to initialize vault client") {
			t.Fatalf("expected client init error, got %v", err)
		}
	})
}
