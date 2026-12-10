// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package from

import (
	"context"
	"errors"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"zntr.io/harp/v2/pkg/kv"
	"zntr.io/harp/v2/pkg/tasks"
	"zntr.io/harp/v2/pkg/template/engine"
	"zntr.io/harp/v2/test/vaulttest"
)

func errReaderProvider(err error) tasks.ReaderProvider {
	return func(ctx context.Context) (io.Reader, error) {
		return nil, err
	}
}

// staticReaderProvider is a ReaderProvider returning fixed content.
func staticReaderProvider(content string) tasks.ReaderProvider {
	return func(ctx context.Context) (io.Reader, error) {
		return strings.NewReader(content), nil
	}
}

// bufWriterProvider is a WriterProvider returning a fresh buffer.
func bufWriterProvider() tasks.WriterProvider {
	return func(ctx context.Context) (io.Writer, error) {
		return &strings.Builder{}, nil
	}
}

// errWriterProvider is a WriterProvider that always fails.
func errWriterProvider(err error) tasks.WriterProvider {
	return func(ctx context.Context) (io.Writer, error) {
		return nil, err
	}
}

// fixtureReaderProvider is a ReaderProvider opening a fixture file.
func fixtureReaderProvider(path string) tasks.ReaderProvider {
	return func(ctx context.Context) (io.Reader, error) {
		return os.Open(path)
	}
}

func TestBundleDumpTask_ReaderError(t *testing.T) {
	tsk := &BundleDumpTask{
		JSONReader:   errReaderProvider(errors.New("boom")),
		OutputWriter: bufWriterProvider(),
	}
	if err := tsk.Run(context.Background()); err == nil {
		t.Errorf("BundleDumpTask.Run() should error on reader failure")
	}
}

func TestBundleDumpTask_InvalidDump(t *testing.T) {
	tsk := &BundleDumpTask{
		JSONReader:   staticReaderProvider("this is not a valid dump"),
		OutputWriter: bufWriterProvider(),
	}
	if err := tsk.Run(context.Background()); err == nil {
		t.Errorf("BundleDumpTask.Run() should error on invalid dump")
	}
}

func TestObjectTask_ReaderError(t *testing.T) {
	tsk := &ObjectTask{
		ObjectReader: errReaderProvider(errors.New("boom")),
		OutputWriter: bufWriterProvider(),
		YAML:         true,
	}
	if err := tsk.Run(context.Background()); err == nil {
		t.Errorf("ObjectTask.Run() should error on reader failure")
	}
}

func TestObjectTask_NoFormatSelected(t *testing.T) {
	tsk := &ObjectTask{
		ObjectReader: staticReaderProvider("foo: bar"),
		OutputWriter: bufWriterProvider(),
	}
	if err := tsk.Run(context.Background()); err == nil {
		t.Errorf("ObjectTask.Run() should error when no format selected")
	}
}

func TestObjectTask_InvalidYAML(t *testing.T) {
	tsk := &ObjectTask{
		ObjectReader: staticReaderProvider("\tinvalid: yaml: :"),
		OutputWriter: bufWriterProvider(),
		YAML:         true,
	}
	if err := tsk.Run(context.Background()); err == nil {
		t.Errorf("ObjectTask.Run() should error on invalid YAML")
	}
}

func TestObjectTask_InvalidJSON(t *testing.T) {
	tsk := &ObjectTask{
		ObjectReader: staticReaderProvider("this is not json"),
		OutputWriter: bufWriterProvider(),
		JSON:         true,
	}
	if err := tsk.Run(context.Background()); err == nil {
		t.Errorf("ObjectTask.Run() should error on invalid JSON")
	}
}

func TestHCLTask_ReaderError(t *testing.T) {
	tsk := &HCLTask{
		HCLReader:    errReaderProvider(errors.New("boom")),
		OutputWriter: bufWriterProvider(),
	}
	if err := tsk.Run(context.Background()); err == nil {
		t.Errorf("HCLTask.Run() should error on reader failure")
	}
}

func TestHCLTask_InvalidHCL(t *testing.T) {
	tsk := &HCLTask{
		HCLReader:    staticReaderProvider("this is not ((( hcl"),
		OutputWriter: bufWriterProvider(),
	}
	if err := tsk.Run(context.Background()); err == nil {
		t.Errorf("HCLTask.Run() should error on invalid HCL")
	}
}

