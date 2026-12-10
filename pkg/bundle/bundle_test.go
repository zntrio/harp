// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package bundle

import (
	"bytes"
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/golang/protobuf/ptypes/wrappers"
	"github.com/stretchr/testify/assert"
	"google.golang.org/protobuf/proto"

	bundlev1 "zntr.io/harp/v2/api/gen/go/harp/bundle/v1"
	containerv1 "zntr.io/harp/v2/api/gen/go/harp/container/v1"
	"zntr.io/harp/v2/pkg/bundle/compare"
	"zntr.io/harp/v2/pkg/bundle/hcl"
	"zntr.io/harp/v2/pkg/bundle/secret"
	"zntr.io/harp/v2/pkg/sdk/value"
)

// errWriter fails every write.
type errWriter struct{}

func (errWriter) Write([]byte) (int, error) { return 0, errors.New("boom") }

// echoTransformer returns a copy of its input, so that memguard's wiping of
// the original buffer does not corrupt the stored value.
type echoTransformer struct{}

func (echoTransformer) To(ctx context.Context, input []byte) ([]byte, error) {
	out := make([]byte, len(input))
	copy(out, input)
	return out, nil
}

func (echoTransformer) From(ctx context.Context, input []byte) ([]byte, error) {
	out := make([]byte, len(input))
	copy(out, input)
	return out, nil
}

// gapBundle returns a bundle with one package and one packed secret.
func gapBundle() *bundlev1.Bundle {
	return &bundlev1.Bundle{
		Packages: []*bundlev1.Package{
			{
				Name: "pkg/app",
				Secrets: &bundlev1.SecretChain{
					Data: []*bundlev1.KV{
						{Key: "key1", Type: "string", Value: secret.MustPack("value1")},
					},
				},
			},
		},
	}
}

// brokenBundle returns a bundle whose secret value is not valid ASN.1.
func brokenBundle() *bundlev1.Bundle {
	return &bundlev1.Bundle{
		Packages: []*bundlev1.Package{
			{
				Name: "pkg/app",
				Secrets: &bundlev1.SecretChain{
					Data: []*bundlev1.KV{{Key: "k", Value: []byte{0xFF, 0xFF}}},
				},
			},
		},
	}
}

// -----------------------------------------------------------------------------
// builders.go
// -----------------------------------------------------------------------------

func TestFromOpLog_Gaps(t *testing.T) {
	t.Run("secret add", func(t *testing.T) {
		b, err := FromOpLog(compare.OpLog{
			{Type: "secret", Operation: compare.Add, Path: "pkg/app#key1", Value: "v1"},
		})
		assert.NoError(t, err)
		assert.Len(t, b.Packages, 1)
		assert.Equal(t, "pkg/app", b.Packages[0].Name)
		assert.Len(t, b.Packages[0].Secrets.Data, 1)
	})

	t.Run("secret replace", func(t *testing.T) {
		b, err := FromOpLog(compare.OpLog{
			{Type: "secret", Operation: compare.Replace, Path: "pkg/app#key1", Value: "v1"},
		})
		assert.NoError(t, err)
		assert.Len(t, b.Packages, 1)
	})

	t.Run("package operation ignored", func(t *testing.T) {
		b, err := FromOpLog(compare.OpLog{
			{Type: "package", Operation: compare.Add, Path: "pkg/app"},
		})
		assert.NoError(t, err)
		assert.Empty(t, b.Packages)
	})

	t.Run("secret remove ignored", func(t *testing.T) {
		b, err := FromOpLog(compare.OpLog{
			{Type: "secret", Operation: compare.Remove, Path: "pkg/app#key1"},
		})
		assert.NoError(t, err)
		assert.Len(t, b.Packages, 1)
	})

	t.Run("unknown type", func(t *testing.T) {
		_, err := FromOpLog(compare.OpLog{
			{Type: "unknown", Operation: compare.Add, Path: "x"},
		})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unknown oplog type")
	})
}

func TestFromMap_Gaps(t *testing.T) {
	t.Run("nil map", func(t *testing.T) {
		_, err := FromMap(nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "nil map")
	})

	t.Run("valid", func(t *testing.T) {
		b, err := FromMap(map[string]KV{"pkg/app": {"key1": "value1"}})
		assert.NoError(t, err)
		assert.Len(t, b.Packages, 1)
		assert.Equal(t, "pkg/app", b.Packages[0].Name)
	})

	t.Run("pack error", func(t *testing.T) {
		_, err := FromMap(map[string]KV{"pkg/app": {"key1": make(chan int)}})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to pack secret value")
	})
}

