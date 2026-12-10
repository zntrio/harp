// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package diagnostic

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func Test_Config_Validate(t *testing.T) {
	var c Config
	if err := c.Validate(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func Test_Register_PProf(t *testing.T) {
	var c Config
	c.PProf.Enabled = true
	r := http.NewServeMux()

	cancel, err := Register(context.Background(), &c, r)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer cancel()

	// The pprof handlers must be reachable.
	srv := httptest.NewServer(r)
	defer srv.Close()

	resp, err := srv.Client().Get(srv.URL + "/debug/pprof")
	if err != nil {
		t.Fatalf("unable to reach pprof handler: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("unexpected status: %d", resp.StatusCode)
	}
}

func Test_Register_GOPSRemote(t *testing.T) {
	var c Config
	c.GOPS.Enabled = true
	c.GOPS.RemoteURL = "127.0.0.1:0"
	r := http.NewServeMux()

	cancel, err := Register(context.Background(), &c, r)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	cancel()
}

func Test_Register_GOPSLocal(t *testing.T) {
	var c Config
	c.GOPS.Enabled = true
	r := http.NewServeMux()

	cancel, err := Register(context.Background(), &c, r)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	cancel()
}

func Test_Register_Disabled(t *testing.T) {
	var c Config
	r := http.NewServeMux()

	cancel, err := Register(context.Background(), &c, r)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	cancel()
}
