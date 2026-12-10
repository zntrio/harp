// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package selector

import (
	"regexp"
	"testing"

	"github.com/jmespath/go-jmespath"
	bundlev1 "zntr.io/harp/v2/api/gen/go/harp/bundle/v1"
)

func Test_MatchPathStrict(t *testing.T) {
	s := MatchPathStrict("meta/foo/bar")
	if !s.IsSatisfiedBy(&bundlev1.Package{Name: "meta/foo/bar"}) {
		t.Errorf("MatchPathStrict() should match package name")
	}
	if s.IsSatisfiedBy(&bundlev1.Package{Name: "other"}) {
		t.Errorf("MatchPathStrict() should not match other name")
	}
}

func Test_MatchPathRegex(t *testing.T) {
	s, err := MatchPathRegex(`meta/.*`)
	if err != nil {
		t.Fatalf("MatchPathRegex() unexpected error: %v", err)
	}
	if !s.IsSatisfiedBy(&bundlev1.Package{Name: "meta/foo/bar"}) {
		t.Errorf("MatchPathRegex() should match")
	}
	if _, err := MatchPathRegex(`[invalid`); err == nil {
		t.Errorf("MatchPathRegex() should error on invalid regex")
	}
}

func Test_MatchPathGlob(t *testing.T) {
	s, err := MatchPathGlob(`meta/*`)
	if err != nil {
		t.Fatalf("MatchPathGlob() unexpected error: %v", err)
	}
	if !s.IsSatisfiedBy(&bundlev1.Package{Name: "meta/foo/bar"}) {
		t.Errorf("MatchPathGlob() should match")
	}
}

func Test_MatchSecretStrict(t *testing.T) {
	pkg := &bundlev1.Package{
		Secrets: &bundlev1.SecretChain{Data: []*bundlev1.KV{{Key: "db_password"}}},
	}
	s := MatchSecretStrict("db_password")
	if !s.IsSatisfiedBy(pkg) {
		t.Errorf("MatchSecretStrict() should match secret key")
	}
}

func Test_MatchSecretRegex(t *testing.T) {
	pkg := &bundlev1.Package{
		Secrets: &bundlev1.SecretChain{Data: []*bundlev1.KV{{Key: "db_password"}}},
	}
	s := MatchSecretRegex(regexp.MustCompile(`db_.*`))
	if !s.IsSatisfiedBy(pkg) {
		t.Errorf("MatchSecretRegex() should match secret key")
	}
}

func Test_MatchSecretGlob(t *testing.T) {
	pkg := &bundlev1.Package{
		Secrets: &bundlev1.SecretChain{Data: []*bundlev1.KV{{Key: "db_password"}}},
	}
	s := MatchSecretGlob(`db_*`)
	if !s.IsSatisfiedBy(pkg) {
		t.Errorf("MatchSecretGlob() should match secret key")
	}
	// Regression: must match secret keys, not package names.
	if s.IsSatisfiedBy(&bundlev1.Package{Name: "db_password"}) {
		t.Errorf("MatchSecretGlob() should not match package name")
	}
}

func Test_MatchJMESPath(t *testing.T) {
	exp, err := jmespath.Compile(`name == 'meta/foo/bar'`)
	if err != nil {
		t.Fatalf("jmespath.Compile() unexpected error: %v", err)
	}
	s := MatchJMESPath(exp)
	if s == nil {
		t.Fatalf("MatchJMESPath() should return non-nil")
	}
	if !s.IsSatisfiedBy(&bundlev1.Package{Name: "meta/foo/bar"}) {
		t.Errorf("MatchJMESPath() should match")
	}
}
