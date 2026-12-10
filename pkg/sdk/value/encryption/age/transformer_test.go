// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package age

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"testing"

	"filippo.io/age"
	"github.com/golang/mock/gomock"
	"github.com/google/go-cmp/cmp"
)

func Test_Transformer_Age_InvalidKey(t *testing.T) {
	keys := []string{
		"",
		"foo",
		"123456",
		"age-recipients:age1ce20pmz8z0ue97v7rz838v6pcpvzqan30lr40tjlzy40ez8eldrqf2zuxe",
	}
	for _, k := range keys {
		key := k
		t.Run(fmt.Sprintf("key `%s`", key), func(t *testing.T) {
			underTest, err := Transformer(key)
			if err == nil {
				t.Fatalf("Transformer should raise an error with key `%s`", key)
			}
			if underTest != nil {
				t.Fatalf("Transformer instance should be nil")
			}
		})
	}
}

func Test_Transformer_From(t *testing.T) {
	identity := `age-identity:AGE-SECRET-KEY-1W8E69DQEVASNK68FX7C6QLD99KTG96RHWW0EZ3RD0L29AHV4S84QHUAP4C`
	// recipient := `age-recipients:age1ce20pmz8z0ue97v7rz838v6pcpvzqan30lr40tjlzy40ez8eldrqf2zuxe`

	// Prepare testcases
	testCases := []struct {
		name    string
		input   []byte
		wantErr bool
		want    []byte
	}{
		{
			name:    "Invalid encrypted payload",
			input:   []byte("bad-encryption-payload"),
			wantErr: true,
		},
		{
			name: "valid",
			input: []byte(`-----BEGIN AGE ENCRYPTED FILE-----
YWdlLWVuY3J5cHRpb24ub3JnL3YxCi0+IFgyNTUxOSBFeERxdmZ1SzAzZmVsSWtz
Si9XMVNaV2tLcEdCZUdOQy9RL2dmTnZsbGk4Ci9mcE1DVTZWQTdaenRhSVdQMjZP
ZGpCbmZiUkgzY0NXQk8rT25yQjA1b2sKLS0tIFJNT1R1WlZOTEpnZUNVRTFLZ3Nq
bkZqYUc4NHl2VGJuQU1SeEd5bkFoWmcKV6dwry0emJOt19Jh5IPGKiOzYmJ6AVA2
7aMKPOZ+rMNcgne6
-----END AGE ENCRYPTED FILE-----`),
			wantErr: false,
			want:    []byte("test"),
		},
	}

	// For each testcase
	for _, tc := range testCases {
		testCase := tc
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			// Initialize mock
			ctx := context.Background()

			// Initialize transformer
			underTest, err := Transformer(identity)
			if err != nil {
				t.Fatalf("unable to initialize transformer: %v", err)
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
			if diff := cmp.Diff(got, testCase.want); diff != "" {
				t.Errorf("%q. Age.From():\n-got/+want\ndiff %s", testCase.name, diff)
			}
		})
	}
}

func Test_Transformer_To(t *testing.T) {
	hi, err := age.GenerateHybridIdentity()
	if err != nil {
		t.Fatalf("unable to generate hybrid identity: %v", err)
	}
	identity := "age-identity:" + hi.String()
	recipient := "age-recipients:" + hi.Recipient().String()

	// Prepare testcases
	testCases := []struct {
		name    string
		input   []byte
		wantErr bool
		want    []byte
	}{
		{
			name:    "Valid payload",
			input:   []byte("test"),
			wantErr: false,
		},
	}

	// For each testcase
	for _, tc := range testCases {
		testCase := tc
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			// Initialize mock
			ctx := context.Background()

			// Initialize transformer
			encrypt, err := Transformer(recipient)
			if err != nil {
				t.Fatalf("unable to initialize transformer: %v", err)
			}

			// Do the call
			got, err := encrypt.To(ctx, testCase.input)

			// Assert results expectations
			if (err != nil) != testCase.wantErr {
				t.Errorf("error during the call, error = %v, wantErr %v", err, testCase.wantErr)
				return
			}
			if testCase.wantErr {
				return
			}

			// Initialize transformer
			decrypt, err := Transformer(identity)
			if err != nil {
				t.Fatalf("unable to initialize transformer: %v", err)
			}

			out, err := decrypt.From(ctx, got)
			if err != nil {
				t.Errorf("error during the Age.From() call, error = %v", err)
			}
			if diff := cmp.Diff(out, testCase.input); diff != "" {
				t.Errorf("%q. Age.To():\n-got/+want\ndiff %s", testCase.name, diff)
			}
		})
	}
}

