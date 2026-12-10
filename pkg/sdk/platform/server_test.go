// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package platform

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/oklog/run"
)

func Test_instrumentServer_DiagnosticDisabled(t *testing.T) {
	srv := &Server{}
	srv.Instrumentation.Diagnostic.Enabled = false

	mux := instrumentServer(context.Background(), srv)
	if mux == nil {
		t.Fatal("expected a mux")
	}
}

func Test_instrumentServer_DiagnosticEnabled(t *testing.T) {
	srv := &Server{}
	srv.Instrumentation.Diagnostic.Enabled = true
	srv.Instrumentation.Diagnostic.Config.PProf.Enabled = true

	mux := instrumentServer(context.Background(), srv)
	if mux == nil {
		t.Fatal("expected a mux")
	}
}

// Test_Serve drives Serve with a Builder that fails immediately so the run
// group unwinds and Serve returns. Serve calls reloader.Create exactly once per
// process, so this is a single test.
func Test_Serve(t *testing.T) {
	sentinel := errors.New("stop now")

	srv := &Server{
		Name:     "test",
		Version:  "0.0.1",
		Revision: "abc",
		Network:  "tcp",
		Address:  "127.0.0.1:0",
		Builder: func(ln net.Listener, group *run.Group) {
			group.Add(
				func() error { return sentinel },
				func(error) {},
			)
		},
	}
	srv.Instrumentation.Network = "tcp"
	srv.Instrumentation.Listen = "127.0.0.1:0"

	done := make(chan error, 1)
	go func() {
		done <- Serve(context.Background(), srv)
	}()

	select {
	case err := <-done:
		if !errors.Is(err, sentinel) {
			t.Fatalf("expected sentinel error, got %v", err)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("Serve did not return in time")
	}
}
