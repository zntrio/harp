// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package to

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	bundlev1 "zntr.io/harp/v2/api/gen/go/harp/bundle/v1"
	"zntr.io/harp/v2/pkg/bundle"
	"zntr.io/harp/v2/pkg/bundle/secret"
	"zntr.io/harp/v2/pkg/kv"
	"zntr.io/harp/v2/pkg/sdk/cmdutil"
	"zntr.io/harp/v2/pkg/tasks"
	"zntr.io/harp/v2/test/vaulttest"
)

const (
	containerFixture      = "../../../test/fixtures/bundles/complete.bundle"
	notAContainerFixture  = "../../../test/fixtures/bundles/complete.json"
	emptyContainerFixture = "../../../test/fixtures/bundles/empty.bundle"
)

// errReaderProvider is a ReaderProvider that always fails.
func errReaderProvider(err error) tasks.ReaderProvider {
	return func(ctx context.Context) (io.Reader, error) { return nil, err }
}

// bufWriterProvider is a WriterProvider returning a fresh buffer.
func bufWriterProvider() tasks.WriterProvider {
	return func(ctx context.Context) (io.Writer, error) { return &strings.Builder{}, nil }
}

// errWriterProvider is a WriterProvider that always fails.
func errWriterProvider(err error) tasks.WriterProvider {
	return func(ctx context.Context) (io.Writer, error) { return nil, err }
}

// memStore is a recording kv.Store.
type memStore struct {
	puts   map[string][]byte
	putErr error
}

func (m *memStore) Get(ctx context.Context, key string) (*kv.Pair, error) { return nil, nil }

func (m *memStore) Exists(ctx context.Context, key string) (bool, error) { return false, nil }

func (m *memStore) Delete(ctx context.Context, key string) error { return nil }

func (m *memStore) Put(ctx context.Context, key string, value []byte) error {
	if m.putErr != nil {
		return m.putErr
	}
	if m.puts == nil {
		m.puts = map[string][]byte{}
	}
	m.puts[key] = value
	return nil
}

func (m *memStore) List(ctx context.Context, path string) ([]*kv.Pair, error) { return nil, nil }

func (m *memStore) Close() error { return nil }

// bundleReader serves the given bundle as an in-memory container.
func bundleReader(b *bundlev1.Bundle) tasks.ReaderProvider {
	return func(ctx context.Context) (io.Reader, error) {
		var buf bytes.Buffer
		if err := bundle.ToContainerWriter(&buf, b); err != nil {
			return nil, err
		}
		return bytes.NewReader(buf.Bytes()), nil
	}
}

// simpleBundle is a one-secret bundle rooted at the "application" mount.
func simpleBundle(t *testing.T, name string, value []byte) *bundlev1.Bundle {
	t.Helper()

	return &bundlev1.Bundle{Packages: []*bundlev1.Package{{
		Name: name,
		Secrets: &bundlev1.SecretChain{
			Data: []*bundlev1.KV{{Key: "key", Type: "string", Value: value}},
		},
	}}}
}

