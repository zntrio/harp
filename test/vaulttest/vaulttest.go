// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

// Package vaulttest provides an in-memory fake Hashicorp Vault HTTP server
// for tests. It implements the subset of the Vault HTTP API exercised by the
// harp code base: KV v1/v2 mount preflight, secret read/write/list, response
// unwrapping, token lookup and transit encrypt/decrypt.
//
// It is test-only infrastructure: it lives outside pkg/ so that it stays out
// of the coverage denominator, and it is imported only by *_test.go files.
package vaulttest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"

	"github.com/hashicorp/vault/api"
)

// Token is the Vault token accepted and used by the fake server.
const Token = "harp-test-token"

// wrapInfoTokenKey is the JSON key carrying a response-wrapping token.
const wrapInfoTokenKey = "token"

// Server is an in-memory fake Vault HTTP server.
type Server struct {
	httpServer *httptest.Server

	mutex        sync.Mutex
	secrets      map[string]map[string]any
	mountVersion map[string]string
	wrapped      map[string]map[string]any
	transit      map[string]string
	tokenSeq     int
}

// NewServer starts a fake Vault server with an empty secret store.
func NewServer() *Server {
	s := &Server{
		secrets:      map[string]map[string]any{},
		mountVersion: map[string]string{},
		wrapped:      map[string]map[string]any{},
		transit:      map[string]string{},
	}
	s.httpServer = httptest.NewServer(http.HandlerFunc(s.handle))
	return s
}

// URL returns the base URL of the fake server, suitable for VAULT_ADDR or
// api.Config.Address.
func (s *Server) URL() string {
	return s.httpServer.URL
}

// Close shuts the fake server down.
func (s *Server) Close() {
	s.httpServer.Close()
}

// Client returns a Vault API client bound to the fake server, authenticated
// with Token. The returned configuration is always valid.
func (s *Server) Client() *api.Client {
	client, err := api.NewClient(&api.Config{Address: s.URL()})
	if err != nil {
		panic(fmt.Sprintf("vaulttest: unable to create vault client: %v", err))
	}
	client.SetToken(Token)
	return client
}

// PutSecret seeds a secret at the given logical path and registers its mount
// so that KV version preflight succeeds.
func (s *Server) PutSecret(path string, data map[string]any) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.secrets[path] = data
	s.registerMount(path)
}

// SetMountVersion forces the reported KV engine version of a mount to
// "1" or "2", overriding the default of "2".
func (s *Server) SetMountVersion(mountPath, version string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.mountVersion[mountPath] = version
}

// Secret returns the secret data stored at the given logical path.
func (s *Server) Secret(path string) (map[string]any, bool) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	data, ok := s.secrets[kvStripSegments(path)]
	return data, ok
}

// ----------------------------------------------------------------------------

