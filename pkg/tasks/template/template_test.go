// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package template

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"zntr.io/harp/v2/pkg/tasks"
)

const containerFixture = "../../../test/fixtures/bundles/complete.bundle"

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

func TestValueTask_Run(t *testing.T) {
	t.Run("happy path", func(t *testing.T) {
		var buf strings.Builder
		tsk := &ValueTask{
			OutputWriter: func(ctx context.Context) (io.Writer, error) { return &buf, nil },
			Values:       []string{"name=world"},
		}
		require.NoError(t, tsk.Run(context.Background()))
		require.Contains(t, buf.String(), `"name"`)
		require.Contains(t, buf.String(), `"world"`)
	})

	t.Run("values error", func(t *testing.T) {
		tsk := &ValueTask{
			OutputWriter: bufWriterProvider(),
			Values:       []string{"a={1,2"},
		}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("writer error", func(t *testing.T) {
		tsk := &ValueTask{
			OutputWriter: errWriterProvider(errors.New("boom")),
			Values:       []string{"name=world"},
		}
		require.Error(t, tsk.Run(context.Background()))
	})
}

func TestRenderTask_Run(t *testing.T) {
	t.Run("reader error", func(t *testing.T) {
		tsk := &RenderTask{
			InputReader:  errReaderProvider(errors.New("boom")),
			OutputWriter: bufWriterProvider(),
		}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("drain error", func(t *testing.T) {
		tsk := &RenderTask{
			InputReader:  func(ctx context.Context) (io.Reader, error) { return &errMidReader{}, nil },
			OutputWriter: bufWriterProvider(),
		}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("root path error", func(t *testing.T) {
		tsk := &RenderTask{
			InputReader:  staticReaderProvider("hello"),
			OutputWriter: bufWriterProvider(),
			RootPath:     "non-existent-root",
		}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("values error", func(t *testing.T) {
		tsk := &RenderTask{
			InputReader:  staticReaderProvider("hello"),
			OutputWriter: bufWriterProvider(),
			Values:       []string{"a={1,2"},
		}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("secret loader error", func(t *testing.T) {
		tsk := &RenderTask{
			InputReader:   staticReaderProvider("hello"),
			OutputWriter:  bufWriterProvider(),
			SecretLoaders: []string{"non-existent.bundle"},
		}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("render error", func(t *testing.T) {
		tsk := &RenderTask{
			InputReader:  staticReaderProvider("{{ broken"),
			OutputWriter: bufWriterProvider(),
		}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("writer error", func(t *testing.T) {
		tsk := &RenderTask{
			InputReader:  staticReaderProvider("hello"),
			OutputWriter: errWriterProvider(errors.New("boom")),
		}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("happy path", func(t *testing.T) {
		var buf strings.Builder
		tsk := &RenderTask{
			InputReader:  staticReaderProvider("hello {{ .Values.name }}"),
			OutputWriter: func(ctx context.Context) (io.Writer, error) { return &buf, nil },
			Values:       []string{"name=world"},
		}
		require.NoError(t, tsk.Run(context.Background()))
		require.Equal(t, "hello world", buf.String())
	})

	t.Run("alt delimiters", func(t *testing.T) {
		var buf strings.Builder
		tsk := &RenderTask{
			InputReader:  staticReaderProvider("[[ .Values.name ]]"),
			OutputWriter: func(ctx context.Context) (io.Writer, error) { return &buf, nil },
			Values:       []string{"name=world"},
			AltDelims:    true,
		}
		require.NoError(t, tsk.Run(context.Background()))
		require.Equal(t, "world", buf.String())
	})

	t.Run("vault secret loader", func(t *testing.T) {
		t.Setenv("VAULT_ADDR", "http://127.0.0.1:1")
		t.Setenv("VAULT_TOKEN", "x")
		tsk := &RenderTask{
			InputReader:   staticReaderProvider("hello"),
			OutputWriter:  bufWriterProvider(),
			SecretLoaders: []string{"vault"},
		}
		require.NoError(t, tsk.Run(context.Background()))
	})

	t.Run("container secret loader", func(t *testing.T) {
		tsk := &RenderTask{
			InputReader:   staticReaderProvider("hello"),
			OutputWriter:  bufWriterProvider(),
			SecretLoaders: []string{containerFixture},
		}
		require.NoError(t, tsk.Run(context.Background()))
	})
}

// newInputTree builds an input directory holding two template files.
func newInputTree(t *testing.T, content string) string {
	t.Helper()

	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "sub"), 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "greeting.txt"), []byte(content), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "sub", "nested.txt"), []byte("nested {{ .Values.name }}"), 0o600))
	return dir
}

func TestFileSystemTask_Run(t *testing.T) {
	t.Run("input error", func(t *testing.T) {
		tsk := &FileSystemTask{InputPath: "non-existent-input", OutputPath: t.TempDir()}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("file loader root error", func(t *testing.T) {
		tsk := &FileSystemTask{
			InputPath:          newInputTree(t, "hello"),
			FileLoaderRootPath: "non-existent-root",
		}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("render error", func(t *testing.T) {
		tsk := &FileSystemTask{InputPath: newInputTree(t, "{{ broken"), DryRun: true}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("dry run", func(t *testing.T) {
		tsk := &FileSystemTask{
			InputPath: newInputTree(t, "hello {{ .Values.name }}"),
			Values:    []string{"name=world"},
			DryRun:    true,
		}
		require.NoError(t, tsk.Run(context.Background()))
	})

	t.Run("no output path", func(t *testing.T) {
		tsk := &FileSystemTask{
			InputPath: newInputTree(t, "hello {{ .Values.name }}"),
			Values:    []string{"name=world"},
		}
		require.NoError(t, tsk.Run(context.Background()))
	})

	t.Run("dumps rendered tree", func(t *testing.T) {
		outDir := t.TempDir()
		tsk := &FileSystemTask{
			InputPath:  newInputTree(t, "hello {{ .Values.name }}"),
			OutputPath: outDir,
			Values:     []string{"name=world"},
		}
		require.NoError(t, tsk.Run(context.Background()))

		body, err := os.ReadFile(filepath.Join(outDir, "greeting.txt"))
		require.NoError(t, err)
		require.Equal(t, "hello world", string(body))

		body, err = os.ReadFile(filepath.Join(outDir, "sub", "nested.txt"))
		require.NoError(t, err)
		require.Equal(t, "nested world", string(body))
	})
}
