// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package to

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/google/go-github/v42/github"
	"github.com/stretchr/testify/require"
	bundlev1 "zntr.io/harp/v2/api/gen/go/harp/bundle/v1"
	"zntr.io/harp/v2/pkg/bundle/secret"
	"zntr.io/harp/v2/pkg/sdk/cmdutil"
)

func writeJSONBody(w http.ResponseWriter, body map[string]any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(body)
}

func TestGithubActionTask_getRepositoryKey(t *testing.T) {
	pub := bytes.Repeat([]byte{0xAB}, 32)

	newClient := func(t *testing.T, srvURL string) *github.Client {
		t.Helper()
		client := github.NewClient(nil)
		baseURL, err := url.Parse(srvURL + "/")
		require.NoError(t, err)
		client.BaseURL = baseURL
		return client
	}

	t.Run("success", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			writeJSONBody(w, map[string]any{
				"key_id": "kid-1",
				"key":    base64.StdEncoding.EncodeToString(pub),
			})
		}))
		defer srv.Close()

		tsk := &GithubActionTask{Owner: "o", Repository: "r"}
		keyID, boxKey, err := tsk.getRepositoryKey(context.Background(), newClient(t, srv.URL))
		require.NoError(t, err)
		require.Equal(t, "kid-1", keyID)
		require.Equal(t, pub, boxKey[:])
	})

	t.Run("invalid key encoding", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			writeJSONBody(w, map[string]any{"key_id": "kid-1", "key": "not base64 !!"})
		}))
		defer srv.Close()

		tsk := &GithubActionTask{Owner: "o", Repository: "r"}
		_, _, err := tsk.getRepositoryKey(context.Background(), newClient(t, srv.URL))
		require.Error(t, err)
		require.Contains(t, err.Error(), "unable to decode public key")
	})

	t.Run("api failure", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer srv.Close()

		tsk := &GithubActionTask{Owner: "o", Repository: "r"}
		_, _, err := tsk.getRepositoryKey(context.Background(), newClient(t, srv.URL))
		require.Error(t, err)
		require.Contains(t, err.Error(), "unable to retrieve repository public key")
	})
}

// TestGithubActionTask_Run_GitHubAPIFailure exercises the Run path up to the
// repository key retrieval. The GitHub client is built internally with the
// default API base URL, so the secret publishing loop cannot be reached
// without a live GitHub instance; the retrieval failure is deterministic.
func TestGithubActionTask_Run_GitHubAPIFailure(t *testing.T) {
	t.Setenv("GITHUB_TOKEN", "fake-token")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	tsk := &GithubActionTask{
		ContainerReader: cmdutil.FileReader("../../../test/fixtures/bundles/complete.bundle"),
		Owner:           "o",
		Repository:      "r",
	}
	require.Error(t, tsk.Run(ctx))
}

func TestGithubActionTask_encryptSecrets(t *testing.T) {
	var boxKey [32]byte
	copy(boxKey[:], bytes.Repeat([]byte{0xCD}, 32))

	strPayload, err := secret.Pack("s3cret")
	require.NoError(t, err)
	rawPayload, err := secret.Pack([]byte("raw-bytes"))
	require.NoError(t, err)
	intPayload, err := secret.Pack(42)
	require.NoError(t, err)

	t.Run("seals string and byte secrets", func(t *testing.T) {
		b := &bundlev1.Bundle{Packages: []*bundlev1.Package{
			{
				Name: "app/secret",
				Secrets: &bundlev1.SecretChain{Data: []*bundlev1.KV{
					{Key: "STR", Type: "string", Value: strPayload},
					{Key: "RAW", Type: "[]uint8", Value: rawPayload},
				}},
			},
			{Name: "app/empty"}, // nil secret chain: skipped
		}}
		tsk := &GithubActionTask{Owner: "o", Repository: "r"}
		got, err := tsk.encryptSecrets(b, "kid-1", &boxKey)
		require.NoError(t, err)
		require.Len(t, got, 2)

		byName := map[string]*github.EncryptedSecret{}
		for _, gs := range got {
			byName[gs.Name] = gs
			require.Equal(t, "kid-1", gs.KeyID)
			raw, errDecode := base64.StdEncoding.DecodeString(gs.EncryptedValue)
			require.NoError(t, errDecode)
			require.NotEmpty(t, raw)
		}
		require.Contains(t, byName, "STR")
		require.Contains(t, byName, "RAW")
	})

	t.Run("applies secret filter", func(t *testing.T) {
		b := &bundlev1.Bundle{Packages: []*bundlev1.Package{{
			Name: "app/secret",
			Secrets: &bundlev1.SecretChain{Data: []*bundlev1.KV{
				{Key: "KEEP", Type: "string", Value: strPayload},
				{Key: "DROP", Type: "string", Value: strPayload},
			}},
		}}}
		tsk := &GithubActionTask{Owner: "o", Repository: "r", SecretFilter: "KEEP"}
		got, err := tsk.encryptSecrets(b, "kid-1", &boxKey)
		require.NoError(t, err)
		require.Len(t, got, 1)
		require.Equal(t, "KEEP", got[0].Name)
	})

	t.Run("rejects unsupported secret type", func(t *testing.T) {
		b := &bundlev1.Bundle{Packages: []*bundlev1.Package{{
			Name: "app/secret",
			Secrets: &bundlev1.SecretChain{Data: []*bundlev1.KV{
				{Key: "NUM", Type: "int", Value: intPayload},
			}},
		}}}
		tsk := &GithubActionTask{Owner: "o", Repository: "r"}
		_, err := tsk.encryptSecrets(b, "kid-1", &boxKey)
		require.Error(t, err)
		require.Contains(t, err.Error(), "can't process secret type")
	})
}
