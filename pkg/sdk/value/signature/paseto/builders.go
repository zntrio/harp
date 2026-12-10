// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package paseto

import (
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/lestrrat-go/jwx/v4/jwk"
	"zntr.io/harp/v2/pkg/sdk/value"
	"zntr.io/harp/v2/pkg/sdk/value/signature"
)

func init() {
	signature.Register("paseto", Transformer)
}

// Transformer returns a PASETO signature value transformer instance.
func Transformer(key string) (value.Transformer, error) {
	// Remove the prefix
	key = strings.TrimPrefix(key, "paseto:")

	// Decode key
	keyRaw, err := base64.RawURLEncoding.DecodeString(key)
	if err != nil {
		return nil, fmt.Errorf("unable to decode transformer key: %w", err)
	}

	// Check JWK encoding
	jwkKey, errJSON := jwk.ParseKey(keyRaw)
	if errJSON != nil {
		return nil, fmt.Errorf("unable to decode the transformer key: %w", errJSON)
	}

	// Extract the raw key
	rawKey, errExport := jwk.Export[any](jwkKey)
	if errExport != nil {
		return nil, fmt.Errorf("unable to decode the transformer key: %w", errExport)
	}

	// Delegate to instance
	return &pasetoTransformer{
		key: rawKey,
	}, nil
}
