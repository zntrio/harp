// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package cmdutil

import (
	"context"
	"testing"
)

func Test_Context(t *testing.T) {
	ctx, cancel := Context(context.Background(), "test-command", false, "info")
	if ctx == nil {
		t.Fatal("expected a context")
	}
	if cancel == nil {
		t.Fatal("expected a cancel func")
	}
	cancel()
	if ctx.Err() == nil {
		t.Fatal("expected context to be canceled")
	}
}