func TestGithubActionTask_Run(t *testing.T) {
	t.Run("reader error", func(t *testing.T) {
		tsk := &GithubActionTask{
			ContainerReader: errReaderProvider(errors.New("boom")),
			Owner:           "o",
			Repository:      "r",
		}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("not a container", func(t *testing.T) {
		tsk := &GithubActionTask{
			ContainerReader: cmdutil.FileReader(notAContainerFixture),
			Owner:           "o",
			Repository:      "r",
		}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("missing token", func(t *testing.T) {
		t.Setenv("GITHUB_TOKEN", "")
		tsk := &GithubActionTask{
			ContainerReader: cmdutil.FileReader(containerFixture),
			Owner:           "o",
			Repository:      "r",
		}
		require.Error(t, tsk.Run(context.Background()))
	})
}

func TestPublishKVTask_Run(t *testing.T) {
	t.Run("reader error", func(t *testing.T) {
		tsk := &PublishKVTask{
			ContainerReader: errReaderProvider(errors.New("boom")),
			Store:           &memStore{},
		}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("not a container", func(t *testing.T) {
		tsk := &PublishKVTask{
			ContainerReader: cmdutil.FileReader(notAContainerFixture),
			Store:           &memStore{},
		}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("publishes as json", func(t *testing.T) {
		store := &memStore{}
		tsk := &PublishKVTask{
			ContainerReader: cmdutil.FileReader(containerFixture),
			Store:           store,
		}
		require.NoError(t, tsk.Run(context.Background()))
		require.NotEmpty(t, store.puts)
	})

	t.Run("publishes with prefix", func(t *testing.T) {
		store := &memStore{}
		tsk := &PublishKVTask{
			ContainerReader: cmdutil.FileReader(containerFixture),
			Store:           store,
			Prefix:          "pre",
		}
		require.NoError(t, tsk.Run(context.Background()))
		for key := range store.puts {
			require.True(t, strings.HasPrefix(key, "pre/"), "key %q lacks prefix", key)
		}
	})

	t.Run("publishes secrets as leaves", func(t *testing.T) {
		store := &memStore{}
		tsk := &PublishKVTask{
			ContainerReader: cmdutil.FileReader(containerFixture),
			Store:           store,
			SecretAsKey:     true,
		}
		require.NoError(t, tsk.Run(context.Background()))
	})

	t.Run("store error", func(t *testing.T) {
		tsk := &PublishKVTask{
			ContainerReader: cmdutil.FileReader(containerFixture),
			Store:           &memStore{putErr: errors.New("boom")},
		}
		require.Error(t, tsk.Run(context.Background()))
	})
}

func TestObjectTask_Run(t *testing.T) {
	t.Run("reader error", func(t *testing.T) {
		tsk := &ObjectTask{
			ContainerReader: errReaderProvider(errors.New("boom")),
			OutputWriter:    bufWriterProvider(),
		}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("writer error", func(t *testing.T) {
		tsk := &ObjectTask{
			ContainerReader: cmdutil.FileReader(containerFixture),
			OutputWriter:    errWriterProvider(errors.New("boom")),
		}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("not a container", func(t *testing.T) {
		tsk := &ObjectTask{
			ContainerReader: cmdutil.FileReader(notAContainerFixture),
			OutputWriter:    bufWriterProvider(),
		}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("yaml", func(t *testing.T) {
		tsk := &ObjectTask{
			ContainerReader: cmdutil.FileReader(containerFixture),
			OutputWriter:    bufWriterProvider(),
			YAML:            true,
		}
		require.NoError(t, tsk.Run(context.Background()))
	})

	t.Run("toml", func(t *testing.T) {
		payload, err := secret.Pack("value")
		require.NoError(t, err)
		tsk := &ObjectTask{
			ContainerReader: bundleReader(simpleBundle(t, "app/secret", payload)),
			OutputWriter:    bufWriterProvider(),
			TOML:            true,
		}
		require.NoError(t, tsk.Run(context.Background()))
	})

	t.Run("json", func(t *testing.T) {
		tsk := &ObjectTask{
			ContainerReader: cmdutil.FileReader(containerFixture),
			OutputWriter:    bufWriterProvider(),
		}
		require.NoError(t, tsk.Run(context.Background()))
	})

	t.Run("expanded", func(t *testing.T) {
		tsk := &ObjectTask{
			ContainerReader: cmdutil.FileReader(containerFixture),
			OutputWriter:    bufWriterProvider(),
			Expand:          true,
			YAML:            true,
		}
		require.NoError(t, tsk.Run(context.Background()))
	})
}

func TestRuleSetTask_Run(t *testing.T) {
	t.Run("reader error", func(t *testing.T) {
		tsk := &RuleSetTask{
			ContainerReader: errReaderProvider(errors.New("boom")),
			OutputWriter:    cmdutil.DiscardWriter(),
		}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("not a container", func(t *testing.T) {
		tsk := &RuleSetTask{
			ContainerReader: cmdutil.FileReader(notAContainerFixture),
			OutputWriter:    cmdutil.DiscardWriter(),
		}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("empty bundle", func(t *testing.T) {
		tsk := &RuleSetTask{
			ContainerReader: cmdutil.FileReader(emptyContainerFixture),
			OutputWriter:    cmdutil.DiscardWriter(),
		}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("writer error", func(t *testing.T) {
		tsk := &RuleSetTask{
			ContainerReader: cmdutil.FileReader(containerFixture),
			OutputWriter:    errWriterProvider(errors.New("boom")),
		}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("happy path", func(t *testing.T) {
		tsk := &RuleSetTask{
			ContainerReader: cmdutil.FileReader(containerFixture),
			OutputWriter:    bufWriterProvider(),
		}
		require.NoError(t, tsk.Run(context.Background()))
	})
}

func TestVaultTask_Run(t *testing.T) {
	srv := vaulttest.NewServer()
	defer srv.Close()
	srv.PutSecret("application/seed", map[string]any{"x": "y"})

	payload, err := secret.Pack("value")
	require.NoError(t, err)

	t.Run("auth failure", func(t *testing.T) {
		t.Setenv("VAULT_ADDR", "http://127.0.0.1:1")
		t.Setenv("VAULT_TOKEN", vaulttest.Token)
		tsk := &VaultTask{ContainerReader: bundleReader(simpleBundle(t, "application/secret/foo", payload))}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("reader error", func(t *testing.T) {
		t.Setenv("VAULT_ADDR", srv.URL())
		t.Setenv("VAULT_TOKEN", vaulttest.Token)
		tsk := &VaultTask{ContainerReader: errReaderProvider(errors.New("boom"))}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("not a container", func(t *testing.T) {
		t.Setenv("VAULT_ADDR", srv.URL())
		t.Setenv("VAULT_TOKEN", vaulttest.Token)
		tsk := &VaultTask{ContainerReader: cmdutil.FileReader(notAContainerFixture)}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("push failure", func(t *testing.T) {
		t.Setenv("VAULT_ADDR", srv.URL())
		t.Setenv("VAULT_TOKEN", vaulttest.Token)
		bad := simpleBundle(t, "application/secret/bad", []byte("garbage"))
		tsk := &VaultTask{ContainerReader: bundleReader(bad)}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("happy path", func(t *testing.T) {
		t.Setenv("VAULT_ADDR", srv.URL())
		t.Setenv("VAULT_TOKEN", vaulttest.Token)
		tsk := &VaultTask{ContainerReader: bundleReader(simpleBundle(t, "application/secret/foo", payload))}
		require.NoError(t, tsk.Run(context.Background()))

		data, ok := srv.Secret("application/secret/foo")
		require.True(t, ok)
		require.Equal(t, "value", data["key"])
	})

	t.Run("with namespace", func(t *testing.T) {
		t.Setenv("VAULT_ADDR", srv.URL())
		t.Setenv("VAULT_TOKEN", vaulttest.Token)
		tsk := &VaultTask{
			ContainerReader: bundleReader(simpleBundle(t, "application/secret/ns", payload)),
			VaultNamespace:  "team/ns",
		}
		require.NoError(t, tsk.Run(context.Background()))
	})
}
