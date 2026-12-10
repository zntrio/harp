// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package deterministicecdsa

import (
	"crypto/elliptic"
	"errors"
	"testing"
)

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, errors.New("boom") }

func Test_randFieldElement_Error(t *testing.T) {
	if _, err := randFieldElement(elliptic.P256(), failingReader{}); err == nil {
		t.Fatal("expected an error from a failing reader")
	}
}

func Test_GenerateKey_Error(t *testing.T) {
	if _, err := GenerateKey(elliptic.P256(), failingReader{}); err == nil {
		t.Fatal("expected an error from a failing reader")
	}
}