func TestFromHCL_Gaps(t *testing.T) {
	t.Run("nil", func(t *testing.T) {
		_, err := FromHCL(nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "nil hcl object")
	})

	t.Run("valid", func(t *testing.T) {
		cfg := &hcl.Config{
			Annotations: map[string]string{"a": "b"},
			Labels:      map[string]string{"l": "m"},
			Packages: []hcl.Package{
				{Path: "pkg/app", Secrets: map[string]string{"key1": "value1"}},
			},
		}
		b, err := FromHCL(cfg)
		assert.NoError(t, err)
		assert.Len(t, b.Packages, 1)
		assert.Equal(t, "pkg/app", b.Packages[0].Name)
	})
}

// -----------------------------------------------------------------------------
// bundle.go
// -----------------------------------------------------------------------------

func TestAnnotate_Labelize(t *testing.T) {
	t.Run("annotate new key", func(t *testing.T) {
		p := &bundlev1.Package{}
		Annotate(p, "k", "v")
		assert.Equal(t, "v", p.GetAnnotations()["k"])
	})

	t.Run("annotate existing key is a no-op", func(t *testing.T) {
		p := &bundlev1.Package{Annotations: map[string]string{"k": "original"}}
		Annotate(p, "k", "v")
		assert.Equal(t, "original", p.GetAnnotations()["k"])
	})

	t.Run("labelize new key", func(t *testing.T) {
		p := &bundlev1.Package{}
		Labelize(p, "k", "v")
		assert.Equal(t, "v", p.GetLabels()["k"])
	})

	t.Run("labelize existing key is a no-op", func(t *testing.T) {
		p := &bundlev1.Package{Labels: map[string]string{"k": "original"}}
		Labelize(p, "k", "v")
		assert.Equal(t, "original", p.GetLabels()["k"])
	})
}

func TestTree_Gaps(t *testing.T) {
	t.Run("nil bundle", func(t *testing.T) {
		_, _, err := Tree(nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "nil bundle")
	})

	t.Run("valid", func(t *testing.T) {
		tree, stats, err := Tree(gapBundle())
		assert.NoError(t, err)
		assert.NotNil(t, tree)
		assert.NotNil(t, stats)
		assert.Equal(t, uint32(1), stats.PackageCount)
		assert.Equal(t, uint32(1), stats.SecretCount)
	})
}

func TestPaths_Gaps(t *testing.T) {
	t.Run("nil bundle", func(t *testing.T) {
		_, err := Paths(nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "nil bundle")
	})

	t.Run("sorted", func(t *testing.T) {
		b := &bundlev1.Bundle{Packages: []*bundlev1.Package{{Name: "zzz"}, {Name: "aaa"}}}
		paths, err := Paths(b)
		assert.NoError(t, err)
		assert.Equal(t, []string{"aaa", "zzz"}, paths)
	})
}

func TestSecretReader_Gaps(t *testing.T) {
	reader := SecretReader(gapBundle())
	out, err := reader("pkg/app")
	assert.NoError(t, err)
	assert.Equal(t, "value1", out["key1"])
}

// -----------------------------------------------------------------------------
// codec.go
// -----------------------------------------------------------------------------

func TestLoad_Gaps(t *testing.T) {
	t.Run("nil reader", func(t *testing.T) {
		_, err := Load(nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "nil reader")
	})

	t.Run("invalid content", func(t *testing.T) {
		_, err := Load(bytes.NewReader([]byte{0xFF, 0xFF, 0xFF}))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to decode bundle content")
	})

	t.Run("round trip", func(t *testing.T) {
		buf := &bytes.Buffer{}
		assert.NoError(t, Dump(buf, gapBundle()))
		loaded, err := Load(bytes.NewReader(buf.Bytes()))
		assert.NoError(t, err)
		assert.NotNil(t, loaded)
	})

	t.Run("invalid merkle root", func(t *testing.T) {
		b := gapBundle()
		b.MerkleTreeRoot = []byte("bogus")
		payload, err := proto.Marshal(b)
		assert.NoError(t, err)
		_, err = Load(bytes.NewReader(payload))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid merkle tree root")
	})
}

