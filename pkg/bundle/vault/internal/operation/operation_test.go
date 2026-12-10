// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package operation

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	bundlev1 "zntr.io/harp/v2/api/gen/go/harp/bundle/v1"
	"zntr.io/harp/v2/pkg/vault/kv"
)

// fakeKV is an in-memory kv.Service stub driving the exporter.
type fakeKV struct {
	lists    map[string][]string
	listErr  map[string]error
	readData map[string]kv.SecretData
	readMeta map[string]kv.SecretMetadata
	readAll  error
}

func (f *fakeKV) List(_ context.Context, path string) ([]string, error) {
	if err, ok := f.listErr[path]; ok {
		return nil, err
	}
	return f.lists[path], nil
}

func (f *fakeKV) Read(ctx context.Context, path string) (kv.SecretData, kv.SecretMetadata, error) {
	return f.ReadVersion(ctx, path, 0)
}

func (f *fakeKV) ReadVersion(_ context.Context, path string, _ uint32) (kv.SecretData, kv.SecretMetadata, error) {
	if f.readAll != nil {
		return nil, nil, f.readAll
	}
	return f.readData[path], f.readMeta[path], nil
}

func (f *fakeKV) Write(_ context.Context, _ string, _ kv.SecretData) error { return nil }

func (f *fakeKV) WriteWithMeta(_ context.Context, _ string, _ kv.SecretData, _ kv.SecretMetadata) error {
	return nil
}

func Test_Exporter_Run_Leaf(t *testing.T) {
	svc := &fakeKV{
		readData: map[string]kv.SecretData{
			"application/secret/foo": {"key": "value"},
		},
		readMeta: map[string]kv.SecretMetadata{
			"application/secret/foo": {"version": int64(2)},
		},
	}

	out := make(chan *bundlev1.Package, 1)
	op := Exporter(svc, "application/secret/foo", out, false, 0, false)
	require.NoError(t, op.Run(context.Background()))

	select {
	case p := <-out:
		require.Equal(t, "application/secret/foo", p.Name)
		require.Equal(t, uint32(2), p.Secrets.Version)
		require.Len(t, p.Secrets.Data, 1)
		require.Equal(t, "key", p.Secrets.Data[0].Key)
		require.Equal(t, "string", p.Secrets.Data[0].Type)
	default:
		t.Fatal("no package emitted")
	}
}

func Test_Exporter_Run_Tree(t *testing.T) {
	svc := &fakeKV{
		lists: map[string][]string{
			"application/secret": {"foo", "bar"},
		},
		readData: map[string]kv.SecretData{
			"application/secret/foo": {"key": "value"},
			"application/secret/bar": {"k2": int64(2)},
		},
	}

	out := make(chan *bundlev1.Package, 2)
	op := Exporter(svc, "application/secret", out, false, 2, false)
	require.NoError(t, op.Run(context.Background()))

	got := map[string]*bundlev1.Package{}
	for range 2 {
		p := <-out
		got[p.Name] = p
	}
	require.Len(t, got, 2)
	require.Contains(t, got, "application/secret/foo")
	require.Contains(t, got, "application/secret/bar")
}

