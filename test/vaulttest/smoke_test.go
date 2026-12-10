package vaulttest_test

import (
	"bytes"
	"context"
	"testing"

	"zntr.io/harp/v2/pkg/vault"
	"zntr.io/harp/v2/pkg/vault/cubbyhole"
	"zntr.io/harp/v2/pkg/vault/kv"
	"zntr.io/harp/v2/pkg/vault/transit"
	"zntr.io/harp/v2/test/vaulttest"
)

func TestSmoke(t *testing.T) {
	srv := vaulttest.NewServer()
	defer srv.Close()

	srv.PutSecret("application/secret/foo", map[string]any{"key": "value"})
	srv.PutSecret("application/secret/bar", map[string]any{"k2": int64(2)})

	client := srv.Client()

	// CheckAuthentication
	policies, err := vault.CheckAuthentication(context.Background(), client)
	if err != nil || len(policies) != 1 || policies[0] != "default" {
		t.Fatalf("CheckAuthentication: policies=%v err=%v", policies, err)
	}

	// KV v2 (default mount version)
	svc, err := kv.New(client, "application")
	if err != nil {
		t.Fatal(err)
	}
	keys, err := svc.List(context.Background(), "application/secret")
	if err != nil || len(keys) != 2 {
		t.Fatalf("List: keys=%v err=%v", keys, err)
	}
	data, meta, err := svc.Read(context.Background(), "application/secret/foo")
	if err != nil || data["key"] != "value" || meta == nil {
		t.Fatalf("Read: data=%v meta=%v err=%v", data, meta, err)
	}
	if err := svc.Write(context.Background(), "application/secret/baz", kv.SecretData{"a": "b"}); err != nil {
		t.Fatal(err)
	}
	if got, ok := srv.Secret("application/secret/baz"); !ok || got["a"] != "b" {
		t.Fatalf("Secret: got=%v ok=%v", got, ok)
	}

	// KV v1 forced
	srv.SetMountVersion("legacy", "1")
	srv.PutSecret("legacy/secret/x", map[string]any{"x": "y"})
	v1, err := kv.New(client, "legacy")
	if err != nil {
		t.Fatal(err)
	}
	d1, _, err := v1.Read(context.Background(), "legacy/secret/x")
	if err != nil || d1["x"] != "y" {
		t.Fatalf("v1 Read: data=%v err=%v", d1, err)
	}
	if _, _, err := v1.Read(context.Background(), "legacy/secret/missing"); err == nil {
		t.Fatal("v1 Read missing: want error")
	}

	// Cubbyhole
	cub, err := cubbyhole.New(client, "")
	if err != nil {
		t.Fatal(err)
	}
	token, err := cub.Put(context.Background(), bytes.NewReader([]byte("hello")))
	if err != nil || token == "" {
		t.Fatalf("cubbyhole Put: token=%q err=%v", token, err)
	}
	var out bytes.Buffer
	if err := cub.Get(context.Background(), token, &out); err != nil || out.String() != "hello" {
		t.Fatalf("cubbyhole Get: out=%q err=%v", out.String(), err)
	}

	// Transit
	tr, err := transit.New(client, "transit", "key1")
	if err != nil {
		t.Fatal(err)
	}
	ct, err := tr.Encrypt(context.Background(), []byte("cleartext"))
	if err != nil {
		t.Fatal(err)
	}
	pt, err := tr.Decrypt(context.Background(), ct)
	if err != nil || string(pt) != "cleartext" {
		t.Fatalf("transit round-trip: pt=%q err=%v", pt, err)
	}

	// Factory
	sf, err := vault.FromVaultClient(client)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sf.KV("application"); err != nil {
		t.Fatal(err)
	}
	if _, err := sf.Transit("transit", "key1"); err != nil {
		t.Fatal(err)
	}
	if _, err := sf.Cubbyhole(""); err != nil {
		t.Fatal(err)
	}
}
