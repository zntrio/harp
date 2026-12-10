// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package mock

import (
	"context"
	"errors"
	"testing"
)

func Test_Transformer(t *testing.T) {
	tf := Transformer(nil)

	out, err := tf.To(context.Background(), []byte("in"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(out) != "in" {
		t.Fatalf("unexpected output: %s", out)
	}

	out, err = tf.From(context.Background(), []byte("in"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(out) != "in" {
		t.Fatalf("unexpected output: %s", out)
	}

	// With a configured error.
	failing := Transformer(errors.New("boom"))
	if _, err := failing.To(context.Background(), []byte("in")); err == nil {
		t.Fatal("expected an error")
	}
	if _, err := failing.From(context.Background(), []byte("in")); err == nil {
		t.Fatal("expected an error")
	}
}