func (s *Server) handle(w http.ResponseWriter, r *http.Request) {
	p := strings.TrimPrefix(r.URL.Path, "/v1/")

	switch {
	case strings.HasPrefix(p, "sys/internal/ui/mounts/"):
		s.handleMounts(w, strings.TrimSuffix(strings.TrimPrefix(p, "sys/internal/ui/mounts/"), "/"))
	case p == "auth/token/lookup-self":
		writeJSON(w, map[string]any{
			"data": map[string]any{
				"policies":     []string{"default"},
				"display_name": "harp-test",
			},
		})
	case p == "sys/wrapping/unwrap" && r.Method == http.MethodPut:
		s.handleUnwrap(w, r)
	case r.Method == http.MethodGet && r.URL.Query().Get("list") == "true":
		s.handleList(w, p)
	case r.Method == http.MethodGet:
		s.handleRead(w, p)
	case r.Method == http.MethodPut:
		s.handleWrite(w, r, p)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

// handleMounts answers the KV version preflight request.
func (s *Server) handleMounts(w http.ResponseWriter, secretPath string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	mount := firstSegment(secretPath)
	version, known := s.mountVersion[mount]
	if !known {
		// A mount is known as soon as at least one secret is seeded under it.
		prefix := mount + "/"
		for path := range s.secrets {
			if strings.HasPrefix(path, prefix) {
				known = true
				break
			}
		}
	}
	if !known {
		// The API client maps a 404 to a KV v1 backend.
		w.WriteHeader(http.StatusNotFound)
		return
	}
	if version == "" {
		version = "2"
	}

	writeJSON(w, map[string]any{
		"data": map[string]any{
			"type":    "kv",
			"path":    mount + "/",
			"options": map[string]any{"version": version},
		},
	})
}

// handleList answers secret key listing requests.
func (s *Server) handleList(w http.ResponseWriter, listPath string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	prefix := kvStripSegments(listPath) + "/"
	keys := map[string]struct{}{}
	for path := range s.secrets {
		if after, ok := strings.CutPrefix(path, prefix); ok {
			rest := after
			if before, _, ok := strings.Cut(rest, "/"); ok {
				keys[before] = struct{}{}
			} else if rest != "" {
				// Direct child leaf.
				keys[rest] = struct{}{}
			}
		}
	}
	if len(keys) == 0 {
		// Leaf or unknown path: the API client maps a 404 to a nil secret.
		w.WriteHeader(http.StatusNotFound)
		return
	}

	out := make([]string, 0, len(keys))
	for k := range keys {
		out = append(out, k)
	}
	slices.Sort(out)

	writeJSON(w, map[string]any{
		"data": map[string]any{"keys": out},
	})
}

// handleRead answers secret read requests.
func (s *Server) handleRead(w http.ResponseWriter, readPath string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	data, ok := s.secrets[kvStripSegments(readPath)]
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	body := map[string]any{"data": data}
	if strings.Contains(readPath, "/data/") {
		// KV v2 read: nest the secret data and attach version metadata.
		body["data"] = map[string]any{
			"data": data,
			"metadata": map[string]any{
				"version":       1,
				"created_time":  "2018-03-22T02:24:06.945319214Z",
				"deletion_time": "",
				"destroyed":     false,
			},
		}
	}

	// The cubbyhole backend reads the wrapping token of the read response.
	token := s.newToken(data)
	body["wrap_info"] = map[string]any{wrapInfoTokenKey: token}

	writeJSON(w, body)
}

// handleWrite answers secret write requests.
func (s *Server) handleWrite(w http.ResponseWriter, r *http.Request, writePath string) {
	// Transit encryption and decryption routes.
	if op, ok := transitOp(writePath); ok {
		s.handleTransit(w, r, op)
		return
	}

	var body map[string]any
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
	}

	stripped := kvStripSegments(writePath)
	if strings.Contains(writePath, "/data/") {
		// KV v2 write: the API client nests the secret data under "data".
		if inner, ok := body["data"].(map[string]any); ok {
			body = inner
		}
	}
	s.secrets[stripped] = body
	s.registerMount(stripped)

	respData := map[string]any{}
	if strings.Contains(writePath, "/data/") {
		respData = map[string]any{"data": respData}
	}
	token := s.newToken(body)

	writeJSON(w, map[string]any{
		"data":      respData,
		"wrap_info": map[string]any{wrapInfoTokenKey: token},
	})
}

// handleUnwrap answers response unwrapping requests.
func (s *Server) handleUnwrap(w http.ResponseWriter, r *http.Request) {
	// The wrapping token is carried either in the JSON body or in the
	// X-Vault-Token header.
	token := r.Header.Get("X-Vault-Token")
	if r.Body != nil {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err == nil {
			if t, ok := body[wrapInfoTokenKey].(string); ok && t != "" {
				token = t
			}
		}
	}

	s.mutex.Lock()
	defer s.mutex.Unlock()

	data, ok := s.wrapped[token]
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	writeJSON(w, map[string]any{"data": data})
}

// handleTransit answers transit encrypt and decrypt requests. The ciphertext
// is a deterministic transform of the cleartext, no real crypto is involved.
func (s *Server) handleTransit(w http.ResponseWriter, r *http.Request, op string) {
	var body map[string]any
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
	}

	s.mutex.Lock()
	defer s.mutex.Unlock()

	switch op {
	case "encrypt":
		plainText, _ := body["plaintext"].(string)
		cipherText := "ct-" + plainText
		s.transit[cipherText] = plainText
		token := s.newToken(map[string]any{"ciphertext": cipherText})
		writeJSON(w, map[string]any{
			"data":      map[string]any{"ciphertext": cipherText},
			"wrap_info": map[string]any{wrapInfoTokenKey: token},
		})
	case "decrypt":
		cipherText, _ := body["ciphertext"].(string)
		plainText, ok := s.transit[cipherText]
		if !ok {
			// Unknown ciphertext: answer with empty data so that the
			// client reports a clean decryption failure.
			writeJSON(w, map[string]any{"data": map[string]any{}})
			return
		}
		token := s.newToken(map[string]any{"plaintext": plainText})
		writeJSON(w, map[string]any{
			"data":      map[string]any{"plaintext": plainText},
			"wrap_info": map[string]any{wrapInfoTokenKey: token},
		})
	}
}

// ----------------------------------------------------------------------------

// newToken registers a wrapping token bound to data and returns it.
// Callers must hold the mutex.
func (s *Server) newToken(data map[string]any) string {
	s.tokenSeq++
	token := fmt.Sprintf("harp-wrap-token-%d", s.tokenSeq)
	s.wrapped[token] = data
	return token
}

// registerMount records the mount of the given secret path as known, unless
// an explicit version was set. Callers must hold the mutex.
func (s *Server) registerMount(secretPath string) {
	mount := firstSegment(kvStripSegments(secretPath))
	if mount == "" {
		return
	}
	if _, ok := s.mountVersion[mount]; !ok {
		s.mountVersion[mount] = ""
	}
}

// firstSegment returns the first path segment.
func firstSegment(p string) string {
	if before, _, ok := strings.Cut(p, "/"); ok {
		return before
	}
	return p
}

// transitOp reports whether the given path is a transit encrypt or decrypt
// route, and which one.
func transitOp(p string) (string, bool) {
	segs := strings.Split(p, "/")
	for i := len(segs) - 2; i >= 0; i-- {
		if segs[i] == "encrypt" || segs[i] == "decrypt" {
			return segs[i], true
		}
	}
	return "", false
}

// kvStripSegments removes the KV v2 "data" and "metadata" path segments so
// that a secret can be addressed with and without them.
func kvStripSegments(p string) string {
	segs := strings.Split(p, "/")
	out := make([]string, 0, len(segs))
	for _, seg := range segs {
		if seg == "data" || seg == "metadata" {
			continue
		}
		out = append(out, seg)
	}
	return strings.Join(out, "/")
}

// writeJSON serializes body as a JSON response.
func writeJSON(w http.ResponseWriter, body map[string]any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(body)
}
