// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package rfc6979

// From https://github.com/codahale/rfc6979

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"errors"
	"hash"
	"math/big"

	"filippo.io/nistec"
)

// SignECDSA signs an arbitrary length hash (which should be the result of
// hashing a larger message) using the private key, priv. It returns the
// signature as a pair of integers.
//
// Note that FIPS 186-3 section 4.6 specifies that the hash should be truncated
// to the byte-length of the subgroup. This function does not perform that
// truncation itself.
func SignECDSA(priv *ecdsa.PrivateKey, digest []byte, alg func() hash.Hash) (r, s *big.Int, err error) {
	c := priv.Curve
	N := c.Params().N

	// The private scalar, from the non-deprecated raw encoding.
	privBytes, err := priv.Bytes()
	if err != nil {
		return nil, nil, err
	}
	d := new(big.Int).SetBytes(privBytes)

	err = generateSecret(N, d, alg, digest, func(k *big.Int) (bool, error) {
		inv := new(big.Int).ModInverse(k, N)
		x, _, errMult := scalarBaseMult(c, k.Bytes())
		if errMult != nil {
			return false, errMult
		}
		r = x
		r.Mod(r, N)

		if r.Sign() == 0 {
			return false, nil
		}

		e := hashToInt(digest, c)
		s = new(big.Int).Mul(d, r)
		s.Add(s, e)
		s.Mul(s, inv)
		s.Mod(s, N)

		return s.Sign() != 0, nil
	})

	return r, s, err
}

// scalarBaseMult returns the affine coordinates (x, y) of scalar*B, where B is
// the canonical generator of the NIST curve c. It relies on filippo.io/nistec
// because the crypto/elliptic low-level API is deprecated.
func scalarBaseMult(c elliptic.Curve, scalar []byte) (x, y *big.Int, err error) {
	// nistec encodes the scalar at the full field-element length.
	element := (c.Params().BitSize + 7) / 8
	encoded := make([]byte, element)
	copy(encoded[element-len(scalar):], scalar)

	var encoding []byte
	switch c {
	case elliptic.P224():
		point, errPoint := nistec.NewP224Point().ScalarBaseMult(encoded)
		if errPoint != nil {
			return nil, nil, errPoint
		}
		encoding = point.Bytes()
	case elliptic.P256():
		point, errPoint := nistec.NewP256Point().ScalarBaseMult(encoded)
		if errPoint != nil {
			return nil, nil, errPoint
		}
		encoding = point.Bytes()
	case elliptic.P384():
		point, errPoint := nistec.NewP384Point().ScalarBaseMult(encoded)
		if errPoint != nil {
			return nil, nil, errPoint
		}
		encoding = point.Bytes()
	case elliptic.P521():
		point, errPoint := nistec.NewP521Point().ScalarBaseMult(encoded)
		if errPoint != nil {
			return nil, nil, errPoint
		}
		encoding = point.Bytes()
	default:
		return nil, nil, errors.New("unsupported curve")
	}

	return new(big.Int).SetBytes(encoding[1 : 1+element]), new(big.Int).SetBytes(encoding[1+element:]), nil
}

// copied from crypto/ecdsa.
func hashToInt(digest []byte, c elliptic.Curve) *big.Int {
	orderBits := c.Params().N.BitLen()
	orderBytes := (orderBits + 7) / 8
	if len(digest) > orderBytes {
		digest = digest[:orderBytes]
	}

	ret := new(big.Int).SetBytes(digest)
	excess := len(digest)*8 - orderBits
	if excess > 0 {
		ret.Rsh(ret, uint(excess))
	}
	return ret
}
