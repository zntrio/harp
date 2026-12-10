// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package etcd3

import (
	"context"
	"net"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	etcdserverpb "go.etcd.io/etcd/api/v3/etcdserverpb"
	mvccpb "go.etcd.io/etcd/api/v3/mvccpb"
	clientv3 "go.etcd.io/etcd/client/v3"
	"google.golang.org/grpc"
	"zntr.io/harp/v2/pkg/kv"
)

func deadAddr(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("unable to listen: %v", err)
	}
	addr := l.Addr().String()
	if err := l.Close(); err != nil {
		t.Fatalf("unable to close listener: %v", err)
	}
	return addr
}

func newDeadClient(t *testing.T) *clientv3.Client {
	t.Helper()
	client, err := clientv3.New(clientv3.Config{
		Endpoints:   []string{deadAddr(t)},
		DialTimeout: 100 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("unable to create client: %v", err)
	}
	t.Cleanup(func() { _ = client.Close() })
	return client
}

func Test_Etcd3_DeadEndpoint(t *testing.T) {
	client := newDeadClient(t)
	store := Store(client)

	// The etcd client retries until the context deadline, so each operation
	// gets its own short-lived context; a shared one would expire midway.
	t.Run("Get", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
		defer cancel()
		if _, err := store.Get(ctx, "key"); err == nil ||
			!strings.Contains(err.Error(), "unable to retrieve") {
			t.Fatalf("expected Get error, got %v", err)
		}
	})

	t.Run("Put", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
		defer cancel()
		if err := store.Put(ctx, "key", []byte("value")); err == nil ||
			!strings.Contains(err.Error(), "unable to put") {
			t.Fatalf("expected Put error, got %v", err)
		}
	})

	t.Run("Delete", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
		defer cancel()
		if err := store.Delete(ctx, "key"); err == nil ||
			!strings.Contains(err.Error(), "unable to delete") {
			t.Fatalf("expected Delete error, got %v", err)
		}
	})

	t.Run("Exists", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
		defer cancel()
		if _, err := store.Exists(ctx, "key"); err == nil ||
			!strings.Contains(err.Error(), "unable to check key") {
			t.Fatalf("expected Exists error, got %v", err)
		}
	})

	t.Run("List", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
		defer cancel()
		if _, err := store.List(ctx, "base"); err == nil ||
			!strings.Contains(err.Error(), "unable to retrieve") {
			t.Fatalf("expected List error, got %v", err)
		}
	})
}

func Test_Etcd3_Store_Normalize(t *testing.T) {
	d := &etcd3Driver{}
	if got := d.normalize("path/to/key"); got != "path/to/key" {
		t.Fatalf("normalize = %q, want %q", got, "path/to/key")
	}
	if got := d.normalize("key"); got != "key" {
		t.Fatalf("normalize = %q, want %q", got, "key")
	}
}

func Test_Etcd3_Store(t *testing.T) {
	if Store(nil) == nil {
		t.Fatal("expected a store")
	}
}