func TestJSONMapTask_ReaderError(t *testing.T) {
	tsk := &JSONMapTask{
		JSONReader:   errReaderProvider(errors.New("boom")),
		OutputWriter: bufWriterProvider(),
	}
	if err := tsk.Run(context.Background()); err == nil {
		t.Errorf("JSONMapTask.Run() should error on reader failure")
	}
}

func TestJSONMapTask_InvalidJSON(t *testing.T) {
	tsk := &JSONMapTask{
		JSONReader:   staticReaderProvider("this is not json"),
		OutputWriter: bufWriterProvider(),
	}
	if err := tsk.Run(context.Background()); err == nil {
		t.Errorf("JSONMapTask.Run() should error on invalid JSON")
	}
}

func TestOPLogTask_ReaderError(t *testing.T) {
	tsk := &OPLogTask{
		JSONReader:   errReaderProvider(errors.New("boom")),
		OutputWriter: bufWriterProvider(),
	}
	if err := tsk.Run(context.Background()); err == nil {
		t.Errorf("OPLogTask.Run() should error on reader failure")
	}
}

func TestOPLogTask_InvalidJSON(t *testing.T) {
	tsk := &OPLogTask{
		JSONReader:   staticReaderProvider("this is not json"),
		OutputWriter: bufWriterProvider(),
	}
	if err := tsk.Run(context.Background()); err == nil {
		t.Errorf("OPLogTask.Run() should error on invalid JSON")
	}
}

func TestBundleTemplateTask_ReaderError(t *testing.T) {
	tsk := &BundleTemplateTask{
		TemplateReader: errReaderProvider(errors.New("boom")),
		OutputWriter:   bufWriterProvider(),
	}
	if err := tsk.Run(context.Background()); err == nil {
		t.Errorf("BundleTemplateTask.Run() should error on reader failure")
	}
}

func TestBundleTemplateTask_InvalidTemplate(t *testing.T) {
	tsk := &BundleTemplateTask{
		TemplateReader: staticReaderProvider("this: is: not: a: valid: template"),
		OutputWriter:   bufWriterProvider(),
	}
	if err := tsk.Run(context.Background()); err == nil {
		t.Errorf("BundleTemplateTask.Run() should error on invalid template")
	}
}

// mockKVStore is a minimal kv.Store for ExtractKVTask tests.
type mockKVStore struct {
	listResult []*kv.Pair
	listErr    error
}

func (m *mockKVStore) Get(ctx context.Context, key string) (*kv.Pair, error) {
	return nil, nil
}
func (m *mockKVStore) Exists(ctx context.Context, key string) (bool, error) {
	return false, nil
}
func (m *mockKVStore) Delete(ctx context.Context, key string) error { return nil }
func (m *mockKVStore) Put(ctx context.Context, key string, value []byte) error {
	return nil
}
func (m *mockKVStore) List(ctx context.Context, path string) ([]*kv.Pair, error) {
	return m.listResult, m.listErr
}
func (m *mockKVStore) Close() error { return nil }

func TestExtractKVTask_ListError(t *testing.T) {
	tsk := &ExtractKVTask{
		BasePaths:       []string{"pkg"},
		Store:           &mockKVStore{listErr: errors.New("boom")},
		ContainerWriter: bufWriterProvider(),
	}
	if err := tsk.Run(context.Background()); err == nil {
		t.Errorf("ExtractKVTask.Run() should error on store list failure")
	}
}

func TestExtractKVTask_WriterError(t *testing.T) {
	tsk := &ExtractKVTask{
		BasePaths:       []string{"pkg"},
		Store:           &mockKVStore{},
		ContainerWriter: errWriterProvider(errors.New("boom")),
	}
	if err := tsk.Run(context.Background()); err == nil {
		t.Errorf("ExtractKVTask.Run() should error on writer failure")
	}
}

func TestExtractKVTask_HappyPath(t *testing.T) {
	tsk := &ExtractKVTask{
		BasePaths: []string{"pkg"},
		Store: &mockKVStore{
			listResult: []*kv.Pair{
				{Key: "pkg/app/secret", Value: []byte("plain-value")},
				{Key: "pkg/app/json", Value: []byte(`{"a":"b"}`)},
			},
		},
		ContainerWriter: bufWriterProvider(),
	}
	if err := tsk.Run(context.Background()); err != nil {
		t.Errorf("ExtractKVTask.Run() should succeed: %v", err)
	}
}

