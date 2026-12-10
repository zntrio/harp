// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package cmdutil

import (
	"reflect"
	"strings"
	"testing"
)

func TestMergeValues(t *testing.T) {
	nestedMap := map[string]any{
		"foo": "bar",
		"baz": map[string]string{
			"cool": "stuff",
		},
	}
	anotherNestedMap := map[string]any{
		"foo": "bar",
		"baz": map[string]string{
			"cool":    "things",
			"awesome": "stuff",
		},
	}
	flatMap := map[string]any{
		"foo": "bar",
		"baz": "stuff",
	}
	anotherFlatMap := map[string]any{
		"testing": "fun",
	}

	testMap := mergeMaps(flatMap, nestedMap)
	equal := reflect.DeepEqual(testMap, nestedMap)
	if !equal {
		t.Errorf("Expected a nested map to overwrite a flat value. Expected: %v, got %v", nestedMap, testMap)
	}

	testMap = mergeMaps(nestedMap, flatMap)
	equal = reflect.DeepEqual(testMap, flatMap)
	if !equal {
		t.Errorf("Expected a flat value to overwrite a map. Expected: %v, got %v", flatMap, testMap)
	}

	testMap = mergeMaps(nestedMap, anotherNestedMap)
	equal = reflect.DeepEqual(testMap, anotherNestedMap)
	if !equal {
		t.Errorf("Expected a nested map to overwrite another nested map. Expected: %v, got %v", anotherNestedMap, testMap)
	}

	testMap = mergeMaps(anotherFlatMap, anotherNestedMap)
	expectedMap := map[string]any{
		"testing": "fun",
		"foo":     "bar",
		"baz": map[string]string{
			"cool":    "things",
			"awesome": "stuff",
		},
	}
	equal = reflect.DeepEqual(testMap, expectedMap)
	if !equal {
		t.Errorf("Expected a map with different keys to merge properly with another map. Expected: %v, got %v", expectedMap, testMap)
	}
}

func Fuzz_MergeValues(f *testing.F) {
	// Making sure the function never panics
	f.Add("foo=bar", "foo=bar", "foo: bar", "values.yaml")
	f.Fuzz(func(t *testing.T, fileValues, stringValues, values, valueFiles string) {
		// Prepare arguments
		opts := ValueOptions{
			FileValues:   strings.Split(fileValues, "\n"),
			StringValues: strings.Split(stringValues, "\n"),
			Values:       strings.Split(values, "\n"),
			ValueFiles:   strings.Split(valueFiles, "\n"),
		}

		// Execute
		opts.MergeValues()
	})
}
