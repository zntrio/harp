// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package zookeeper

import (
	"context"
	"errors"
	"net"
	"strings"
	"testing"

	zk "github.com/go-zookeeper/zk"
	"github.com/stretchr/testify/require"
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

func newDeadConn(t *testing.T) *zk.Conn {
	t.Helper()
	conn, _, err := zk.Connect([]string{deadAddr(t)}, 100)
	if err != nil {
		t.Fatalf("unable to connect: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	return conn
}

func Test_ZooKeeper_DeadEndpoint(t *testing.T) {
	conn := newDeadConn(t)
	store := Store(conn)
	ctx := context.Background()

	if _, err := store.Get(ctx, "key"); err == nil ||
		!strings.Contains(err.Error(), "unable to retrieve") {
		t.Fatalf("expected Get error, got %v", err)
	}
	if err := store.Put(ctx, "key", []byte("value")); err == nil {
		t.Fatalf("expected Put error, got %v", err)
	}
	if err := store.Delete(ctx, "key"); err == nil ||
		!strings.Contains(err.Error(), "unable to delete") {
		t.Fatalf("expected Delete error, got %v", err)
	}
	if _, err := store.Exists(ctx, "key"); err == nil ||
		!strings.Contains(err.Error(), "unable to check key") {
		t.Fatalf("expected Exists error, got %v", err)
	}
	if _, err := store.List(ctx, "base"); err == nil ||
		!strings.Contains(err.Error(), "unable to list keys") {
		t.Fatalf("expected List error, got %v", err)
	}
}

func Test_ZooKeeper_Store_Normalize(t *testing.T) {
	d := &zkDriver{}
	if got := d.normalize("path/to/key"); got != "/path/to/key" {
		t.Fatalf("normalize = %q, want %q", got, "/path/to/key")
	}
	if got := d.normalize("key"); got != "/key" {
		t.Fatalf("normalize = %q, want %q", got, "/key")
	}
}

func Test_ZooKeeper_Store(t *testing.T) {
	if Store(nil) == nil {
		t.Fatal("expected a store")
	}
}

func Test_ZooKeeper_Close_NilClient(t *testing.T) {
	d := &zkDriver{client: nil}
	if err := d.Close(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func Test_ZooKeeper_Close_DeadConn(t *testing.T) {
	d := &zkDriver{client: newDeadConn(t)}
	if err := d.Close(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func Test_ZooKeeper_CreateFullPath(t *testing.T) {
	d := &zkDriver{client: newDeadConn(t)}
	if err := d.createFullPath([]string{"a", "b"}); err == nil {
		t.Fatal("expected an error from a dead connection")
	}
}

type fakeZK struct {
	nodes         map[string][]byte
	getErr        error
	setErr        error
	createErr     error
	deleteErr     error
	existsErr     error
	childrenErr   error
	ghost         []string
	childrenCalls int
}

func (f *fakeZK) Get(path string) ([]byte, *zk.Stat, error) {
	if f.getErr != nil {
		return nil, nil, f.getErr
	}
	v, ok := f.nodes[path]
	if !ok {
		return nil, nil, zk.ErrNoNode
	}
	return v, &zk.Stat{Version: 1}, nil
}

func (f *fakeZK) Set(path string, data []byte, _ int32) (*zk.Stat, error) {
	if f.setErr != nil {
		return nil, f.setErr
	}
	if _, ok := f.nodes[path]; !ok {
		return nil, zk.ErrNoNode
	}
	f.nodes[path] = data
	return &zk.Stat{Version: 2}, nil
}

func (f *fakeZK) Create(path string, data []byte, _ int32, _ []zk.ACL) (string, error) {
	if f.createErr != nil {
		return "", f.createErr
	}
	if _, ok := f.nodes[path]; ok {
		return "", zk.ErrNodeExists
	}
	f.nodes[path] = data
	return path, nil
}

func (f *fakeZK) Delete(path string, _ int32) error {
	if f.deleteErr != nil {
		return f.deleteErr
	}
	if _, ok := f.nodes[path]; !ok {
		return zk.ErrNoNode
	}
	delete(f.nodes, path)
	return nil
}

func (f *fakeZK) Exists(path string) (bool, *zk.Stat, error) {
	if f.existsErr != nil {
		return false, nil, f.existsErr
	}
	_, ok := f.nodes[path]
	return ok, &zk.Stat{}, nil
}

func (f *fakeZK) Children(path string) ([]string, *zk.Stat, error) {
	if f.childrenErr != nil {
		return nil, nil, f.childrenErr
	}
	f.childrenCalls++
	if f.childrenCalls == 1 && len(f.ghost) > 0 {
		return f.ghost, &zk.Stat{Version: 1}, nil
	}

	prefix := strings.TrimSuffix(path, "/") + "/"
	out := []string{}
	seen := map[string]bool{}
	for k := range f.nodes {
		if rest, ok := strings.CutPrefix(k, prefix); ok {
			name := rest
			if before, _, hasSep := strings.Cut(rest, "/"); hasSep {
				name = before
			}
			if name != "" && !seen[name] {
				seen[name] = true
				out = append(out, name)
			}
		}
	}
	if len(out) == 0 {
		// Mimic ZooKeeper: listing an unknown path is an error.
		return nil, nil, zk.ErrNoNode
	}
	return out, &zk.Stat{Version: 1}, nil
}

func (f *fakeZK) Close() {}

func TestZKDriver_Get(t *testing.T) {
	t.Run("happy path", func(t *testing.T) {
		d := &zkDriver{client: &fakeZK{nodes: map[string][]byte{"/a/b": []byte("v")}}}
		pair, err := d.Get(context.Background(), "a/b")
		require.NoError(t, err)
		require.Equal(t, "a/b", pair.Key)
		require.Equal(t, []byte("v"), pair.Value)
		require.Equal(t, uint64(1), pair.Version)
	})

	t.Run("not found", func(t *testing.T) {
		d := &zkDriver{client: &fakeZK{nodes: map[string][]byte{}}}
		_, err := d.Get(context.Background(), "a/b")
		require.ErrorIs(t, err, kv.ErrKeyNotFound)
	})

	t.Run("backend error", func(t *testing.T) {
		d := &zkDriver{client: &fakeZK{nodes: map[string][]byte{}, getErr: errors.New("boom")}}
		_, err := d.Get(context.Background(), "a/b")
		require.Error(t, err)
		require.Contains(t, err.Error(), "unable to retrieve")
	})
}

func TestZKDriver_Put(t *testing.T) {
	t.Run("creates hierarchy", func(t *testing.T) {
		f := &fakeZK{nodes: map[string][]byte{}}
		d := &zkDriver{client: f}
		require.NoError(t, d.Put(context.Background(), "a/b", []byte("v")))
		require.Equal(t, []byte("v"), f.nodes["/a/b"])
		require.Equal(t, []byte{}, f.nodes["/a"])
	})

	t.Run("updates existing", func(t *testing.T) {
		f := &fakeZK{nodes: map[string][]byte{"/a/b": []byte("old")}}
		d := &zkDriver{client: f}
		require.NoError(t, d.Put(context.Background(), "a/b", []byte("new")))
		require.Equal(t, []byte("new"), f.nodes["/a/b"])
	})

	t.Run("set error", func(t *testing.T) {
		f := &fakeZK{nodes: map[string][]byte{"/a/b": []byte("old")}, setErr: errors.New("boom")}
		d := &zkDriver{client: f}
		err := d.Put(context.Background(), "a/b", []byte("new"))
		require.Error(t, err)
		require.Contains(t, err.Error(), "unable to set")
	})

	t.Run("create hierarchy error", func(t *testing.T) {
		f := &fakeZK{nodes: map[string][]byte{}, createErr: errors.New("boom")}
		d := &zkDriver{client: f}
		err := d.Put(context.Background(), "a/b", []byte("v"))
		require.Error(t, err)
		require.Contains(t, err.Error(), "unable to create the complete path")
	})
}

func TestZKDriver_Delete(t *testing.T) {
	t.Run("happy path", func(t *testing.T) {
		f := &fakeZK{nodes: map[string][]byte{"/a/b": []byte("v")}}
		d := &zkDriver{client: f}
		require.NoError(t, d.Delete(context.Background(), "a/b"))
		require.Len(t, f.nodes, 0)
	})

	t.Run("not found", func(t *testing.T) {
		d := &zkDriver{client: &fakeZK{nodes: map[string][]byte{}}}
		err := d.Delete(context.Background(), "a/b")
		require.ErrorIs(t, err, kv.ErrKeyNotFound)
	})

	t.Run("backend error", func(t *testing.T) {
		d := &zkDriver{client: &fakeZK{nodes: map[string][]byte{}, deleteErr: errors.New("boom")}}
		err := d.Delete(context.Background(), "a/b")
		require.Error(t, err)
		require.Contains(t, err.Error(), "unable to delete")
	})
}

func TestZKDriver_Exists(t *testing.T) {
	t.Run("true", func(t *testing.T) {
		d := &zkDriver{client: &fakeZK{nodes: map[string][]byte{"/a/b": []byte("v")}}}
		ok, err := d.Exists(context.Background(), "a/b")
		require.NoError(t, err)
		require.True(t, ok)
	})

	t.Run("false", func(t *testing.T) {
		d := &zkDriver{client: &fakeZK{nodes: map[string][]byte{}}}
		ok, err := d.Exists(context.Background(), "a/b")
		require.NoError(t, err)
		require.False(t, ok)
	})

	t.Run("backend error", func(t *testing.T) {
		d := &zkDriver{client: &fakeZK{nodes: map[string][]byte{}, existsErr: errors.New("boom")}}
		_, err := d.Exists(context.Background(), "a/b")
		require.Error(t, err)
		require.Contains(t, err.Error(), "unable to check")
	})
}

func TestZKDriver_List(t *testing.T) {
	t.Run("happy path", func(t *testing.T) {
		f := &fakeZK{nodes: map[string][]byte{
			"/base/a": []byte("1"),
			"/base/b": []byte("2"),
		}}
		d := &zkDriver{client: f}
		pairs, err := d.List(context.Background(), "base")
		require.NoError(t, err)
		require.Len(t, pairs, 2)
	})

	t.Run("not found", func(t *testing.T) {
		d := &zkDriver{client: &fakeZK{nodes: map[string][]byte{}}}
		_, err := d.List(context.Background(), "base")
		require.ErrorIs(t, err, kv.ErrKeyNotFound)
	})

	t.Run("backend error", func(t *testing.T) {
		d := &zkDriver{client: &fakeZK{nodes: map[string][]byte{}, childrenErr: errors.New("boom")}}
		_, err := d.List(context.Background(), "base")
		require.Error(t, err)
		require.Contains(t, err.Error(), "unable to list")
	})

	t.Run("skips vanishing children", func(t *testing.T) {
		// The first listing reports a child that cannot be read; the driver
		// retries and settles on the real children.
		f := &fakeZK{
			nodes: map[string][]byte{"/base/real": []byte("1")},
			ghost: []string{"ghost"},
		}
		d := &zkDriver{client: f}
		pairs, err := d.List(context.Background(), "base")
		require.NoError(t, err)
		require.Len(t, pairs, 1)
		require.Equal(t, "base/real", pairs[0].Key)
	})

	t.Run("propagates read error", func(t *testing.T) {
		f := &fakeZK{
			nodes:  map[string][]byte{},
			ghost:  []string{"ghost"},
			getErr: errors.New("boom"),
		}
		d := &zkDriver{client: f}
		_, err := d.List(context.Background(), "base")
		require.Error(t, err)
		require.Contains(t, err.Error(), "unable to retrieve")
	})
}

func TestZKDriver_Close(t *testing.T) {
	d := &zkDriver{client: &fakeZK{nodes: map[string][]byte{}}}
	require.NoError(t, d.Close())
}
