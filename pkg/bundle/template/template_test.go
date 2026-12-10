// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package template

import (
	"testing"

	bundlev1 "zntr.io/harp/v2/api/gen/go/harp/bundle/v1"
	"zntr.io/harp/v2/pkg/bundle/template/visitor/secretbuilder"
	"zntr.io/harp/v2/pkg/template/engine"
)

func TestJSONSchema(t *testing.T) {
	if len(JSONSchema()) == 0 {
		t.Errorf("JSONSchema() should return a non-empty schema")
	}
}

func TestChecksum_Invalid(t *testing.T) {
	if _, err := Checksum(&bundlev1.Template{ApiVersion: "foo"}); err == nil {
		t.Errorf("Checksum() should error on invalid apiVersion")
	}
}

func TestExecute_Errors(t *testing.T) {
	v := secretbuilder.New(nil, engine.NewContext())

	if err := Execute(nil, v); err == nil {
		t.Errorf("Execute() should error on nil spec")
	}
	if err := Execute(&bundlev1.Template{}, nil); err == nil {
		t.Errorf("Execute() should error on nil visitor")
	}
	if err := Execute(&bundlev1.Template{ApiVersion: "foo"}, v); err == nil {
		t.Errorf("Execute() should error on invalid spec")
	}
}
