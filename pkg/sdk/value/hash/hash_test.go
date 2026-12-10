// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package hash

import (
	"encoding/hex"
	"errors"
	"sort"
	"strings"
	"testing"
)

func Test_NewHasher(t *testing.T) {
	// Drive off the algorithms actually available in this build, which vary by
	// crypto policy (e.g. FIPS-restricted registries expose only a subset).
	algorithms := SupportedAlgorithms()
	if len(algorithms) == 0 {
		t.Fatal("expected at least one available algorithm")
	}
	for _, algo := range algorithms {
		t.Run(algo, func(t *testing.T) {
			h, err := NewHasher(algo)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if h == nil || h.Size() == 0 {
				t.Fatal("expected a hasher with a non-zero size")
			}
		})
	}
}

func Test_NewHasher_Normalization(t *testing.T) {
	algorithms := SupportedAlgorithms()
	if len(algorithms) == 0 {
		t.Skip("no algorithms available")
	}
	upper := "  " + strings.ToUpper(algorithms[0]) + "  "
	if _, err := NewHasher(upper); err != nil {
		t.Fatalf("unexpected error for %q: %v", upper, err)
	}
}

func Test_NewHasher_Unknown(t *testing.T) {
	if _, err := NewHasher("rot13"); err == nil ||
		!strings.Contains(err.Error(), "unsupported hash algorithm") {
		t.Fatalf("expected unsupported algorithm error, got %v", err)
	}
}

func Test_SupportedAlgorithms(t *testing.T) {
	algorithms := SupportedAlgorithms()
	if len(algorithms) == 0 {
		t.Fatal("expected at least one algorithm")
	}
	if !sort.StringsAreSorted(algorithms) {
		t.Fatal("expected algorithms to be sorted")
	}
}

func Test_NewMultiHash(t *testing.T) {
	data := []byte("hello")
	algorithms := SupportedAlgorithms()
	if len(algorithms) == 0 {
		t.Skip("no algorithms available")
	}

	res, err := NewMultiHash(strings.NewReader(string(data)), algorithms...)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res) != len(algorithms) {
		t.Fatalf("expected %d digests, got %d", len(algorithms), len(res))
	}
	for _, algo := range algorithms {
		h, err := NewHasher(algo)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		digest, ok := res[algo]
		if !ok {
			t.Fatalf("missing digest for %q", algo)
		}
		raw, err := hex.DecodeString(digest)
		if err != nil {
			t.Fatalf("digest for %q is not hex: %v", algo, err)
		}
		if len(raw) != h.Size() {
			t.Fatalf("digest for %q has length %d, want %d", algo, len(raw), h.Size())
		}
	}

	// When sha256 is available, pin its digest to a known value.
	if _, ok := res["sha256"]; ok {
		const wantSHA256 = "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824"
		if res["sha256"] != wantSHA256 {
			t.Fatalf("sha256 = %s, want %s", res["sha256"], wantSHA256)
		}
	}
}

type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, errors.New("boom") }

func Test_NewMultiHash_UnknownAlgorithm(t *testing.T) {
	if _, err := NewMultiHash(strings.NewReader("x"), "rot13"); err == nil ||
		!strings.Contains(err.Error(), "unable to initialize") {
		t.Fatalf("expected init error, got %v", err)
	}
}

func Test_NewMultiHash_CopyError(t *testing.T) {
	if _, err := NewMultiHash(errReader{}, "sha256"); err == nil {
		t.Fatal("expected a copy error")
	}
}
