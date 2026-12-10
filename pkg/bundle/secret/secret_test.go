// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package secret

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func Test_MustPack(t *testing.T) {
	t.Run("round-trip equals Pack", func(t *testing.T) {
		want, err := Pack("foo")
		if err != nil {
			t.Fatalf("Pack failed: %v", err)
		}
		got := MustPack("foo")
		if diff := cmp.Diff(got, want); diff != "" {
			t.Errorf("MustPack():\n-got/+want\ndiff %s", diff)
		}
	})

	t.Run("panics on pack error", func(t *testing.T) {
		defer func() {
			r := recover()
			if r == nil {
				t.Fatal("MustPack did not panic on unsupported value")
			}
			if _, ok := r.(error); !ok {
				t.Fatalf("panic value is not an error: %T", r)
			}
		}()
		// map[any]any has no ASN.1 mapping, so Pack fails.
		MustPack(map[any]any{})
	})
}

func Test_Unpack_WrongVersion(t *testing.T) {
	// Hand-crafted DER: SEQUENCE { INTEGER 2, OCTET STRING "foo" }.
	// The version element is 2, not the supported formatVersion (1).
	in := []byte{
		0x30, 0x07, // SEQUENCE, 7 bytes
		0x02, 0x01, 0x02, // INTEGER 2
		0x0C, 0x03, 'f', 'o', 'o', // OCTET STRING "foo"
	}

	err := Unpack(in, new(any))
	if err == nil {
		t.Fatal("Unpack succeeded on wrong version, want error")
	}
	if !strings.Contains(err.Error(), "unexpected packed version") {
		t.Errorf("Unpack() error = %q, want message to report version mismatch", err)
	}
}

func Test_Unpack_ValueDecodeError(t *testing.T) {
	// Pack a string payload, then decode into an incompatible type:
	// the version parses, but the value does not match the target type.
	in, err := Pack("foo")
	if err != nil {
		t.Fatalf("Pack failed: %v", err)
	}

	err = Unpack(in, new(int))
	if err == nil {
		t.Fatal("Unpack succeeded with mismatched output type, want error")
	}
	if !strings.Contains(err.Error(), "unable to upack secret value") {
		t.Errorf("Unpack() error = %q, want message to report unpacking failure", err)
	}
}
