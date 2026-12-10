// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package envelope

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"zntr.io/harp/v2/pkg/sdk/value"
	"zntr.io/harp/v2/pkg/sdk/value/encryption/secretbox"
	"zntr.io/harp/v2/pkg/sdk/value/mock"
)

type testEnvelopeService struct{}

func (s *testEnvelopeService) Encrypt(_ context.Context, data []byte) ([]byte, error) {
	return []byte(base64.URLEncoding.EncodeToString(data)), nil
}

func (s *testEnvelopeService) Decrypt(_ context.Context, data []byte) ([]byte, error) {
	return base64.URLEncoding.DecodeString(string(data))
}

// -----------------------------------------------------------------------------

func Test_Envelope_From(t *testing.T) {
	testCases := []struct {
		name    string
		input   []byte
		wantErr bool
		want    []byte
	}{
		{
			name:    "Nil input",
			input:   nil,
			wantErr: true,
		},
		{
			name:    "Payload",
			input:   []byte("foo"),
			wantErr: true,
		},
	}

	for _, tc := range testCases {
		testCase := tc
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			// Arm mock
			ctx := context.Background()
			envelopeService := &testEnvelopeService{}

			underTest, err := Transformer(envelopeService, secretbox.Transformer)
			if err != nil {
				t.Errorf("error during transformer initialization, error = %v", err)
				return
			}

			// Do the call
			got, err := underTest.From(ctx, testCase.input)

			// Assert results expectations
			if (err != nil) != testCase.wantErr {
				t.Errorf("error during the call, error = %v, wantErr %v", err, testCase.wantErr)
				return
			}
			if testCase.wantErr {
				return
			}
			if diff := cmp.Diff(got, testCase.input); diff != "" {
				t.Errorf("%q. Envelope.From():\n-got/+want\ndiff %s", testCase.name, diff)
			}
		})
	}
}

func Test_Envelope_To_From(t *testing.T) {
	testCases := []struct {
		name    string
		input   []byte
		wantErr bool
		want    []byte
	}{
		{
			name:    "Nil input",
			input:   nil,
			wantErr: false,
		},
		{
			name:    "Payload",
			input:   []byte("foo"),
			wantErr: false,
		},
	}

	for _, tc := range testCases {
		testCase := tc
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			// Arm mock
			ctx := context.Background()
			envelopeService := &testEnvelopeService{}

			underTest, err := Transformer(envelopeService, secretbox.Transformer)
			if err != nil {
				t.Errorf("error during transformer initialization, error = %v", err)
				return
			}

			// Do the call
			got, err := underTest.To(ctx, testCase.input)

			// Assert results expectations
			if (err != nil) != testCase.wantErr {
				t.Errorf("error during the call, error = %v, wantErr %v", err, testCase.wantErr)
				return
			}
			if testCase.wantErr {
				return
			}

			clearText, err := underTest.From(ctx, got)
			if err != nil {
				t.Errorf("error during the Fernet.From() call, error = %v", err)
			}
			if diff := cmp.Diff(clearText, testCase.input); diff != "" {
				t.Errorf("%q. Envelope.To/From():\n-got/+want\ndiff %s", testCase.name, diff)
			}
		})
	}
}

type testErrorEnvelopeService struct{}

func (s *testErrorEnvelopeService) Encrypt(_ context.Context, data []byte) ([]byte, error) {
	return nil, fmt.Errorf("foo")
}

func (s *testErrorEnvelopeService) Decrypt(_ context.Context, data []byte) ([]byte, error) {
	return nil, fmt.Errorf("foo")
}

func Test_Envelope_Service_Error(t *testing.T) {
	testCases := []struct {
		name    string
		input   []byte
		wantErr bool
		want    []byte
	}{
		{
			name:    "Nil input",
			input:   nil,
			wantErr: true,
		},
		{
			name:    "Payload",
			input:   []byte("foo"),
			wantErr: true,
		},
	}

	for _, tc := range testCases {
		testCase := tc
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			// Arm mock
			ctx := context.Background()
			envelopeService := &testErrorEnvelopeService{}

			underTest, err := Transformer(envelopeService, secretbox.Transformer)
			if err != nil {
				t.Errorf("error during transformer initialization, error = %v", err)
				return
			}

			// Do the call
			got, err := underTest.To(ctx, testCase.input)

			// Assert results expectations
			if (err != nil) != testCase.wantErr {
				t.Errorf("error during the call, error = %v, wantErr %v", err, testCase.wantErr)
				return
			}
			if testCase.wantErr {
				return
			}

			clearText, err := underTest.From(ctx, got)
			if err != nil {
				t.Errorf("error during the Fernet.From() call, error = %v", err)
			}
			if diff := cmp.Diff(clearText, testCase.input); diff != "" {
				t.Errorf("%q. Envelope.To/From():\n-got/+want\ndiff %s", testCase.name, diff)
			}
		})
	}
}

