// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package container

import (
	"bytes"
	"encoding/hex"
	"io"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"google.golang.org/protobuf/proto"

	containerv1 "zntr.io/harp/v2/api/gen/go/harp/container/v1"
)

var (
	opt = cmp.FilterPath(
		func(p cmp.Path) bool {
			// Remove ignoring of the fields below once go-cmp is able to ignore generated fields.
			// See https://github.com/google/go-cmp/issues/153
			ignoreXXXCache :=
				p.String() == "XXX_sizecache" ||
					p.String() == "Headers.XXX_sizecache"
			return ignoreXXXCache
		}, cmp.Ignore())

	ignoreOpts = []cmp.Option{
		cmpopts.IgnoreUnexported(containerv1.Container{}),
		cmpopts.IgnoreUnexported(containerv1.Header{}),
		opt,
	}
)

// -----------------------------------------------------------------------------

func mustHexDecode(in string) []byte {
	out, err := hex.DecodeString(in)
	if err != nil {
		panic(err)
	}
	return out
}

func TestDump(t *testing.T) {
	type args struct {
		c *containerv1.Container
	}
	tests := []struct {
		name    string
		args    args
		wantW   []byte
		wantErr bool
	}{
		{
			name:    "nil",
			wantW:   nil,
			wantErr: true,
		},
		{
			name: "empty",
			args: args{
				c: &containerv1.Container{},
			},
			wantW:   mustHexDecode("53cb37010002"),
			wantErr: false,
		},
		{
			name: "not empty",
			args: args{
				c: &containerv1.Container{
					Headers: &containerv1.Header{
						ContentEncoding: "gzip",
						ContentType:     "harp.bundle.v1.Bundle",
					},
					Raw: []byte{0x00, 0x00},
				},
			},
			wantW:   mustHexDecode("53cb370100020a1d0a04677a69701215686172702e62756e646c652e76312e42756e646c6512020000"),
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := &bytes.Buffer{}
			if err := Dump(w, tt.args.c); (err != nil) != tt.wantErr {
				t.Errorf("Dump() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			gotW := w.Bytes()
			if diff := cmp.Diff(gotW, tt.wantW, ignoreOpts...); diff != "" {
				t.Errorf("Dump()\n-got/+want\ndiff %s", diff)
			}
		})
	}
}

func TestLoad(t *testing.T) {
	type args struct {
		r io.Reader
	}
	tests := []struct {
		name    string
		args    args
		want    *containerv1.Container
		wantErr bool
	}{
		{
			name:    "nil",
			want:    nil,
			wantErr: true,
		},
		{
			name: "invalid magic",
			args: args{
				r: bytes.NewReader(mustHexDecode("FFFFFFFF0001")),
			},
			want:    nil,
			wantErr: true,
		},
		{
			name: "invalid version",
			args: args{
				r: bytes.NewReader(mustHexDecode("53cb37010002")),
			},
			want:    nil,
			wantErr: true,
		},
		{
			name: "empty container",
			args: args{
				r: bytes.NewReader(mustHexDecode("53cb37010001")),
			},
			want:    nil,
			wantErr: true,
		},
		{
			name: "invalid container",
			args: args{
				r: bytes.NewReader(mustHexDecode("53cb370100010a")),
			},
			want:    nil,
			wantErr: true,
		},
		{
			name: "valid",
			args: args{
				r: bytes.NewReader(mustHexDecode("53cb370100020a1d0a04677a69701215686172702e62756e646c652e76312e42756e646c6512020000")),
			},
			want: &containerv1.Container{
				Headers: &containerv1.Header{
					ContentEncoding: "gzip",
					ContentType:     "harp.bundle.v1.Bundle",
				},
				Raw: []byte{0x00, 0x00},
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Load(tt.args.r)
			if (err != nil) != tt.wantErr {
				t.Errorf("Load() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if diff := cmp.Diff(got, tt.want, ignoreOpts...); diff != "" {
				t.Errorf("Load()\n-got/+want\ndiff %s", diff)
			}
		})
	}
}

// -----------------------------------------------------------------------------

func Fuzz_Load(f *testing.F) {
	// Making sure the function never panics
	var buf bytes.Buffer
	if err := Dump(&buf, &containerv1.Container{Raw: []byte{0x00, 0x00}}); err != nil {
		panic(err)
	}

	f.Add(buf.Bytes())
	f.Fuzz(func(t *testing.T, in []byte) {
		// Execute
		Load(bytes.NewReader(in))
	})
}

func Fuzz_Dump(f *testing.F) {
	// Making sure the function never panics
	seed, err := proto.Marshal(&containerv1.Container{Raw: []byte{0x00, 0x00}})
	if err != nil {
		panic(err)
	}

	f.Add(seed)
	f.Fuzz(func(t *testing.T, in []byte) {
		var input containerv1.Container

		// Prepare arguments
		if err := proto.Unmarshal(in, &input); err != nil {
			return
		}

		// Execute
		Dump(io.Discard, &input)
	})
}
