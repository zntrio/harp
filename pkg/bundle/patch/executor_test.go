// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package patch

import (
	"context"
	"testing"

	"google.golang.org/protobuf/proto"

	bundlev1 "zntr.io/harp/v2/api/gen/go/harp/bundle/v1"
)

func Fuzz_executeRule(f *testing.F) {
	// Making sure executeRule never panics
	values := map[string]any{}
	p := bundlev1.Package{
		Name: "foo",
		Secrets: &bundlev1.SecretChain{
			Data: []*bundlev1.KV{
				{
					Key:   "k1",
					Value: []byte("v1"),
				},
			},
		},
	}

	seed, err := proto.Marshal(&bundlev1.PatchRule{
		Package:  &bundlev1.PatchPackage{},
		Selector: &bundlev1.PatchSelector{},
	})
	if err != nil {
		panic(err)
	}

	f.Add(seed)
	f.Fuzz(func(t *testing.T, ruleB []byte) {
		var rule bundlev1.PatchRule

		// Prepare arguments
		if err := proto.Unmarshal(ruleB, &rule); err != nil {
			return
		}

		// Execute
		executeRule(context.Background(), &rule, &p, values)
	})
}

func Fuzz_compileSelector(f *testing.F) {
	// Making sure compileSelector never panics
	values := map[string]any{}

	seed, err := proto.Marshal(&bundlev1.PatchSelector{})
	if err != nil {
		panic(err)
	}

	f.Add(seed)
	f.Fuzz(func(t *testing.T, selB []byte) {
		var sel bundlev1.PatchSelector

		// Prepare arguments
		if err := proto.Unmarshal(selB, &sel); err != nil {
			return
		}

		// Execute
		compileSelector(context.Background(), &sel, values)
	})
}

func Fuzz_applyPackagePatch(f *testing.F) {
	// Making sure applyPackagePatch never panics
	values := map[string]any{}
	p := bundlev1.Package{
		Name: "foo",
		Secrets: &bundlev1.SecretChain{
			Data: []*bundlev1.KV{
				{
					Key:   "k1",
					Value: []byte("v1"),
				},
			},
		},
	}

	seed, err := proto.Marshal(&bundlev1.PatchPackage{})
	if err != nil {
		panic(err)
	}

	f.Add(seed)
	f.Fuzz(func(t *testing.T, pkgB []byte) {
		var pkgPatch bundlev1.PatchPackage

		// Prepare arguments
		if err := proto.Unmarshal(pkgB, &pkgPatch); err != nil {
			return
		}

		// Execute
		applyPackagePatch(&p, &pkgPatch, values)
	})
}

func Fuzz_applySecretPatch(f *testing.F) {
	// Making sure applySecretPatch never panics
	values := map[string]any{
		"foo": "test",
	}

	secretsSeed, err := proto.Marshal(&bundlev1.SecretChain{
		Data: []*bundlev1.KV{
			{
				Key:   "k1",
				Value: []byte("v1"),
			},
		},
	})
	if err != nil {
		panic(err)
	}

	opSeed, err := proto.Marshal(&bundlev1.PatchSecret{})
	if err != nil {
		panic(err)
	}

	f.Add(secretsSeed, opSeed)
	f.Fuzz(func(t *testing.T, secretsB, opB []byte) {
		var (
			secrets bundlev1.SecretChain
			op      bundlev1.PatchSecret
		)

		// Prepare arguments
		if err := proto.Unmarshal(secretsB, &secrets); err != nil {
			return
		}
		if err := proto.Unmarshal(opB, &op); err != nil {
			return
		}

		// Execute
		applySecretPatch(&secrets, &op, values)
	})
}

func Fuzz_applySecretKVPatch(f *testing.F) {
	// Making sure applySecretKVPatch never panics
	values := map[string]any{}
	kv := []*bundlev1.KV{
		{
			Key:   "k1",
			Value: []byte("v1"),
		},
	}

	seed, err := proto.Marshal(&bundlev1.PatchOperation{
		Add:    map[string]string{},
		Remove: []string{},
		Update: map[string]string{},
	})
	if err != nil {
		panic(err)
	}

	f.Add(seed)
	f.Fuzz(func(t *testing.T, opB []byte) {
		var op bundlev1.PatchOperation

		// Prepare arguments
		if err := proto.Unmarshal(opB, &op); err != nil {
			return
		}

		// Execute
		applySecretKVPatch(kv, &op, values)
	})
}
