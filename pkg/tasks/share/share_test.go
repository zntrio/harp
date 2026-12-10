// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package share

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"zntr.io/harp/v2/pkg/tasks"
	"zntr.io/harp/v2/pkg/vault"
	"zntr.io/harp/v2/test/vaulttest"
)

// errReaderProvider is a ReaderProvider that always fails.
func errReaderProvider(err error) tasks.ReaderProvider {
	return func(ctx context.Context) (io.Reader, error) { return nil, err }
}

// staticReaderProvider is a ReaderProvider returning fixed content.
func staticReaderProvider(content string) tasks.ReaderProvider {
	return func(ctx context.Context) (io.Reader, error) {
		return strings.NewReader(content), nil
	}
}

// errWriterProvider is a WriterProvider that always fails.
func errWriterProvider(err error) tasks.WriterProvider {
	return func(ctx context.Context) (io.Writer, error) { return nil, err }
}

// cubbyToken stores a payload in the cubbyhole backend and returns its
// wrapping token.
func cubbyToken(t *testing.T, srv *vaulttest.Server, payload string) string {
	t.Helper()

	sf, err := vault.FromVaultClient(srv.Client())
	require.NoError(t, err)
	s, err := sf.Cubbyhole("")
	require.NoError(t, err)
	token, err := s.Put(context.Background(), strings.NewReader(payload))
	require.NoError(t, err)
	require.NotEmpty(t, token)
	return token
}

func TestPutTask_Run(t *testing.T) {
	srv := vaulttest.NewServer()
	defer srv.Close()

	t.Run("reader error", func(t *testing.T) {
		t.Setenv("VAULT_ADDR", srv.URL())
		t.Setenv("VAULT_TOKEN", vaulttest.Token)
		tsk := &PutTask{
			InputReader:  errReaderProvider(errors.New("boom")),
			OutputWriter: errWriterProvider(nil),
			TTL:          time.Minute,
		}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("auth failure", func(t *testing.T) {
		t.Setenv("VAULT_ADDR", "http://127.0.0.1:1")
		t.Setenv("VAULT_TOKEN", vaulttest.Token)
		tsk := &PutTask{
			InputReader:  staticReaderProvider("payload"),
			OutputWriter: errWriterProvider(nil),
			TTL:          time.Minute,
		}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("writer error", func(t *testing.T) {
		t.Setenv("VAULT_ADDR", srv.URL())
		t.Setenv("VAULT_TOKEN", vaulttest.Token)
		tsk := &PutTask{
			InputReader:  staticReaderProvider("payload"),
			OutputWriter: errWriterProvider(errors.New("boom")),
			TTL:          time.Minute,
		}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("plain output", func(t *testing.T) {
		t.Setenv("VAULT_ADDR", srv.URL())
		t.Setenv("VAULT_TOKEN", vaulttest.Token)
		var buf strings.Builder
		tsk := &PutTask{
			InputReader: staticReaderProvider("payload"),
			OutputWriter: func(ctx context.Context) (io.Writer, error) {
				return &buf, nil
			},
			TTL: time.Minute,
		}
		require.NoError(t, tsk.Run(context.Background()))
		require.Contains(t, buf.String(), "Token : ")
		require.Contains(t, buf.String(), "Expires in 60 seconds")
	})

	t.Run("json output", func(t *testing.T) {
		t.Setenv("VAULT_ADDR", srv.URL())
		t.Setenv("VAULT_TOKEN", vaulttest.Token)
		var buf strings.Builder
		tsk := &PutTask{
			InputReader: staticReaderProvider("payload"),
			OutputWriter: func(ctx context.Context) (io.Writer, error) {
				return &buf, nil
			},
			TTL:        time.Minute,
			JSONOutput: true,
		}
		require.NoError(t, tsk.Run(context.Background()))
		require.Contains(t, buf.String(), `"token"`)
		require.Contains(t, buf.String(), `"expires_in":60`)
	})

	t.Run("with namespace", func(t *testing.T) {
		t.Setenv("VAULT_ADDR", srv.URL())
		t.Setenv("VAULT_TOKEN", vaulttest.Token)
		var buf strings.Builder
		tsk := &PutTask{
			InputReader:    staticReaderProvider("payload"),
			OutputWriter:   func(ctx context.Context) (io.Writer, error) { return &buf, nil },
			TTL:            time.Minute,
			VaultNamespace: "team/ns",
		}
		require.NoError(t, tsk.Run(context.Background()))
		require.Contains(t, buf.String(), "Token : ")
	})
}

func TestGetTask_Run(t *testing.T) {
	srv := vaulttest.NewServer()
	defer srv.Close()

	t.Run("auth failure", func(t *testing.T) {
		t.Setenv("VAULT_ADDR", "http://127.0.0.1:1")
		t.Setenv("VAULT_TOKEN", vaulttest.Token)
		tsk := &GetTask{OutputWriter: errWriterProvider(nil), Token: "tok"}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("writer error", func(t *testing.T) {
		t.Setenv("VAULT_ADDR", srv.URL())
		t.Setenv("VAULT_TOKEN", vaulttest.Token)
		token := cubbyToken(t, srv, "payload")
		tsk := &GetTask{
			OutputWriter: errWriterProvider(errors.New("boom")),
			Token:        token,
		}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("retrieves secret", func(t *testing.T) {
		t.Setenv("VAULT_ADDR", srv.URL())
		t.Setenv("VAULT_TOKEN", vaulttest.Token)
		token := cubbyToken(t, srv, "payload")
		var buf strings.Builder
		tsk := &GetTask{
			OutputWriter: func(ctx context.Context) (io.Writer, error) { return &buf, nil },
			Token:        token,
		}
		require.NoError(t, tsk.Run(context.Background()))
		require.Equal(t, "payload", buf.String())
	})

	t.Run("unknown token", func(t *testing.T) {
		t.Setenv("VAULT_ADDR", srv.URL())
		t.Setenv("VAULT_TOKEN", vaulttest.Token)
		tsk := &GetTask{OutputWriter: errWriterProvider(nil), Token: "nonexistent-token"}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("with namespace", func(t *testing.T) {
		t.Setenv("VAULT_ADDR", srv.URL())
		t.Setenv("VAULT_TOKEN", vaulttest.Token)
		token := cubbyToken(t, srv, "payload")
		var buf strings.Builder
		tsk := &GetTask{
			OutputWriter:   func(ctx context.Context) (io.Writer, error) { return &buf, nil },
			Token:          token,
			VaultNamespace: "team/ns",
		}
		require.NoError(t, tsk.Run(context.Background()))
		require.Equal(t, "payload", buf.String())
	})
}