func Test_Exporter_Run_Errors(t *testing.T) {
	t.Run("list failure", func(t *testing.T) {
		svc := &fakeKV{listErr: map[string]error{"application/secret": errors.New("boom")}}
		op := Exporter(svc, "application/secret", make(chan *bundlev1.Package, 1), false, 1, false)
		require.Error(t, op.Run(context.Background()))
	})

	t.Run("unexpected read failure", func(t *testing.T) {
		svc := &fakeKV{readAll: errors.New("boom")}
		op := Exporter(svc, "application/secret/foo", make(chan *bundlev1.Package, 1), false, 1, false)
		require.Error(t, op.Run(context.Background()))
	})

	t.Run("no data is masked", func(t *testing.T) {
		svc := &fakeKV{readAll: kv.ErrNoData}
		out := make(chan *bundlev1.Package, 1)
		op := Exporter(svc, "application/secret/foo", out, false, 1, false)
		require.NoError(t, op.Run(context.Background()))
		select {
		case <-out:
			t.Fatal("no data must not emit a package")
		default:
		}
	})

	t.Run("path not found is masked", func(t *testing.T) {
		svc := &fakeKV{readAll: kv.ErrPathNotFound}
		out := make(chan *bundlev1.Package, 1)
		op := Exporter(svc, "application/secret/foo", out, false, 1, false)
		require.NoError(t, op.Run(context.Background()))
		select {
		case <-out:
			t.Fatal("missing path must not emit a package")
		default:
		}
	})

	t.Run("continue on error emits empty package", func(t *testing.T) {
		svc := &fakeKV{readAll: errors.New("boom")}
		out := make(chan *bundlev1.Package, 1)
		op := Exporter(svc, "application/secret/foo", out, false, 1, true)
		require.NoError(t, op.Run(context.Background()))

		p := <-out
		require.Empty(t, p.Secrets.Data)
	})

	t.Run("unpack failure", func(t *testing.T) {
		svc := &fakeKV{
			readData: map[string]kv.SecretData{
				"application/secret/foo": {"fn": func() {}},
			},
		}
		op := Exporter(svc, "application/secret/foo", make(chan *bundlev1.Package, 1), false, 1, false)
		require.Error(t, op.Run(context.Background()))
	})
}

func Test_Exporter_Run_Metadata(t *testing.T) {
	svc := &fakeKV{
		lists: map[string][]string{
			"application/secret": {"labels", "warnings", "nilmeta"},
		},
		readData: map[string]kv.SecretData{
			"application/secret/labels": {
				"key":                                  "value",
				kv.VaultMetadataDataKey:                map[string]any{"created_by": "token"},
				legacyBundleMetadataPrefix + "#labels": `{"env":"prod"}`,
				legacyBundleMetadataPrefix + "#annotations": "not-json",
				legacyBundleMetadataPrefix + "#unknown":     "whatever",
			},
			"application/secret/warnings": {
				kv.VaultMetadataDataKey: "not-a-map",
			},
			"application/secret/nilmeta": {
				"key": "value",
			},
		},
		readMeta: map[string]kv.SecretMetadata{
			"application/secret/labels": {
				"version":         int64(3),
				"custom_metadata": map[string]any{"team": "platform"},
			},
			"application/secret/warnings": {
				"version":         "abc",
				"custom_metadata": "not-a-map",
			},
			"application/secret/nilmeta": {
				"custom_metadata": nil,
			},
		},
	}

	out := make(chan *bundlev1.Package, 3)
	op := Exporter(svc, "application/secret", out, true, 2, false)
	require.NoError(t, op.Run(context.Background()))

	pkgs := map[string]*bundlev1.Package{}
	for range 3 {
		p := <-out
		pkgs[p.Name] = p
	}
	require.Len(t, pkgs, 3)

	labels := pkgs["application/secret/labels"]
	require.Equal(t, uint32(3), labels.Secrets.Version)
	require.Equal(t, map[string]string{"env": "prod"}, labels.Labels)
	require.Equal(t, map[string]string{"created_by": "token", "team": "platform"}, labels.Annotations)
	require.Len(t, labels.Secrets.Data, 1)
	require.Equal(t, "key", labels.Secrets.Data[0].Key)

	warnings := pkgs["application/secret/warnings"]
	require.Equal(t, uint32(0), warnings.Secrets.Version)
	require.Empty(t, warnings.Labels)
	require.Empty(t, warnings.Annotations)
	require.Empty(t, warnings.Secrets.Data)

	nilmeta := pkgs["application/secret/nilmeta"]
	require.Empty(t, nilmeta.Labels)
	require.Empty(t, nilmeta.Annotations)
	require.Len(t, nilmeta.Secrets.Data, 1)
}
