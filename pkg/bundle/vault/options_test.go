// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package vault

import (
	"testing"
)

func FuzzWithExcludePath(f *testing.F) {
	// Making sure the function never panics
	f.Add("application/test")
	f.Fuzz(func(t *testing.T, value string) {
		// Prepare arguments
		opts := &options{}

		// Execute
		WithExcludePath(value)(opts)
	})
}

func FuzzWithIncludePath(f *testing.F) {
	// Making sure the function never panics
	f.Add("application/test")
	f.Fuzz(func(t *testing.T, value string) {
		// Prepare arguments
		opts := &options{}

		// Execute
		WithIncludePath(value)(opts)
	})
}

func FuzzWithPrefix(f *testing.F) {
	// Making sure the function never panics
	f.Add("application/test")
	f.Fuzz(func(t *testing.T, value string) {
		// Prepare arguments
		opts := &options{}

		// Execute
		WithPrefix(value)(opts)
	})
}
