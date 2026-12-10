// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package signature

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

	"zntr.io/harp/v2/pkg/sdk/value"
)

type dummyTransformer struct{}

func (dummyTransformer) To(_ context.Context, in []byte) ([]byte, error)   { return in, nil }
func (dummyTransformer) From(_ context.Context, in []byte) ([]byte, error) { return in, nil }

var registerOnce sync.Once

// ensureRegistered installs the prefixes used by the FromKey tests exactly once
// per process; Register panics on duplicates.
func ensureRegistered() {
	registerOnce.Do(func() {
		Register("fernet", func(string) (value.Transformer, error) { return dummyTransformer{}, nil })
		Register("fkknown", func(string) (value.Transformer, error) { return dummyTransformer{}, nil })
		Register("fkerr", func(string) (value.Transformer, error) { return nil, errors.New("boom") })
		Register("fknil", func(string) (value.Transformer, error) { return nil, nil })
	})
}

func Test_Register_DuplicatePanics(t *testing.T) {
	Register("regdup", func(string) (value.Transformer, error) { return dummyTransformer{}, nil })

	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected a panic on duplicate registration")
		}
	}()
	Register("regdup", func(string) (value.Transformer, error) { return dummyTransformer{}, nil })
}

func Test_FromKey(t *testing.T) {
	ensureRegistered()

	t.Run("blank", func(t *testing.T) {
		if _, err := FromKey(""); err == nil ||
			!strings.Contains(err.Error(), "blank value") {
			t.Fatalf("expected blank error, got %v", err)
		}
	})

	t.Run("fallback to fernet", func(t *testing.T) {
		tf, err := FromKey("somekeywithoutcolon")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if tf == nil {
			t.Fatal("expected a transformer")
		}
	})

	t.Run("known prefix", func(t *testing.T) {
		tf, err := FromKey("fkknown:value")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if tf == nil {
			t.Fatal("expected a transformer")
		}
	})

	t.Run("unknown prefix", func(t *testing.T) {
		if _, err := FromKey("nosuchprefix:value"); err == nil ||
			!strings.Contains(err.Error(), "no transformer registered") {
			t.Fatalf("expected not-registered error, got %v", err)
		}
	})

	t.Run("factory error", func(t *testing.T) {
		if _, err := FromKey("fkerr:value"); err == nil ||
			!strings.Contains(err.Error(), "unable to initialize value transformer") {
			t.Fatalf("expected init error, got %v", err)
		}
	})

	t.Run("factory nil transformer", func(t *testing.T) {
		if _, err := FromKey("fknil:value"); err == nil ||
			!strings.Contains(err.Error(), "unable to initialize value transformer") {
			t.Fatalf("expected init error, got %v", err)
		}
	})
}

func Test_Must(t *testing.T) {
	tf := dummyTransformer{}
	if got := Must(tf, nil); got == nil {
		t.Fatal("expected the transformer")
	}

	t.Run("error panics", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Fatal("expected a panic")
			}
		}()
		Must(nil, errors.New("boom"))
	})

	t.Run("nil transformer panics", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Fatal("expected a panic")
			}
		}()
		Must(nil, nil)
	})
}

func Test_contextKey_String(t *testing.T) {
	got := contextKeyDetachedSignature.String()
	if !strings.HasPrefix(got, "zntr.io/harp/v2/pkg/sdk/value/signature/") {
		t.Fatalf("unexpected key string: %s", got)
	}
}

func Test_ContextFlags(t *testing.T) {
	ctx := context.Background()

	if IsDetached(ctx) {
		t.Fatal("expected detached false by default")
	}
	if IsInputPreHashed(ctx) {
		t.Fatal("expected prehashed false by default")
	}
	if IsDeterministic(ctx) {
		t.Fatal("expected deterministic false by default")
	}

	ctx = WithDetachedSignature(ctx, true)
	ctx = WithInputPreHashed(ctx, true)
	ctx = WithDetermisticSignature(ctx, true)

	if !IsDetached(ctx) {
		t.Fatal("expected detached true")
	}
	if !IsInputPreHashed(ctx) {
		t.Fatal("expected prehashed true")
	}
	if !IsDeterministic(ctx) {
		t.Fatal("expected deterministic true")
	}
}
