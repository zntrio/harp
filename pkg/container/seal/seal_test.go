// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package seal

import (
	"io"
	"strings"
	"testing"

	"github.com/awnumar/memguard"
)

func Test_WithDeterministicKey(t *testing.T) {
	key := memguard.NewBufferFromBytes([]byte("master-key"))
	opts := &GenerateOptions{}

	WithDeterministicKey(key, "target")(opts)

	if opts.DCKDMasterKey != key {
		t.Fatal("expected the master key to be set")
	}
	if opts.DCKDTarget != "target" {
		t.Fatalf("unexpected target: %s", opts.DCKDTarget)
	}
}

func Test_WithRandom(t *testing.T) {
	r := strings.NewReader("random")
	opts := &GenerateOptions{}

	WithRandom(r)(opts)

	if opts.RandomSource != io.Reader(r) {
		t.Fatal("expected the random source to be set")
	}
}
