// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package crypto

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"errors"
)

// CompressedPublicKey returns the SEC 1, Version 2.0, Section 2.3.3 compressed
// encoding of the given ECDSA public key.
func CompressedPublicKey(pub *ecdsa.PublicKey) ([]byte, error) {
	uncompressed, err := pub.Bytes()
	if err != nil {
		return nil, err
	}

	// The compressed encoding keeps the x-coordinate and the parity bit of the
	// y-coordinate, and drops the y-coordinate itself.
	element := (len(uncompressed) - 1) / 2
	compressed := make([]byte, 1+element)
	compressed[0] = 2 | (uncompressed[len(uncompressed)-1] & 1)
	copy(compressed[1:], uncompressed[1:1+element])

	return compressed, nil
}

// PublicKeyFromCompressed parses the SEC 1 compressed encoding of an ECDSA
// public key on the given curve.
func PublicKeyFromCompressed(curve elliptic.Curve, data []byte) (*ecdsa.PublicKey, error) {
	x, y := elliptic.UnmarshalCompressed(curve, data)
	if x == nil || y == nil {
		return nil, errors.New("crypto: invalid compressed public key")
	}

	// Re-encode as an uncompressed point, the only format the parsing APIs
	// accept, then let them validate it.
	element := (curve.Params().BitSize + 7) / 8
	uncompressed := make([]byte, 1+2*element)
	uncompressed[0] = 4
	x.FillBytes(uncompressed[1 : 1+element])
	y.FillBytes(uncompressed[1+element:])

	return ecdsa.ParseUncompressedPublicKey(curve, uncompressed)
}
