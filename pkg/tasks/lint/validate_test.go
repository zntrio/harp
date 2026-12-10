// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package lint

import (
	"context"
	"errors"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"zntr.io/harp/v2/pkg/tasks"
)

const (
	bundleFixture  = "../../../test/fixtures/bundles/complete.json"
	rulesetFixture = "../../../test/fixtures/ruleset/valid/database-secret-validator.yaml"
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

// bufWriterProvider is a WriterProvider returning a fresh buffer.
func bufWriterProvider() tasks.WriterProvider {
	return func(ctx context.Context) (io.Writer, error) { return &strings.Builder{}, nil }
}

// errWriterProvider is a WriterProvider that always fails.
func errWriterProvider(err error) tasks.WriterProvider {
	return func(ctx context.Context) (io.Writer, error) { return nil, err }
}

// errMidReader fails after returning some data.
type errMidReader struct{ done bool }

func (r *errMidReader) Read(p []byte) (int, error) {
	if r.done {
		return 0, errors.New("boom")
	}
	r.done = true
	copy(p, "hello")
	return 5, nil
}

func TestValidateTask_Run(t *testing.T) {
	t.Run("reader error", func(t *testing.T) {
		tsk := &ValidateTask{
			SourceReader: errReaderProvider(errors.New("boom")),
			OutputWriter: bufWriterProvider(),
		}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("drain error", func(t *testing.T) {
		tsk := &ValidateTask{
			SourceReader: func(ctx context.Context) (io.Reader, error) { return &errMidReader{}, nil },
			OutputWriter: bufWriterProvider(),
		}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("invalid yaml", func(t *testing.T) {
		tsk := &ValidateTask{
			SourceReader: staticReaderProvider("\tinvalid: yaml: :"),
			OutputWriter: bufWriterProvider(),
		}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("unsupported apiVersion", func(t *testing.T) {
		tsk := &ValidateTask{
			SourceReader: staticReaderProvider("apiVersion: v1\nkind: Bundle\n"),
			OutputWriter: bufWriterProvider(),
		}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("unknown kind", func(t *testing.T) {
		tsk := &ValidateTask{
			SourceReader: staticReaderProvider("apiVersion: harp.zntr.io/v2\nkind: Nope\n"),
			OutputWriter: bufWriterProvider(),
		}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("auto-detects ruleset", func(t *testing.T) {
		tsk := &ValidateTask{
			SourceReader: staticReaderProviderFile(rulesetFixture),
			OutputWriter: bufWriterProvider(),
		}
		require.NoError(t, tsk.Run(context.Background()))
	})

	t.Run("valid bundle", func(t *testing.T) {
		tsk := &ValidateTask{
			SourceReader: staticReaderProviderFile(bundleFixture),
			OutputWriter: bufWriterProvider(),
			Schema:       "Bundle",
		}
		require.NoError(t, tsk.Run(context.Background()))
	})

	t.Run("invalid bundle", func(t *testing.T) {
		tsk := &ValidateTask{
			SourceReader: staticReaderProvider("not: a: valid: bundle\n"),
			OutputWriter: bufWriterProvider(),
			Schema:       "Bundle",
		}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("schema only", func(t *testing.T) {
		var buf strings.Builder
		tsk := &ValidateTask{
			SourceReader: staticReaderProvider("{}"),
			OutputWriter: func(ctx context.Context) (io.Writer, error) { return &buf, nil },
			Schema:       "Bundle",
			SchemaOnly:   true,
		}
		require.NoError(t, tsk.Run(context.Background()))
		require.Contains(t, buf.String(), "properties")
	})

	t.Run("writer error", func(t *testing.T) {
		tsk := &ValidateTask{
			SourceReader: staticReaderProviderFile(bundleFixture),
			OutputWriter: errWriterProvider(errors.New("boom")),
			Schema:       "Bundle",
		}
		require.Error(t, tsk.Run(context.Background()))
	})
}

// staticReaderProviderFile is a ReaderProvider opening a file on disk.
func staticReaderProviderFile(path string) tasks.ReaderProvider {
	return func(ctx context.Context) (io.Reader, error) {
		return os.Open(path)
	}
}
