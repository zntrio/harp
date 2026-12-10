// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package rfc6979

import (
	"crypto/elliptic"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"math/big"
	"strings"
	"testing"
)

func TestGenerateSecret(t *testing.T) {
	q, _ := new(big.Int).SetString("4000000000000000000020108A2E0CC0D99F8A5EF", 16)
	x, _ := new(big.Int).SetString("09A4D6792295A7F730FC3F2B49CBC0F62E862272F", 16)
	hash, _ := hex.DecodeString("AF2BDBE1AA9B6EC1E2ADE1D694F41FC71A831D0268E9891562113D8A62ADD1BF")

	expected, _ := new(big.Int).SetString("23AF4074C90A02B3FE61D286D5C87F425E6BDD81B", 16)
	var actual *big.Int
	err := generateSecret(q, x, sha256.New, hash, func(k *big.Int) (bool, error) {
		actual = k
		return true, nil
	})
	if err != nil {
		t.Fatalf("generateSecret: %v", err)
	}

	if actual.Cmp(expected) != 0 {
		t.Errorf("Expected %x, got %x", expected, actual)
	}
}

type stubCurve struct{}

func (stubCurve) Params() *elliptic.CurveParams {
	return &elliptic.CurveParams{BitSize: 256, N: big.NewInt(7)}
}
func (stubCurve) IsOnCurve(x, y *big.Int) bool                     { return false }
func (stubCurve) Add(x1, y1, x2, y2 *big.Int) (*big.Int, *big.Int) { return nil, nil }
func (stubCurve) Double(x1, y1 *big.Int) (*big.Int, *big.Int)      { return nil, nil }
func (stubCurve) ScalarMult(x1, y1 *big.Int, s []byte) (*big.Int, *big.Int) {
	return nil, nil
}
func (stubCurve) ScalarBaseMult(s []byte) (*big.Int, *big.Int) { return nil, nil }

func Test_scalarBaseMult_Curves(t *testing.T) {
	scalar := []byte{1}
	for _, c := range []elliptic.Curve{elliptic.P224(), elliptic.P256(), elliptic.P384(), elliptic.P521()} {
		x, y, err := scalarBaseMult(c, scalar)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if x == nil || y == nil {
			t.Fatal("expected coordinates")
		}
	}
}

func Test_scalarBaseMult_Unsupported(t *testing.T) {
	if _, _, err := scalarBaseMult(stubCurve{}, []byte{1}); err == nil ||
		!strings.Contains(err.Error(), "unsupported curve") {
		t.Fatalf("expected unsupported curve error, got %v", err)
	}
}

func Test_hashToInt(t *testing.T) {
	// Truncation plus the excess-bits branch (P521, digest longer than order).
	if got := hashToInt(make([]byte, 70), elliptic.P521()); got == nil {
		t.Fatal("expected an integer")
	}
	// Happy path (P256, 32-byte digest).
	if got := hashToInt(make([]byte, 32), elliptic.P256()); got == nil {
		t.Fatal("expected an integer")
	}
}

func Test_int2octets(t *testing.T) {
	// Pad when too short.
	if out := int2octets(big.NewInt(1), 32); len(out) != 32 {
		t.Fatalf("expected 32 bytes, got %d", len(out))
	}
	// Drop when too long.
	if out := int2octets(new(big.Int).Lsh(big.NewInt(1), 256), 16); len(out) != 16 {
		t.Fatalf("expected 16 bytes, got %d", len(out))
	}
	// Exact fit.
	if out := int2octets(big.NewInt(255), 1); len(out) != 1 {
		t.Fatalf("expected 1 byte, got %d", len(out))
	}
}

func Test_generateSecret_Error(t *testing.T) {
	q, _ := new(big.Int).SetString("4000000000000000000020108A2E0CC0D99F8A5EF", 16)
	x, _ := new(big.Int).SetString("09A4D6792295A7F730FC3F2B49CBC0F62E862272F", 16)
	hash, _ := hex.DecodeString("AF2BDBE1AA9B6EC1E2ADE1D694F41FC71A831D0268E9891562113D8A62ADD1BF")
	err := generateSecret(q, x, sha256.New, hash, func(k *big.Int) (bool, error) {
		return false, errors.New("boom")
	})
	if err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("expected propagated error, got %v", err)
	}
}
