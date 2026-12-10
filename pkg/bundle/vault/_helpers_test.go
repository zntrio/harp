// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package vault

import (
	"regexp"
	"strings"
	"testing"
)

func Fuzz_matchPathRule(f *testing.F) {
	// Making sure the function never panics
	f.Add("application/test", "application/*")
	f.Fuzz(func(t *testing.T, input, patterns string) {
		// Prepare arguments
		var regexps []*regexp.Regexp
		for _, pattern := range strings.Split(patterns, "\n") {
			re, err := regexp.Compile(pattern)
			if err != nil {
				return
			}
			regexps = append(regexps, re)
		}

		// Execute
		matchPathRule(input, regexps)
	})
}

func Fuzz_collect(f *testing.F) {
	// Making sure the function never panics
	f.Add("foo\nbar", "foo", true)
	f.Fuzz(func(t *testing.T, values, patterns string, appendIfMatch bool) {
		// Prepare arguments
		input := strings.Split(values, "\n")

		var regexps []*regexp.Regexp
		for _, pattern := range strings.Split(patterns, "\n") {
			re, err := regexp.Compile(pattern)
			if err != nil {
				return
			}
			regexps = append(regexps, re)
		}

		// Execute
		collect(input, regexps, appendIfMatch)
	})
}
