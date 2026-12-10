// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package identity

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"zntr.io/harp/v2/pkg/sdk/value/mock"
)

func Test_Decrypt(t *testing.T) {
	// A minimal JWK that decodes cleanly.
	jwkJSON := []byte(`{"kty":"oct"}`)
	content := base64.RawURLEncoding.EncodeToString(jwkJSON)

	t.Run("nil transformer", func(t *testing.T) {
		id := &Identity{Private: &PrivateKey{Content: content}}
		_, err := id.Decrypt(context.Background(), nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "nil transformer")
	})

	t.Run("nil private key", func(t *testing.T) {
		id := &Identity{}
		_, err := id.Decrypt(context.Background(), mock.Transformer(nil))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "nil private key")
	})

	t.Run("invalid base64 content", func(t *testing.T) {
		id := &Identity{Private: &PrivateKey{Content: "!!!not-base64!!!"}}
		_, err := id.Decrypt(context.Background(), mock.Transformer(nil))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to decode private key")
	})

	t.Run("transformer error", func(t *testing.T) {
		id := &Identity{Private: &PrivateKey{Content: content}}
		_, err := id.Decrypt(context.Background(), mock.Transformer(errors.New("boom")))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to decrypt identity payload")
	})

	t.Run("invalid json payload", func(t *testing.T) {
		id := &Identity{Private: &PrivateKey{Content: base64.RawURLEncoding.EncodeToString([]byte("not json"))}}
		_, err := id.Decrypt(context.Background(), mock.Transformer(nil))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to decode payload as JSON")
	})

	t.Run("happy", func(t *testing.T) {
		id := &Identity{Private: &PrivateKey{Content: content}}
		pk, err := id.Decrypt(context.Background(), mock.Transformer(nil))
		assert.NoError(t, err)
		assert.NotNil(t, pk)
	})
}

func Test_Verify_Errors(t *testing.T) {
	t.Run("invalid signature base64", func(t *testing.T) {
		id := &Identity{
			APIVersion: apiVersion,
			Kind:       kind,
			Public:     "v1.ipk.AOMqsGUl9zS0tY8aeX_L2W52Qdj7MOOD-Vukcv7I_AA",
			Signature:  "!!!not-base64!!!",
		}
		err := id.Verify()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to decode the signature")
	})

	t.Run("invalid public key", func(t *testing.T) {
		id := &Identity{
			APIVersion: apiVersion,
			Kind:       kind,
			Public:     "invalid-public-key",
			Signature:  base64.RawURLEncoding.EncodeToString([]byte("sig")),
		}
		err := id.Verify()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to decode public key")
	})

	t.Run("signature mismatch", func(t *testing.T) {
		// Decode a valid identity fixture and tamper with its signature.
		var id Identity
		assert.NoError(t, json.Unmarshal(v1SecurityIdentity, &id))
		id.Signature = base64.RawURLEncoding.EncodeToString([]byte("WRONG-SIGNATURE"))
		err := id.Verify()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to validate identity signature")
	})
}

func Test_FromReader_Errors(t *testing.T) {
	t.Run("nil reader", func(t *testing.T) {
		_, err := FromReader(nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to read nil reader")
	})

	t.Run("invalid json", func(t *testing.T) {
		_, err := FromReader(strings.NewReader("not json"))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unable to decode input JSON")
	})
}
