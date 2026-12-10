// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package golang

import (
	"github.com/fatih/color"
	"github.com/magefile/mage/sh"
)

// FuzzTime is the default duration of a fuzz run.
var FuzzTime = "30s"

// -----------------------------------------------------------------------------

// FuzzBuild validates that the seed corpus of the given fuzz package compiles
// and passes its seed tests.
func FuzzBuild(name, packageName string) func() error {
	return func() error {
		color.Yellow("> Fuzz building [%s]", name)
		return sh.RunV("go", "test", "-run", "Fuzz", "-count", "1", packageName)
	}
}

// FuzzRun runs the native fuzzer over every target in the given package.
func FuzzRun(name, packageName string) func() error {
	return func() error {
		color.Yellow("> Fuzz running [%s]", name)
		return sh.RunV("go", "test", "-fuzz", ".", "-fuzztime", FuzzTime, packageName)
	}
}