func TestDump_Gaps(t *testing.T) {
	t.Run("nil writer", func(t *testing.T) {
		err := Dump(nil, gapBundle())
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "nil writer")
	})

	t.Run("nil bundle", func(t *testing.T) {
		err := Dump(&bytes.Buffer{}, nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "nil bundle")
	})

	t.Run("write error", func(t *testing.T) {
		err := Dump(errWriter{}, gapBundle())
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to write serialized Bundle")
	})
}

func TestRead_Gaps(t *testing.T) {
	t.Run("nil bundle", func(t *testing.T) {
		_, err := Read(nil, "pkg/app")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "nil bundle")
	})

	t.Run("empty path", func(t *testing.T) {
		_, err := Read(gapBundle(), "")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "empty path")
	})

	t.Run("not found", func(t *testing.T) {
		_, err := Read(gapBundle(), "missing")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to lookup secret")
	})

	t.Run("valid", func(t *testing.T) {
		out, err := Read(gapBundle(), "pkg/app")
		assert.NoError(t, err)
		assert.Equal(t, "value1", out["key1"])
	})

	t.Run("unpack error", func(t *testing.T) {
		_, err := Read(brokenBundle(), "pkg/app")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to unpack secret value")
	})
}

func TestAsProtoJSON_Gaps(t *testing.T) {
	t.Run("nil writer", func(t *testing.T) {
		err := AsProtoJSON(nil, gapBundle())
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "nil writer")
	})

	t.Run("nil bundle", func(t *testing.T) {
		err := AsProtoJSON(&bytes.Buffer{}, nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "nil bundle")
	})

	t.Run("valid", func(t *testing.T) {
		buf := &bytes.Buffer{}
		assert.NoError(t, AsProtoJSON(buf, gapBundle()))
		assert.Contains(t, buf.String(), "pkg/app")
	})

	t.Run("unpack error", func(t *testing.T) {
		err := AsProtoJSON(&bytes.Buffer{}, brokenBundle())
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to unpack")
	})
}

func TestAsMap_Gaps(t *testing.T) {
	t.Run("nil bundle", func(t *testing.T) {
		_, err := AsMap(nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "nil bundle")
	})

	t.Run("unlocked package", func(t *testing.T) {
		out, err := AsMap(gapBundle())
		assert.NoError(t, err)
		assert.NotNil(t, out["pkg/app"])
	})

	t.Run("locked package", func(t *testing.T) {
		b := gapBundle()
		b.Packages[0].Secrets.Locked = &wrappers.BytesValue{Value: []byte("locked")}
		out, err := AsMap(b)
		assert.NoError(t, err)
		m, ok := out["pkg/app"].(KV)
		assert.True(t, ok)
		assert.Equal(t, packageEncryptedValueType, m["@type"])
	})
}

func TestAsMetadataMap_Gaps(t *testing.T) {
	t.Run("nil bundle", func(t *testing.T) {
		_, err := AsMetadataMap(nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "nil bundle")
	})

	t.Run("valid", func(t *testing.T) {
		b := &bundlev1.Bundle{
			Annotations: map[string]string{"a": "b"},
			Labels:      map[string]string{"l": "m"},
			Packages: []*bundlev1.Package{
				{
					Name:        "pkg/app",
					Annotations: map[string]string{"pa": "pb"},
					Labels:      map[string]string{"pl": "pm"},
				},
			},
		}
		out, err := AsMetadataMap(b)
		assert.NoError(t, err)
		assert.NotNil(t, out[bundleAnnotationsKey])
		assert.NotNil(t, out[bundleLabelsKey])
		assert.NotNil(t, out["pkg/app"])
	})
}

// -----------------------------------------------------------------------------
// container.go
// -----------------------------------------------------------------------------

func TestToContainer_Gaps(t *testing.T) {
	t.Run("nil bundle", func(t *testing.T) {
		_, err := ToContainer(nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "nil bundle")
	})

	t.Run("valid", func(t *testing.T) {
		c, err := ToContainer(gapBundle())
		assert.NoError(t, err)
		assert.NotNil(t, c)
		assert.Equal(t, "gzip", c.Headers.ContentEncoding)
		assert.Equal(t, bundleContentType, c.Headers.ContentType)
	})
}