func TestExtractKVTask_LastPathItemAsSecretKey(t *testing.T) {
	tsk := &ExtractKVTask{
		BasePaths:               []string{"pkg"},
		Store:                   &mockKVStore{listResult: []*kv.Pair{{Key: "pkg/app/secret", Value: []byte("v")}}},
		ContainerWriter:         bufWriterProvider(),
		LastPathItemAsSecretKey: true,
	}
	if err := tsk.Run(context.Background()); err != nil {
		t.Errorf("ExtractKVTask.Run() should succeed with LastPathItemAsSecretKey: %v", err)
	}
}

func TestBundleDumpTask_HappyPath(t *testing.T) {
	tsk := &BundleDumpTask{
		JSONReader:   fixtureReaderProvider("../../../test/fixtures/bundles/complete.json"),
		OutputWriter: bufWriterProvider(),
	}
	if err := tsk.Run(context.Background()); err != nil {
		t.Errorf("BundleDumpTask.Run() should succeed: %v", err)
	}
}

func TestJSONMapTask_HappyPath(t *testing.T) {
	tsk := &JSONMapTask{
		JSONReader:   staticReaderProvider(`{"pkg/app": {"secret": "value"}}`),
		OutputWriter: bufWriterProvider(),
	}
	if err := tsk.Run(context.Background()); err != nil {
		t.Errorf("JSONMapTask.Run() should succeed: %v", err)
	}
}

const minimalTemplate = `apiVersion: harp.zntr.io/v2
kind: BundleTemplate
meta:
  name: "task-test"
spec:
  namespaces: {}
`

const validHCL = `package "app" {
	description = ""
	secrets = {
		"USER" = "value"
	}
}`

