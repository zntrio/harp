// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package reloader

import (
	"context"
	"errors"
	"runtime"
	"testing"
	"time"

	"github.com/oklog/run"
)

// Test_Reloader exercises Create, Listen and SetupGracefulRestart. Create is a
// process-wide singleton (tableflip allows a single Upgrader), so all assertions
// live in a single test.
func Test_Reloader(t *testing.T) {
	r := Create(context.Background())
	if r == nil {
		t.Fatal("expected a reloader instance")
	}

	// Listen creates a real listener.
	ln, err := r.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("unable to listen: %v", err)
	}
	if ln.Addr() == nil {
		t.Fatal("expected a bound listener")
	}
	if err := ln.Close(); err != nil {
		t.Fatalf("unable to close listener: %v", err)
	}

	if runtime.GOOS == "windows" {
		t.Skip("graceful restart is not supported on windows")
	}

	// SetupGracefulRestart registers an actor that terminates when the context
	// is canceled. Run the group and cancel to drive the actor to completion.
	var group run.Group
	ctx, cancel := context.WithCancel(context.Background())
	r.SetupGracefulRestart(ctx, &group)

	done := make(chan error, 1)
	go func() { done <- group.Run() }()

	// Give the actor time to start, then cancel the context.
	time.Sleep(50 * time.Millisecond)
	cancel()

	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("group.Run did not return in time")
	}
}
