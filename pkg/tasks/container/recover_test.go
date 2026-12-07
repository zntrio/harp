// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package container

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"zntr.io/harp/v2/pkg/sdk/cmdutil"
	"zntr.io/harp/v2/pkg/sdk/value"
	"zntr.io/harp/v2/pkg/sdk/value/encryption"

	// Imported for tests.
	_ "zntr.io/harp/v2/pkg/sdk/value/encryption/jwe"
	"zntr.io/harp/v2/pkg/sdk/value/identity"
	"zntr.io/harp/v2/pkg/sdk/value/mock"
	"zntr.io/harp/v2/pkg/tasks"
)

func TestRecoverTask_Run(t *testing.T) {
	type fields struct {
		JSONReader   tasks.ReaderProvider
		OutputWriter tasks.WriterProvider
		Transformer  value.Transformer
		JSONOutput   bool
	}
	type args struct {
		ctx context.Context
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		wantErr bool
	}{
		{
			name:    "nil",
			wantErr: true,
		},
		{
			name: "nil jsonReader",
			fields: fields{
				JSONReader: nil,
			},
			wantErr: true,
		},
		{
			name: "nil outputWriter",
			fields: fields{
				JSONReader:   cmdutil.FileReader("../../../test/fixtures/identity/security.v1.json"),
				OutputWriter: nil,
			},
			wantErr: true,
		},
		{
			name: "nil transformer",
			fields: fields{
				JSONReader:   cmdutil.FileReader("../../../test/fixtures/identity/security.v1.json"),
				OutputWriter: cmdutil.DiscardWriter(),
				Transformer:  nil,
			},
			wantErr: true,
		},
		{
			name: "jsonReader error",
			fields: fields{
				JSONReader:   cmdutil.FileReader("non-existent.json"),
				OutputWriter: cmdutil.DiscardWriter(),
				Transformer:  identity.Transformer(),
			},
			wantErr: true,
		},
		{
			name: "jsonReader not an identity",
			fields: fields{
				JSONReader:   cmdutil.FileReader("../../../test/fixtures/bundles/complete.json"),
				OutputWriter: cmdutil.DiscardWriter(),
				Transformer:  identity.Transformer(),
			},
			wantErr: true,
		},
		{
			name: "transformer error",
			fields: fields{
				JSONReader:   cmdutil.FileReader("../../../test/fixtures/identity/security.v1.json"),
				OutputWriter: cmdutil.DiscardWriter(),
				Transformer:  mock.Transformer(errors.New("test")),
			},
			wantErr: true,
		},
		{
			name: "outputWriter error",
			fields: fields{
				JSONReader: cmdutil.FileReader("../../../test/fixtures/identity/security.v1.json"),
				OutputWriter: func(ctx context.Context) (io.Writer, error) {
					return nil, errors.New("test")
				},
				Transformer: encryption.Must(encryption.FromKey("jwe:pbes2-hs512-a256kw:test")),
			},
			wantErr: true,
		},
		{
			name: "outputWriter closed",
			fields: fields{
				JSONReader:  cmdutil.FileReader("../../../test/fixtures/identity/security.v1.json"),
				Transformer: encryption.Must(encryption.FromKey("jwe:pbes2-hs512-a256kw:test")),
				OutputWriter: func(ctx context.Context) (io.Writer, error) {
					return cmdutil.NewClosedWriter(), nil
				},
			},
			wantErr: true,
		},
		{
			name: "outputWriter closed - json",
			fields: fields{
				JSONReader:  cmdutil.FileReader("../../../test/fixtures/identity/security.v1.json"),
				Transformer: encryption.Must(encryption.FromKey("jwe:pbes2-hs512-a256kw:test")),
				OutputWriter: func(ctx context.Context) (io.Writer, error) {
					return cmdutil.NewClosedWriter(), nil
				},
				JSONOutput: true,
			},
			wantErr: true,
		},
		// ---------------------------------------------------------------------
		{
			name: "valid - v1",
			fields: fields{
				JSONReader:   cmdutil.FileReader("../../../test/fixtures/identity/security.v1.json"),
				OutputWriter: cmdutil.DiscardWriter(),
				Transformer:  encryption.Must(encryption.FromKey("jwe:pbes2-hs512-a256kw:test")),
			},
			wantErr: false,
		},
		{
			name: "valid - v1 - json output",
			fields: fields{
				JSONReader:   cmdutil.FileReader("../../../test/fixtures/identity/security.v2.json"),
				OutputWriter: cmdutil.DiscardWriter(),
				Transformer:  encryption.Must(encryption.FromKey("jwe:pbes2-hs512-a256kw:test")),
				JSONOutput:   true,
			},
			wantErr: false,
		},
		{
			name: "valid - v2",
			fields: fields{
				JSONReader:   cmdutil.FileReader("../../../test/fixtures/identity/security.v2.json"),
				OutputWriter: cmdutil.DiscardWriter(),
				Transformer:  encryption.Must(encryption.FromKey("jwe:pbes2-hs512-a256kw:test")),
			},
			wantErr: false,
		},
		{
			name: "valid - v2 - json output",
			fields: fields{
				JSONReader:   cmdutil.FileReader("../../../test/fixtures/identity/security.v2.json"),
				OutputWriter: cmdutil.DiscardWriter(),
				Transformer:  encryption.Must(encryption.FromKey("jwe:pbes2-hs512-a256kw:test")),
				JSONOutput:   true,
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tr := &RecoverTask{
				JSONReader:   tt.fields.JSONReader,
				OutputWriter: tt.fields.OutputWriter,
				Transformer:  tt.fields.Transformer,
				JSONOutput:   tt.fields.JSONOutput,
			}
			if err := tr.Run(tt.args.ctx); (err != nil) != tt.wantErr {
				t.Errorf("RecoverTask.Run() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestRecoverTask_Run_V3(t *testing.T) {
	var out bytes.Buffer
	tr := &RecoverTask{
		JSONReader: cmdutil.FileReader("../../../test/fixtures/identity/security.v3.json"),
		OutputWriter: func(ctx context.Context) (io.Writer, error) {
			return &out, nil
		},
		Transformer: identity.Transformer(),
	}
	if err := tr.Run(context.Background()); err != nil {
		t.Fatalf("RecoverTask.Run() error = %v", err)
	}
	if !strings.Contains(out.String(), "v3.ck.") {
		t.Errorf("RecoverTask.Run() output = %q, want a v3.ck. container key", out.String())
	}
}