func Test_Etcd3_Close_NilClient(t *testing.T) {
	d := &etcd3Driver{client: nil}
	if err := d.Close(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

type fakeKVServer struct {
	etcdserverpb.UnimplementedKVServer

	mu    sync.Mutex
	nodes map[string][]byte
}

func (s *fakeKVServer) Range(_ context.Context, req *etcdserverpb.RangeRequest) (*etcdserverpb.RangeResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	keys := make([]string, 0, len(s.nodes))
	for k := range s.nodes {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	kvs := []*mvccpb.KeyValue{}
	for _, k := range keys {
		if len(req.RangeEnd) > 0 {
			if k < string(req.Key) || k >= string(req.RangeEnd) {
				continue
			}
		} else if k != string(req.Key) {
			continue
		}
		kvs = append(kvs, &mvccpb.KeyValue{
			Key:            []byte(k),
			Value:          s.nodes[k],
			Version:        1,
			CreateRevision: 1,
			ModRevision:    1,
		})
	}
	if req.Limit > 0 && int64(len(kvs)) > req.Limit {
		kvs = kvs[:req.Limit]
	}

	return &etcdserverpb.RangeResponse{
		Header: &etcdserverpb.ResponseHeader{},
		Kvs:    kvs,
	}, nil
}

func (s *fakeKVServer) Put(_ context.Context, req *etcdserverpb.PutRequest) (*etcdserverpb.PutResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.nodes[string(req.Key)] = req.Value
	return &etcdserverpb.PutResponse{Header: &etcdserverpb.ResponseHeader{}}, nil
}

func (s *fakeKVServer) DeleteRange(_ context.Context, req *etcdserverpb.DeleteRangeRequest) (*etcdserverpb.DeleteRangeResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	deleted := int64(0)
	if len(req.RangeEnd) > 0 {
		for k := range s.nodes {
			if k >= string(req.Key) && k < string(req.RangeEnd) {
				delete(s.nodes, k)
				deleted++
			}
		}
	} else if _, ok := s.nodes[string(req.Key)]; ok {
		delete(s.nodes, string(req.Key))
		deleted = 1
	}

	return &etcdserverpb.DeleteRangeResponse{
		Header:  &etcdserverpb.ResponseHeader{},
		Deleted: deleted,
	}, nil
}

func (s *fakeKVServer) Txn(_ context.Context, req *etcdserverpb.TxnRequest) (*etcdserverpb.TxnResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	responses := make([]*etcdserverpb.ResponseOp, 0, len(req.Success))
	for _, op := range req.Success {
		if put := op.GetRequestPut(); put != nil {
			s.nodes[string(put.Key)] = put.Value
			responses = append(responses, &etcdserverpb.ResponseOp{
				Response: &etcdserverpb.ResponseOp_ResponsePut{ResponsePut: &etcdserverpb.PutResponse{}},
			})
		}
	}

	return &etcdserverpb.TxnResponse{
		Header:    &etcdserverpb.ResponseHeader{},
		Succeeded: true,
		Responses: responses,
	}, nil
}

// newFakeClient spins an in-process etcd KV fake and a client bound to it.
func newFakeClient(t *testing.T) (*clientv3.Client, *fakeKVServer) {
	t.Helper()

	srv := &fakeKVServer{nodes: map[string][]byte{}}
	gs := grpc.NewServer()
	etcdserverpb.RegisterKVServer(gs, srv)

	l, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	go func() { _ = gs.Serve(l) }()
	t.Cleanup(gs.Stop)

	client, err := clientv3.New(clientv3.Config{
		Endpoints:   []string{l.Addr().String()},
		DialTimeout: 2 * time.Second,
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = client.Close() })

	return client, srv
}

func Test_Etcd3_Driver_HappyPaths(t *testing.T) {
	client, srv := newFakeClient(t)
	store := Store(client)
	ctx := context.Background()

	t.Run("Get", func(t *testing.T) {
		srv.mu.Lock()
		srv.nodes["app/key"] = []byte("value")
		srv.mu.Unlock()

		pair, err := store.Get(ctx, "app/key")
		require.NoError(t, err)
		require.Equal(t, "app/key", pair.Key)
		require.Equal(t, []byte("value"), pair.Value)
		require.Equal(t, uint64(1), pair.Version)
	})

	t.Run("Get not found", func(t *testing.T) {
		_, err := store.Get(ctx, "missing")
		require.ErrorIs(t, err, kv.ErrKeyNotFound)
	})

	t.Run("Put", func(t *testing.T) {
		require.NoError(t, store.Put(ctx, "app/put", []byte("data")))
		srv.mu.Lock()
		require.Equal(t, []byte("data"), srv.nodes["app/put"])
		srv.mu.Unlock()
	})

	t.Run("Delete", func(t *testing.T) {
		require.NoError(t, store.Delete(ctx, "app/key"))
		srv.mu.Lock()
		_, ok := srv.nodes["app/key"]
		srv.mu.Unlock()
		require.False(t, ok)
	})

	t.Run("Delete not found", func(t *testing.T) {
		err := store.Delete(ctx, "missing")
		require.ErrorIs(t, err, kv.ErrKeyNotFound)
	})

	t.Run("Exists", func(t *testing.T) {
		ok, err := store.Exists(ctx, "app/put")
		require.NoError(t, err)
		require.True(t, ok)

		ok, err = store.Exists(ctx, "missing")
		require.NoError(t, err)
		require.False(t, ok)
	})

	t.Run("List", func(t *testing.T) {
		srv.mu.Lock()
		srv.nodes["base/a"] = []byte("1")
		srv.nodes["base/b"] = []byte("2")
		srv.mu.Unlock()

		pairs, err := store.List(ctx, "base")
		require.NoError(t, err)
		require.Len(t, pairs, 2)
	})

	t.Run("List empty", func(t *testing.T) {
		_, err := store.List(ctx, "empty")
		require.ErrorIs(t, err, kv.ErrKeyNotFound)
	})

	t.Run("Close", func(t *testing.T) {
		require.NoError(t, store.Close())
	})
}
