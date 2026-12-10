// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package bundle

import (
	"io"
	"testing"

	"google.golang.org/protobuf/proto"
	bundlev1 "zntr.io/harp/v2/api/gen/go/harp/bundle/v1"
	containerv1 "zntr.io/harp/v2/api/gen/go/harp/container/v1"
)

func FuzzToContainerWriter(f *testing.F) {
	// Making sure ToContainerWriter never panics
	seed, err := proto.Marshal(&bundlev1.Bundle{
		Packages: []*bundlev1.Package{
			{
				Name: "application/test",
			},
		},
	})
	if err != nil {
		panic(err)
	}

	f.Add(seed)
	f.Fuzz(func(t *testing.T, in []byte) {
		var b bundlev1.Bundle

		// Prepare arguments
		if err := proto.Unmarshal(in, &b); err != nil {
			return
		}

		// Execute
		ToContainerWriter(io.Discard, &b)
	})
}

func FuzzFromContainer(f *testing.F) {
	// Making sure FromContainer never panics
	seed, err := proto.Marshal(&containerv1.Container{
		Headers: &containerv1.Header{
			ContentEncoding: "gzip",
			ContentType:     bundleContentType,
		},
		Raw: []byte{0x1f, 0x8b, 0x08, 0x00},
	})
	if err != nil {
		panic(err)
	}

	f.Add(seed)
	f.Fuzz(func(t *testing.T, in []byte) {
		var c containerv1.Container

		// Prepare arguments
		if err := proto.Unmarshal(in, &c); err != nil {
			return
		}

		// Execute
		FromContainer(&c)
	})
}

func FuzzToContainer(f *testing.F) {
	// Making sure ToContainer never panics
	seed, err := proto.Marshal(&bundlev1.Bundle{
		Packages: []*bundlev1.Package{
			{
				Name: "application/test",
			},
		},
	})
	if err != nil {
		panic(err)
	}

	f.Add(seed)
	f.Fuzz(func(t *testing.T, in []byte) {
		var b bundlev1.Bundle

		// Prepare arguments
		if err := proto.Unmarshal(in, &b); err != nil {
			return
		}

		// Execute
		ToContainer(&b)
	})
}
