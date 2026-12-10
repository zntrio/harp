// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package secretbuilder

import (
	"testing"

	"google.golang.org/protobuf/proto"

	bundlev1 "zntr.io/harp/v2/api/gen/go/harp/bundle/v1"
	"zntr.io/harp/v2/pkg/template/engine"
)

func FuzzVisit(f *testing.F) {
	// Making sure Visit never panics
	seed, err := proto.Marshal(&bundlev1.Template{
		ApiVersion: "harp.zntr.io/v2",
		Kind:       "BundleTemplate",
		Spec: &bundlev1.TemplateSpec{
			Selector: &bundlev1.Selector{
				Quality:   "production",
				Product:   "harp",
				Version:   "v1.0.0",
				Platform:  "test",
				Component: "cli",
			},
			Namespaces: &bundlev1.Namespaces{},
		},
	})
	if err != nil {
		panic(err)
	}

	f.Add(seed)
	f.Fuzz(func(t *testing.T, tmplB []byte) {
		var tmpl bundlev1.Template

		// Prepare arguments
		if err := proto.Unmarshal(tmplB, &tmpl); err != nil {
			return
		}

		v := New(&bundlev1.Bundle{}, engine.NewContext())

		// Execute
		v.Visit(&tmpl)
	})
}