func Test_To_NoRecipients(t *testing.T) {
	tf := &ageTransformer{}
	if _, err := tf.To(context.Background(), []byte("hello")); err == nil ||
		!strings.Contains(err.Error(), "no recipients specified") {
		t.Fatalf("expected no-recipients error, got %v", err)
	}
}

func Test_From_NoIdentities(t *testing.T) {
	tf := &ageTransformer{}
	if _, err := tf.From(context.Background(), []byte("hello")); err == nil ||
		!strings.Contains(err.Error(), "no identities specified") {
		t.Fatalf("expected no-identities error, got %v", err)
	}
}

func Test_From_NonArmor(t *testing.T) {
	hi, err := age.GenerateHybridIdentity()
	if err != nil {
		t.Fatalf("unable to generate hybrid identity: %v", err)
	}

	// Encrypt without armor to exercise the non-armor branch of From.
	var buf bytes.Buffer
	w, err := age.Encrypt(&buf, hi.Recipient())
	if err != nil {
		t.Fatalf("unable to encrypt: %v", err)
	}
	if _, err := w.Write([]byte("non-armor secret")); err != nil {
		t.Fatalf("unable to write: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("unable to close: %v", err)
	}

	tf, err := Transformer("age-identity:" + hi.String())
	if err != nil {
		t.Fatalf("unable to build transformer: %v", err)
	}
	got, err := tf.From(context.Background(), buf.Bytes())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(got) != "non-armor secret" {
		t.Fatalf("unexpected plaintext: %s", got)
	}
}

func Test_From_DecryptError(t *testing.T) {
	hi, err := age.GenerateHybridIdentity()
	if err != nil {
		t.Fatalf("unable to generate hybrid identity: %v", err)
	}
	tf, err := Transformer("age-identity:" + hi.String())
	if err != nil {
		t.Fatalf("unable to build transformer: %v", err)
	}
	if _, err := tf.From(context.Background(), []byte("this is not age ciphertext")); err == nil {
		t.Fatal("expected a decrypt error")
	}
}

func Test_To_PayloadTooLarge(t *testing.T) {
	hi, err := age.GenerateHybridIdentity()
	if err != nil {
		t.Fatalf("unable to generate hybrid identity: %v", err)
	}
	tf, err := Transformer("age-recipients:" + hi.Recipient().String())
	if err != nil {
		t.Fatalf("unable to build transformer: %v", err)
	}
	// Input larger than the 25MB payload cap must be rejected.
	huge := bytes.Repeat([]byte("a"), 25*1024*1024+1)
	if _, err := tf.To(context.Background(), huge); err == nil {
		t.Fatal("expected a payload-too-large error")
	}
}

func Test_Transformer_InvalidHybridIdentity(t *testing.T) {
	if _, err := Transformer("age-identity:AGE-SECRET-KEY-PQ-notavalidkey"); err == nil {
		t.Fatal("expected an invalid identity error")
	}
}

func Test_Transformer_InvalidX25519Identity(t *testing.T) {
	if _, err := Transformer("age-identity:not-a-valid-x25519-key"); err == nil {
		t.Fatal("expected an invalid identity error")
	}
}

func Test_Transformer_PrefixNotSupported(t *testing.T) {
	if _, err := Transformer("unknown-prefix:key"); err == nil ||
		!strings.Contains(err.Error(), "prefix not supported") {
		t.Fatalf("expected prefix-not-supported error, got %v", err)
	}
}