func TestFromContainer_Gaps(t *testing.T) {
	t.Run("nil container", func(t *testing.T) {
		_, err := FromContainer(nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "nil container")
	})

	t.Run("nil headers", func(t *testing.T) {
		_, err := FromContainer(&containerv1.Container{})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "nil container headers")
	})

	t.Run("invalid content type", func(t *testing.T) {
		c := &containerv1.Container{Headers: &containerv1.Header{ContentType: "wrong", ContentEncoding: "gzip"}}
		_, err := FromContainer(c)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid content type")
	})

	t.Run("invalid content encoding", func(t *testing.T) {
		c := &containerv1.Container{Headers: &containerv1.Header{ContentType: bundleContentType, ContentEncoding: "wrong"}}
		_, err := FromContainer(c)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid content encoding")
	})

	t.Run("invalid gzip", func(t *testing.T) {
		c := &containerv1.Container{
			Headers: &containerv1.Header{ContentType: bundleContentType, ContentEncoding: "gzip"},
			Raw:     []byte{0xFF, 0xFF},
		}
		_, err := FromContainer(c)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to initialize compression reader")
	})

	t.Run("round trip", func(t *testing.T) {
		c, err := ToContainer(gapBundle())
		assert.NoError(t, err)
		b, err := FromContainer(c)
		assert.NoError(t, err)
		assert.NotNil(t, b)
	})
}

func TestToContainerWriter_Gaps(t *testing.T) {
	t.Run("nil writer", func(t *testing.T) {
		err := ToContainerWriter(nil, gapBundle())
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "nil writer")
	})

	t.Run("nil bundle", func(t *testing.T) {
		err := ToContainerWriter(&bytes.Buffer{}, nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "nil bundle")
	})

	t.Run("valid", func(t *testing.T) {
		buf := &bytes.Buffer{}
		assert.NoError(t, ToContainerWriter(buf, gapBundle()))
		assert.NotEmpty(t, buf.Bytes())
	})
}

func TestFromContainerReader_Gaps(t *testing.T) {
	t.Run("nil reader", func(t *testing.T) {
		_, err := FromContainerReader(nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "nil reader")
	})

	t.Run("invalid container", func(t *testing.T) {
		_, err := FromContainerReader(bytes.NewReader([]byte{0xFF, 0xFF, 0xFF}))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to load Bundle")
	})

	t.Run("round trip", func(t *testing.T) {
		buf := &bytes.Buffer{}
		assert.NoError(t, ToContainerWriter(buf, gapBundle()))
		b, err := FromContainerReader(bytes.NewReader(buf.Bytes()))
		assert.NoError(t, err)
		assert.NotNil(t, b)
	})
}

// -----------------------------------------------------------------------------
// encryption.go
// -----------------------------------------------------------------------------

func TestLock_Gaps(t *testing.T) {
	ctx := context.Background()

	t.Run("nil bundle", func(t *testing.T) {
		err := Lock(ctx, nil, &mockedTransformer{})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "nil bundle")
	})

	t.Run("nil transformer", func(t *testing.T) {
		err := Lock(ctx, gapBundle(), nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "nil transformer")
	})

	t.Run("valid", func(t *testing.T) {
		b := gapBundle()
		assert.NoError(t, Lock(ctx, b, &mockedTransformer{}))
		assert.NotNil(t, b.Packages[0].Secrets.Locked)
		assert.Nil(t, b.Packages[0].Secrets.Data)
	})

	t.Run("transformer error", func(t *testing.T) {
		err := Lock(ctx, gapBundle(), &mockedTransformer{err: errors.New("boom")})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to apply secret transformer")
	})

	t.Run("unpack error", func(t *testing.T) {
		err := Lock(ctx, brokenBundle(), &mockedTransformer{})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to load secret value")
	})
}

