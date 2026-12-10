// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package v1

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"
	csov1 "zntr.io/harp/v2/api/gen/go/cso/v1"
)

func TestCso_RingNameConversion(t *testing.T) {
	require.Equal(t, "meta", ToRingName(csov1.RingLevel_RING_LEVEL_META))
	require.Equal(t, "artifact", ToRingName(csov1.RingLevel_RING_LEVEL_ARTIFACT))
	require.Equal(t, csov1.RingLevel_RING_LEVEL_META, FromRingName("meta"))
	require.Equal(t, csov1.RingLevel_RING_LEVEL_ARTIFACT, FromRingName("ARTIFACT"))
	require.Equal(t, csov1.RingLevel_RING_LEVEL_UNSPECIFIED, FromRingName("nope"))
}

func TestCso_StageNameConversion(t *testing.T) {
	require.Equal(t, "production", ToStageName(csov1.QualityLevel_QUALITY_LEVEL_PRODUCTION))
	require.Equal(t, csov1.QualityLevel_QUALITY_LEVEL_PRODUCTION, FromStageName("production"))
	require.Equal(t, csov1.QualityLevel_QUALITY_LEVEL_PRODUCTION, FromStageName("PRODUCTION"))
	require.Equal(t, csov1.QualityLevel_QUALITY_LEVEL_UNSPECIFIED, FromStageName("nope"))
}

func TestCso_RingGetters(t *testing.T) {
	require.Equal(t, 0, RingMeta.Level())
	require.Equal(t, "Meta", RingMeta.Name())
	require.Equal(t, "meta", RingMeta.Prefix())
}

func TestCso_Interpret_Errors(t *testing.T) {
	t.Run("nil secret", func(t *testing.T) {
		require.Error(t, Interpret(nil, Text(), &bytes.Buffer{}))
	})

	t.Run("missing template", func(t *testing.T) {
		secret := &csov1.Secret{RingLevel: csov1.RingLevel_RING_LEVEL_META}
		err := Interpret(secret, map[csov1.RingLevel]string{}, &bytes.Buffer{})
		require.Error(t, err)
	})

	t.Run("invalid template", func(t *testing.T) {
		secret := &csov1.Secret{RingLevel: csov1.RingLevel_RING_LEVEL_META}
		templates := map[csov1.RingLevel]string{csov1.RingLevel_RING_LEVEL_META: "{{ broken"}
		err := Interpret(secret, templates, &bytes.Buffer{})
		require.Error(t, err)
	})

	t.Run("unspecified ring", func(t *testing.T) {
		secret := &csov1.Secret{RingLevel: csov1.RingLevel_RING_LEVEL_UNSPECIFIED}
		templates := map[csov1.RingLevel]string{csov1.RingLevel_RING_LEVEL_UNSPECIFIED: "{{ . }}"}
		err := Interpret(secret, templates, &bytes.Buffer{})
		require.Error(t, err)
	})

	t.Run("unknown ring", func(t *testing.T) {
		secret := &csov1.Secret{RingLevel: csov1.RingLevel_RING_LEVEL_UNKNOWN}
		templates := map[csov1.RingLevel]string{csov1.RingLevel_RING_LEVEL_UNKNOWN: "{{ . }}"}
		err := Interpret(secret, templates, &bytes.Buffer{})
		require.Error(t, err)
	})

	t.Run("out of range ring", func(t *testing.T) {
		secret := &csov1.Secret{RingLevel: csov1.RingLevel(99)}
		templates := map[csov1.RingLevel]string{csov1.RingLevel(99): "{{ . }}"}
		err := Interpret(secret, templates, &bytes.Buffer{})
		require.Error(t, err)
	})
}

func TestCso_Pack_UnknownRing(t *testing.T) {
	_, err := Pack("unknown/whatever")
	require.Error(t, err)
}

func TestCso_Validate_Gaps(t *testing.T) {
	for _, tt := range []struct {
		name string
		path string
	}{
		{"app quality unsupported", "badquality/p/p/1.0.0/c/x"},
		{"app semver invalid", "production/p/p/not-a-version/c/x"},
		{"artifact part count", "artifact"},
		{"artifact type missing", "artifact/"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			require.Error(t, Validate(tt.path))
		})
	}
}