func Test_Envelope_Transformer_Error(t *testing.T) {
	testCases := []struct {
		name    string
		input   []byte
		wantErr bool
		want    []byte
	}{
		{
			name:    "Nil input",
			input:   nil,
			wantErr: true,
		},
		{
			name:    "Payload",
			input:   []byte("foo"),
			wantErr: true,
		},
	}

	for _, tc := range testCases {
		testCase := tc
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			// Arm mock
			ctx := context.Background()
			envelopeService := &testEnvelopeService{}

			underTest, err := Transformer(envelopeService, func(string) (value.Transformer, error) {
				return nil, fmt.Errorf("foo")
			})
			if err != nil {
				t.Errorf("error during transformer initialization, error = %v", err)
				return
			}

			// Do the call
			got, err := underTest.To(ctx, testCase.input)

			// Assert results expectations
			if (err != nil) != testCase.wantErr {
				t.Errorf("error during the call, error = %v, wantErr %v", err, testCase.wantErr)
				return
			}
			if testCase.wantErr {
				return
			}

			clearText, err := underTest.From(ctx, got)
			if err != nil {
				t.Errorf("error during the Fernet.From() call, error = %v", err)
			}
			if diff := cmp.Diff(clearText, testCase.input); diff != "" {
				t.Errorf("%q. Envelope.To/From():\n-got/+want\ndiff %s", testCase.name, diff)
			}
		})
	}
}

type errorEnvelopeService struct{}

func (s *errorEnvelopeService) Encrypt(context.Context, []byte) ([]byte, error) {
	return nil, errors.New("encrypt boom")
}

func (s *errorEnvelopeService) Decrypt(context.Context, []byte) ([]byte, error) {
	return nil, errors.New("decrypt boom")
}

// failingFactory returns an error instead of a transformer.
func failingFactory(string) (value.Transformer, error) {
	return nil, errors.New("factory boom")
}

// payloadTransformerFactory returns a transformer whose To/From always fail.
func payloadTransformerFactory(string) (value.Transformer, error) {
	return mock.Transformer(errors.New("payload boom")), nil
}

func Test_To_EncryptError(t *testing.T) {
	ut, err := Transformer(&errorEnvelopeService{}, secretbox.Transformer)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := ut.To(context.Background(), []byte("foo")); err == nil ||
		!strings.Contains(err.Error(), "unable to encrypt dek") {
		t.Fatalf("expected encrypt-dek error, got %v", err)
	}
}

func Test_To_FactoryError(t *testing.T) {
	ut, err := Transformer(&testEnvelopeService{}, failingFactory)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := ut.To(context.Background(), []byte("foo")); err == nil ||
		!strings.Contains(err.Error(), "unable to initialize payload transformer") {
		t.Fatalf("expected factory error, got %v", err)
	}
}

func Test_To_PayloadError(t *testing.T) {
	ut, err := Transformer(&testEnvelopeService{}, payloadTransformerFactory)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := ut.To(context.Background(), []byte("foo")); err == nil ||
		!strings.Contains(err.Error(), "unable to encrypt data using dek") {
		t.Fatalf("expected payload error, got %v", err)
	}
}

// validInput produces a well-formed envelope ciphertext using the working service.
func validInput(t *testing.T) []byte {
	t.Helper()
	ut, err := Transformer(&testEnvelopeService{}, secretbox.Transformer)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	in, err := ut.To(context.Background(), []byte("foo"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	return in
}

func Test_From_DecryptError(t *testing.T) {
	in := validInput(t)
	ut, err := Transformer(&errorEnvelopeService{}, secretbox.Transformer)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := ut.From(context.Background(), in); err == nil ||
		!strings.Contains(err.Error(), "unable to decrypt dek") {
		t.Fatalf("expected decrypt-dek error, got %v", err)
	}
}

func Test_From_FactoryError(t *testing.T) {
	in := validInput(t)
	ut, err := Transformer(&testEnvelopeService{}, failingFactory)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := ut.From(context.Background(), in); err == nil ||
		!strings.Contains(err.Error(), "unable to initialize payload transformer") {
		t.Fatalf("expected factory error, got %v", err)
	}
}

func Test_From_PayloadError(t *testing.T) {
	in := validInput(t)
	ut, err := Transformer(&testEnvelopeService{}, payloadTransformerFactory)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := ut.From(context.Background(), in); err == nil {
		t.Fatal("expected a delegated payload error")
	}
}