func TestUnLock_Gaps(t *testing.T) {
	ctx := context.Background()

	t.Run("nil bundle", func(t *testing.T) {
		err := UnLock(ctx, nil, []value.Transformer{&mockedTransformer{}}, false)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "nil bundle")
	})

	t.Run("empty transformers", func(t *testing.T) {
		err := UnLock(ctx, gapBundle(), nil, false)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "empty transformer list")
	})

	t.Run("round trip", func(t *testing.T) {
		b := gapBundle()
		assert.NoError(t, Lock(ctx, b, echoTransformer{}))
		assert.NoError(t, UnLock(ctx, b, []value.Transformer{echoTransformer{}}, false))
		assert.Nil(t, b.Packages[0].Secrets.Locked)
		assert.NotNil(t, b.Packages[0].Secrets.Data)
	})

	t.Run("not decryptable returns error", func(t *testing.T) {
		b := gapBundle()
		assert.NoError(t, Lock(ctx, b, &mockedTransformer{}))
		err := UnLock(ctx, b, []value.Transformer{&mockedTransformer{err: errors.New("boom")}}, false)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to transform")
	})

	t.Run("not decryptable skipped", func(t *testing.T) {
		b := gapBundle()
		assert.NoError(t, Lock(ctx, b, &mockedTransformer{}))
		assert.NoError(t, UnLock(ctx, b, []value.Transformer{&mockedTransformer{err: errors.New("boom")}}, true))
	})

	t.Run("unlocked package skipped", func(t *testing.T) {
		b := gapBundle()
		assert.NoError(t, UnLock(ctx, b, []value.Transformer{&mockedTransformer{}}, false))
	})
}

// -----------------------------------------------------------------------------
// kv.go
// -----------------------------------------------------------------------------

func TestKV_Glob_Get(t *testing.T) {
	kv := KV{"a.txt": "A", "b.log": "B", "dir/c.txt": "C"}

	t.Run("glob match", func(t *testing.T) {
		out := kv.Glob("*.txt")
		assert.Contains(t, out, "a.txt")
		assert.NotContains(t, out, "b.log")
	})

	t.Run("glob invalid pattern falls back to all", func(t *testing.T) {
		out := kv.Glob("[")
		assert.Len(t, out, 3)
	})

	t.Run("get existing", func(t *testing.T) {
		assert.Equal(t, "A", kv.Get("a.txt"))
	})

	t.Run("get missing returns empty KV", func(t *testing.T) {
		assert.Equal(t, KV{}, kv.Get("missing"))
	})
}

func TestAsSecretMap_Gaps(t *testing.T) {
	t.Run("nil package", func(t *testing.T) {
		_, err := AsSecretMap(nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "nil package")
	})

	t.Run("valid", func(t *testing.T) {
		p := &bundlev1.Package{
			Name:    "pkg/app",
			Secrets: &bundlev1.SecretChain{Data: []*bundlev1.KV{{Key: "k", Value: secret.MustPack("v")}}},
		}
		out, err := AsSecretMap(p)
		assert.NoError(t, err)
		assert.Equal(t, "v", out["k"])
	})

	t.Run("unpack error", func(t *testing.T) {
		p := &bundlev1.Package{
			Name:    "pkg/app",
			Secrets: &bundlev1.SecretChain{Data: []*bundlev1.KV{{Key: "k", Value: []byte{0xFF, 0xFF}}}},
		}
		_, err := AsSecretMap(p)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to unpack")
	})
}

func TestFromSecretMap_Gaps(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		out, err := FromSecretMap(KV{"k": "v"})
		assert.NoError(t, err)
		assert.Len(t, out, 1)
		assert.Equal(t, "k", out[0].Key)
	})

	t.Run("pack error", func(t *testing.T) {
		_, err := FromSecretMap(KV{"k": make(chan int)})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to pack secret value")
	})
}

// -----------------------------------------------------------------------------
// lint.go
// -----------------------------------------------------------------------------

func TestJSONSchema_Gaps(t *testing.T) {
	assert.NotEmpty(t, JSONSchema())
}

func TestLint_Gaps(t *testing.T) {
	t.Run("nil reader", func(t *testing.T) {
		_, err := Lint(nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "reader is nil")
	})

	t.Run("valid bundle", func(t *testing.T) {
		data, err := os.ReadFile("../../test/fixtures/bundles/complete.json")
		assert.NoError(t, err)
		errs, err := Lint(bytes.NewReader(data))
		assert.NoError(t, err)
		assert.Nil(t, errs)
	})

	t.Run("invalid bundle", func(t *testing.T) {
		// A JSON array is valid YAML/JSON but violates the bundle object schema.
		errs, err := Lint(strings.NewReader(`[1, 2, 3]`))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "bundle not valid")
		assert.NotNil(t, errs)
	})
}
