// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package pipeline

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	bundlev1 "zntr.io/harp/v2/api/gen/go/harp/bundle/v1"
	"zntr.io/harp/v2/pkg/bundle"
)

// errWriter fails every write.
type errWriter struct{}

func (errWriter) Write([]byte) (int, error) { return 0, errors.New("boom") }

// containerOf returns a secret container holding the given bundle.
func containerOf(t *testing.T, b *bundlev1.Bundle) *bytes.Buffer {
	t.Helper()
	buf := &bytes.Buffer{}
	assert.NoError(t, bundle.ToContainerWriter(buf, b))
	return buf
}

func Test_Run_Gaps(t *testing.T) {
	ctx := context.Background()

	t.Run("invalid input", func(t *testing.T) {
		err := Run(ctx, InputReader(strings.NewReader("not a container")))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to read bundle from stdin")
	})

	t.Run("valid without processor", func(t *testing.T) {
		in := containerOf(t, &bundlev1.Bundle{Packages: []*bundlev1.Package{{Name: "pkg"}}})
		out := &bytes.Buffer{}
		err := Run(ctx, InputReader(in), OutputWriter(out))
		assert.NoError(t, err)
		assert.NotEmpty(t, out.Bytes())
	})

	t.Run("file processor error", func(t *testing.T) {
		in := containerOf(t, &bundlev1.Bundle{})
		out := &bytes.Buffer{}
		err := Run(ctx,
			InputReader(in),
			OutputWriter(out),
			FileProcessor(func(Context, *bundlev1.Bundle) error { return errors.New("boom") }),
		)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "error during bundle processing")
	})

	t.Run("output disabled", func(t *testing.T) {
		in := containerOf(t, &bundlev1.Bundle{})
		err := Run(ctx, InputReader(in), OutputDisabled())
		assert.NoError(t, err)
	})

	t.Run("output write error", func(t *testing.T) {
		in := containerOf(t, &bundlev1.Bundle{})
		err := Run(ctx, InputReader(in), OutputWriter(errWriter{}))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to dump processed bundle content")
	})
}

func Test_Apply_Gaps(t *testing.T) {
	ctx := context.Background()

	t.Run("nil input", func(t *testing.T) {
		_, err := Apply(ctx, nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "error during bundle processing")
	})

	t.Run("valid without processor", func(t *testing.T) {
		b := &bundlev1.Bundle{Packages: []*bundlev1.Package{{Name: "pkg"}}}
		out, err := Apply(ctx, b)
		assert.NoError(t, err)
		assert.Equal(t, b, out)
	})

	t.Run("file processor called", func(t *testing.T) {
		b := &bundlev1.Bundle{}
		called := false
		out, err := Apply(ctx, b, FileProcessor(func(Context, *bundlev1.Bundle) error {
			called = true
			return nil
		}))
		assert.NoError(t, err)
		assert.True(t, called)
		assert.Equal(t, b, out)
	})

	t.Run("file processor error", func(t *testing.T) {
		b := &bundlev1.Bundle{}
		_, err := Apply(ctx, b, FileProcessor(func(Context, *bundlev1.Bundle) error {
			return errors.New("boom")
		}))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "error during bundle processing")
	})
}

func Test_defaultContext_Gaps(t *testing.T) {
	b := &bundlev1.Bundle{}
	p := &bundlev1.Package{}
	s := &bundlev1.SecretChain{}
	k := &bundlev1.KV{}
	c := &defaultContext{File: b, Package: p, Secret: s, KV: k}
	assert.Equal(t, b, c.GetFile())
	assert.Equal(t, p, c.GetPackage())
	assert.Equal(t, s, c.GetSecret())
	assert.Equal(t, k, c.GetKeyValue())
}