func TestVaultTask_Run(t *testing.T) {
	srv := vaulttest.NewServer()
	defer srv.Close()
	srv.PutSecret("application/secret/foo", map[string]any{"key": "value"})

	t.Run("pulls and dumps", func(t *testing.T) {
		t.Setenv("VAULT_ADDR", srv.URL())
		t.Setenv("VAULT_TOKEN", vaulttest.Token)

		tsk := &VaultTask{
			OutputWriter: bufWriterProvider(),
			SecretPaths:  []string{"application/secret"},
		}
		require.NoError(t, tsk.Run(context.Background()))
	})

	t.Run("with namespace", func(t *testing.T) {
		t.Setenv("VAULT_ADDR", srv.URL())
		t.Setenv("VAULT_TOKEN", vaulttest.Token)

		tsk := &VaultTask{
			OutputWriter:   bufWriterProvider(),
			SecretPaths:    []string{"application/secret"},
			VaultNamespace: "team/ns",
		}
		require.NoError(t, tsk.Run(context.Background()))
	})

	t.Run("auth failure", func(t *testing.T) {
		t.Setenv("VAULT_ADDR", "http://127.0.0.1:1")
		t.Setenv("VAULT_TOKEN", vaulttest.Token)

		tsk := &VaultTask{
			OutputWriter: bufWriterProvider(),
			SecretPaths:  []string{"application/secret"},
		}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("no path given", func(t *testing.T) {
		t.Setenv("VAULT_ADDR", srv.URL())
		t.Setenv("VAULT_TOKEN", vaulttest.Token)

		tsk := &VaultTask{
			OutputWriter: bufWriterProvider(),
			SecretPaths:  []string{},
		}
		require.Error(t, tsk.Run(context.Background()))
	})

	t.Run("writer failure", func(t *testing.T) {
		t.Setenv("VAULT_ADDR", srv.URL())
		t.Setenv("VAULT_TOKEN", vaulttest.Token)

		tsk := &VaultTask{
			OutputWriter: errWriterProvider(errors.New("boom")),
			SecretPaths:  []string{"application/secret"},
		}
		require.Error(t, tsk.Run(context.Background()))
	})
}

func TestBundleTemplateTask_Run(t *testing.T) {
	t.Run("happy path", func(t *testing.T) {
		tsk := &BundleTemplateTask{
			TemplateReader:  staticReaderProvider(minimalTemplate),
			OutputWriter:    bufWriterProvider(),
			TemplateContext: engine.NewContext(),
		}
		require.NoError(t, tsk.Run(context.Background()))
	})

	t.Run("writer failure", func(t *testing.T) {
		tsk := &BundleTemplateTask{
			TemplateReader:  staticReaderProvider(minimalTemplate),
			OutputWriter:    errWriterProvider(errors.New("boom")),
			TemplateContext: engine.NewContext(),
		}
		require.Error(t, tsk.Run(context.Background()))
	})
}

func TestHCLTask_Run(t *testing.T) {
	t.Run("happy path", func(t *testing.T) {
		tsk := &HCLTask{
			HCLReader:    staticReaderProvider(validHCL),
			OutputWriter: bufWriterProvider(),
		}
		require.NoError(t, tsk.Run(context.Background()))
	})

	t.Run("writer failure", func(t *testing.T) {
		tsk := &HCLTask{
			HCLReader:    staticReaderProvider(validHCL),
			OutputWriter: errWriterProvider(errors.New("boom")),
		}
		require.Error(t, tsk.Run(context.Background()))
	})
}

func TestOPLogTask_Run(t *testing.T) {
	t.Run("happy path", func(t *testing.T) {
		tsk := &OPLogTask{
			JSONReader:   staticReaderProvider(`[{"op":"add","type":"secret","path":"app#USER","value":"val"}]`),
			OutputWriter: bufWriterProvider(),
		}
		require.NoError(t, tsk.Run(context.Background()))
	})

	t.Run("remove and package operations", func(t *testing.T) {
		tsk := &OPLogTask{
			JSONReader: staticReaderProvider(
				`[{"op":"remove","type":"secret","path":"app#USER"},{"op":"add","type":"package","path":"pkg"}]`),
			OutputWriter: bufWriterProvider(),
		}
		require.NoError(t, tsk.Run(context.Background()))
	})

	t.Run("writer failure", func(t *testing.T) {
		tsk := &OPLogTask{
			JSONReader:   staticReaderProvider(`[{"op":"add","type":"secret","path":"app#USER","value":"val"}]`),
			OutputWriter: errWriterProvider(errors.New("boom")),
		}
		require.Error(t, tsk.Run(context.Background()))
	})
}

func TestObjectTask_Run(t *testing.T) {
	t.Run("yaml happy path", func(t *testing.T) {
		tsk := &ObjectTask{
			ObjectReader: staticReaderProvider("foo: bar\n"),
			OutputWriter: bufWriterProvider(),
			YAML:         true,
		}
		require.NoError(t, tsk.Run(context.Background()))
	})

	t.Run("json happy path", func(t *testing.T) {
		tsk := &ObjectTask{
			ObjectReader: staticReaderProvider(`{"foo": "bar"}`),
			OutputWriter: bufWriterProvider(),
			JSON:         true,
		}
		require.NoError(t, tsk.Run(context.Background()))
	})

	t.Run("writer failure", func(t *testing.T) {
		tsk := &ObjectTask{
			ObjectReader: staticReaderProvider("foo: bar\n"),
			OutputWriter: errWriterProvider(errors.New("boom")),
			YAML:         true,
		}
		require.Error(t, tsk.Run(context.Background()))
	})
}

func TestJSONMapTask_WriterError(t *testing.T) {
	tsk := &JSONMapTask{
		JSONReader:   staticReaderProvider(`{"pkg/app": {"secret": "value"}}`),
		OutputWriter: errWriterProvider(errors.New("boom")),
	}
	require.Error(t, tsk.Run(context.Background()))
}

func TestBundleDumpTask_WriterError(t *testing.T) {
	tsk := &BundleDumpTask{
		JSONReader:   fixtureReaderProvider("../../../test/fixtures/bundles/complete.json"),
		OutputWriter: errWriterProvider(errors.New("boom")),
	}
	require.Error(t, tsk.Run(context.Background()))
}

func TestExtractKVTask_PackError(t *testing.T) {
	// A nested JSON object cannot be packed as a single secret value.
	tsk := &ExtractKVTask{
		BasePaths: []string{"pkg"},
		Store: &mockKVStore{
			listResult: []*kv.Pair{
				{Key: "pkg/app/nested", Value: []byte(`{"outer": {"inner": "x"}}`)},
			},
		},
		ContainerWriter: bufWriterProvider(),
	}
	require.Error(t, tsk.Run(context.Background()))
}