func Test_bundleVisitor_Gaps(t *testing.T) {
	ctx := context.Background()

	newVisitor := func(opts *Options) *bundleVisitor {
		if opts == nil {
			opts = &Options{}
		}
		return &bundleVisitor{ctx: ctx, opts: opts, position: &defaultContext{}}
	}

	t.Run("Error is nil initially", func(t *testing.T) {
		assert.NoError(t, newVisitor(nil).Error())
	})

	t.Run("VisitForFile nil", func(t *testing.T) {
		bv := newVisitor(nil)
		bv.VisitForFile(nil)
		assert.Error(t, bv.Error())
		assert.Contains(t, bv.Error().Error(), "nil file")
	})

	t.Run("VisitForPackage nil", func(t *testing.T) {
		bv := newVisitor(nil)
		bv.VisitForPackage(nil)
		assert.Error(t, bv.Error())
		assert.Contains(t, bv.Error().Error(), "nil package")
	})

	t.Run("VisitForChain nil", func(t *testing.T) {
		bv := newVisitor(nil)
		bv.VisitForChain(nil)
		assert.Error(t, bv.Error())
		assert.Contains(t, bv.Error().Error(), "nil secret chain")
	})

	t.Run("VisitForKV nil", func(t *testing.T) {
		bv := newVisitor(nil)
		bv.VisitForKV(nil)
		assert.Error(t, bv.Error())
		assert.Contains(t, bv.Error().Error(), "nil secret data")
	})

	t.Run("VisitForFile crawls packages", func(t *testing.T) {
		called := false
		bv := newVisitor(&Options{ppf: func(Context, *bundlev1.Package) error {
			called = true
			return nil
		}})
		bv.VisitForFile(&bundlev1.Bundle{Packages: []*bundlev1.Package{{Name: "pkg"}}})
		assert.True(t, called)
		assert.NoError(t, bv.Error())
	})

	t.Run("VisitForPackage calls ppf", func(t *testing.T) {
		called := false
		bv := newVisitor(&Options{ppf: func(Context, *bundlev1.Package) error {
			called = true
			return nil
		}})
		bv.VisitForPackage(&bundlev1.Package{Name: "pkg"})
		assert.True(t, called)
		assert.NoError(t, bv.Error())
	})

	t.Run("VisitForPackage crawls secrets", func(t *testing.T) {
		called := false
		bv := newVisitor(&Options{cpf: func(Context, *bundlev1.SecretChain) error {
			called = true
			return nil
		}})
		bv.VisitForPackage(&bundlev1.Package{Secrets: &bundlev1.SecretChain{}})
		assert.True(t, called)
		assert.NoError(t, bv.Error())
	})

	t.Run("VisitForChain calls cpf", func(t *testing.T) {
		called := false
		bv := newVisitor(&Options{cpf: func(Context, *bundlev1.SecretChain) error {
			called = true
			return nil
		}})
		bv.VisitForChain(&bundlev1.SecretChain{})
		assert.True(t, called)
		assert.NoError(t, bv.Error())
	})

	t.Run("VisitForChain crawls data", func(t *testing.T) {
		called := false
		bv := newVisitor(&Options{kpf: func(Context, *bundlev1.KV) error {
			called = true
			return nil
		}})
		bv.VisitForChain(&bundlev1.SecretChain{Data: []*bundlev1.KV{{Key: "k"}}})
		assert.True(t, called)
		assert.NoError(t, bv.Error())
	})

	t.Run("VisitForKV calls kpf", func(t *testing.T) {
		called := false
		bv := newVisitor(&Options{kpf: func(Context, *bundlev1.KV) error {
			called = true
			return nil
		}})
		bv.VisitForKV(&bundlev1.KV{})
		assert.True(t, called)
		assert.NoError(t, bv.Error())
	})

	t.Run("VisitForPackage processor error", func(t *testing.T) {
		bv := newVisitor(&Options{ppf: func(Context, *bundlev1.Package) error {
			return errors.New("boom")
		}})
		bv.VisitForPackage(&bundlev1.Package{})
		assert.Error(t, bv.Error())
	})
}

func Test_Options_Gaps(t *testing.T) {
	t.Run("InputReader", func(t *testing.T) {
		opts := &Options{}
		r := strings.NewReader("x")
		InputReader(r)(opts)
		assert.Equal(t, r, opts.input)
	})

	t.Run("OutputWriter", func(t *testing.T) {
		opts := &Options{}
		w := &bytes.Buffer{}
		OutputWriter(w)(opts)
		assert.Equal(t, w, opts.output)
	})

	t.Run("OutputDisabled", func(t *testing.T) {
		opts := &Options{}
		OutputDisabled()(opts)
		assert.True(t, opts.disableOutput)
	})

	t.Run("FileProcessor", func(t *testing.T) {
		opts := &Options{}
		FileProcessor(func(Context, *bundlev1.Bundle) error { return nil })(opts)
		assert.NotNil(t, opts.fpf)
	})

	t.Run("PackageProcessor", func(t *testing.T) {
		opts := &Options{}
		PackageProcessor(func(Context, *bundlev1.Package) error { return nil })(opts)
		assert.NotNil(t, opts.ppf)
	})

	t.Run("ChainProcessor", func(t *testing.T) {
		opts := &Options{}
		ChainProcessor(func(Context, *bundlev1.SecretChain) error { return nil })(opts)
		assert.NotNil(t, opts.cpf)
	})

	t.Run("KVProcessor", func(t *testing.T) {
		opts := &Options{}
		KVProcessor(func(Context, *bundlev1.KV) error { return nil })(opts)
		assert.NotNil(t, opts.kpf)
	})
}
