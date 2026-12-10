// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package tlsconfig

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/pkg/errors"
	"go.step.sm/crypto/pemutil"
)

func generateCA(t *testing.T) (certPEM, keyPEM []byte, caCert *x509.Certificate, caKey *ecdsa.PrivateKey) {
	t.Helper()
	caKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("unable to generate CA key: %v", err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "test-ca"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature,
		BasicConstraintsValid: true,
		IsCA:                  true,
	}
	derBytes, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &caKey.PublicKey, caKey)
	if err != nil {
		t.Fatalf("unable to create CA certificate: %v", err)
	}
	certPEM = pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: derBytes})
	keyDER, err := x509.MarshalECPrivateKey(caKey)
	if err != nil {
		t.Fatalf("unable to marshal CA key: %v", err)
	}
	keyPEM = pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})
	caCert, err = x509.ParseCertificate(derBytes)
	if err != nil {
		t.Fatalf("unable to parse CA certificate: %v", err)
	}
	return certPEM, keyPEM, caCert, caKey
}

func generateLeaf(t *testing.T, caCert *x509.Certificate, caKey *ecdsa.PrivateKey) (certPEM, keyPEM []byte) {
	t.Helper()
	leafKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("unable to generate leaf key: %v", err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(2),
		Subject:      pkix.Name{CommonName: "test-leaf"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
		DNSNames:     []string{"localhost"},
	}
	derBytes, err := x509.CreateCertificate(rand.Reader, tmpl, caCert, &leafKey.PublicKey, caKey)
	if err != nil {
		t.Fatalf("unable to create leaf certificate: %v", err)
	}
	certPEM = pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: derBytes})
	keyDER, err := x509.MarshalECPrivateKey(leafKey)
	if err != nil {
		t.Fatalf("unable to marshal leaf key: %v", err)
	}
	keyPEM = pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})
	return certPEM, keyPEM
}

func generateEncryptedKey(t *testing.T, passphrase string) []byte {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("unable to generate key: %v", err)
	}
	derBytes, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatalf("unable to marshal key: %v", err)
	}
	block, err := pemutil.EncryptPKCS8PrivateKey(rand.Reader, derBytes, []byte(passphrase), x509.PEMCipherAES256)
	if err != nil {
		t.Fatalf("unable to encrypt key: %v", err)
	}
	return pem.EncodeToMemory(block)
}

func writeFile(t *testing.T, dir, name string, content []byte) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatalf("unable to write %s: %v", name, err)
	}
	return path
}

func Test_SystemCertPool(t *testing.T) {
	pool, err := SystemCertPool()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if pool == nil {
		t.Fatal("expected a cert pool")
	}
}

func Test_Defaults(t *testing.T) {
	srv := ServerDefault()
	if srv.MinVersion != tls.VersionTLS12 || len(srv.CipherSuites) == 0 {
		t.Fatalf("unexpected server default: %+v", srv)
	}
	cli := ClientDefault()
	if cli.MinVersion != tls.VersionTLS12 || len(cli.CipherSuites) == 0 {
		t.Fatalf("unexpected client default: %+v", cli)
	}
	if len(DefaultServerAcceptedCiphers) == 0 {
		t.Fatal("expected default server accepted ciphers")
	}
}

func Test_certPool(t *testing.T) {
	caPEM, _, _, _ := generateCA(t)
	dir := t.TempDir()
	caFile := writeFile(t, dir, "ca.pem", caPEM)

	t.Run("exclusive", func(t *testing.T) {
		pool, err := certPool(caFile, true)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if pool == nil {
			t.Fatal("expected a pool")
		}
	})

	t.Run("non-exclusive", func(t *testing.T) {
		pool, err := certPool(caFile, false)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if pool == nil {
			t.Fatal("expected a pool")
		}
	})

	t.Run("missing file", func(t *testing.T) {
		if _, err := certPool(filepath.Join(dir, "nope.pem"), true); err == nil ||
			!strings.Contains(err.Error(), "could not read CA certificate") {
			t.Fatalf("expected read error, got %v", err)
		}
	})

	t.Run("invalid pem", func(t *testing.T) {
		bad := writeFile(t, dir, "bad.pem", []byte("not a certificate"))
		if _, err := certPool(bad, true); err == nil ||
			!strings.Contains(err.Error(), "failed to append certificates") {
			t.Fatalf("expected append error, got %v", err)
		}
	})
}

func Test_isValidMinVersion(t *testing.T) {
	if !isValidMinVersion(tls.VersionTLS12) {
		t.Fatal("expected TLS1.2 to be valid")
	}
	if isValidMinVersion(0xdead) {
		t.Fatal("expected 0xdead to be invalid")
	}
}

func Test_adjustMinVersion(t *testing.T) {
	t.Run("zero is a no-op", func(t *testing.T) {
		cfg := &tls.Config{MinVersion: tls.VersionTLS12}
		if err := adjustMinVersion(&Options{MinVersion: 0}, cfg); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if cfg.MinVersion != tls.VersionTLS12 {
			t.Fatalf("expected unchanged min version, got %x", cfg.MinVersion)
		}
	})

	t.Run("invalid version", func(t *testing.T) {
		cfg := &tls.Config{MinVersion: tls.VersionTLS12}
		if err := adjustMinVersion(&Options{MinVersion: 0xdead}, cfg); err == nil ||
			!strings.Contains(err.Error(), "invalid minimum TLS version") {
			t.Fatalf("expected invalid version error, got %v", err)
		}
	})

	t.Run("too low", func(t *testing.T) {
		cfg := &tls.Config{MinVersion: tls.VersionTLS12}
		if err := adjustMinVersion(&Options{MinVersion: tls.VersionTLS10}, cfg); err == nil ||
			!strings.Contains(err.Error(), "too low") {
			t.Fatalf("expected too-low error, got %v", err)
		}
	})

	t.Run("valid", func(t *testing.T) {
		cfg := &tls.Config{MinVersion: tls.VersionTLS12}
		if err := adjustMinVersion(&Options{MinVersion: tls.VersionTLS13}, cfg); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if cfg.MinVersion != tls.VersionTLS13 {
			t.Fatalf("expected TLS1.3, got %x", cfg.MinVersion)
		}
	})
}

func Test_IsErrEncryptedKey(t *testing.T) {
	if !IsErrEncryptedKey(errors.Wrap(x509.IncorrectPasswordError, "wrapped")) {
		t.Fatal("expected true for incorrect password")
	}
	if IsErrEncryptedKey(errors.New("generic")) {
		t.Fatal("expected false for generic error")
	}
}

func Test_getPrivateKey(t *testing.T) {
	t.Run("invalid pem", func(t *testing.T) {
		if _, err := getPrivateKey([]byte("not a key"), ""); err == nil ||
			!strings.Contains(err.Error(), "no valid private key found") {
			t.Fatalf("expected no-valid-key error, got %v", err)
		}
	})

	t.Run("plain key", func(t *testing.T) {
		_, keyPEM, _, _ := generateCA(t)
		got, err := getPrivateKey(keyPEM, "")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if string(got) != string(keyPEM) {
			t.Fatal("expected the key to be returned unchanged")
		}
	})

	t.Run("encrypted key with correct passphrase", func(t *testing.T) {
		enc := generateEncryptedKey(t, "secret")
		got, err := getPrivateKey(enc, "secret")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(got) == 0 {
			t.Fatal("expected decrypted key bytes")
		}
	})

	t.Run("encrypted key with wrong passphrase", func(t *testing.T) {
		enc := generateEncryptedKey(t, "secret")
		if _, err := getPrivateKey(enc, "wrong"); err == nil {
			t.Fatal("expected a decryption error")
		}
	})
}

func Test_getCert(t *testing.T) {
	_, _, caCert, caKey := generateCA(t)
	certPEM, keyPEM := generateLeaf(t, caCert, caKey)
	dir := t.TempDir()

	t.Run("both empty", func(t *testing.T) {
		certs, err := getCert(&Options{})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if certs != nil {
			t.Fatal("expected nil certificates")
		}
	})

	t.Run("missing cert file", func(t *testing.T) {
		_, err := getCert(&Options{CertFile: filepath.Join(dir, "nope.pem"), KeyFile: filepath.Join(dir, "nope2.pem")})
		if err == nil {
			t.Fatal("expected an error")
		}
	})

	t.Run("happy path", func(t *testing.T) {
		certFile := writeFile(t, dir, "cert.pem", certPEM)
		keyFile := writeFile(t, dir, "key.pem", keyPEM)
		certs, err := getCert(&Options{CertFile: certFile, KeyFile: keyFile})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(certs) != 1 {
			t.Fatalf("expected 1 certificate, got %d", len(certs))
		}
	})

}

func Test_Client(t *testing.T) {
	caPEM, _, caCert, caKey := generateCA(t)
	certPEM, keyPEM := generateLeaf(t, caCert, caKey)
	dir := t.TempDir()
	caFile := writeFile(t, dir, "ca.pem", caPEM)
	certFile := writeFile(t, dir, "cert.pem", certPEM)
	keyFile := writeFile(t, dir, "key.pem", keyPEM)

	t.Run("insecure skip verify", func(t *testing.T) {
		cfg, err := Client(&Options{InsecureSkipVerify: true})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !cfg.InsecureSkipVerify {
			t.Fatal("expected InsecureSkipVerify")
		}
	})

	t.Run("with ca file", func(t *testing.T) {
		cfg, err := Client(&Options{CAFile: caFile})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if cfg.RootCAs == nil {
			t.Fatal("expected root CAs to be set")
		}
	})

	t.Run("with client cert", func(t *testing.T) {
		cfg, err := Client(&Options{CertFile: certFile, KeyFile: keyFile})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(cfg.Certificates) != 1 {
			t.Fatalf("expected 1 certificate, got %d", len(cfg.Certificates))
		}
	})

	t.Run("invalid min version", func(t *testing.T) {
		if _, err := Client(&Options{MinVersion: 0xdead}); err == nil {
			t.Fatal("expected an error")
		}
	})
}

func Test_Server(t *testing.T) {
	caPEM, _, caCert, caKey := generateCA(t)
	certPEM, keyPEM := generateLeaf(t, caCert, caKey)
	encKey := generateEncryptedKey(t, "secret")
	dir := t.TempDir()
	caFile := writeFile(t, dir, "ca.pem", caPEM)
	certFile := writeFile(t, dir, "cert.pem", certPEM)
	keyFile := writeFile(t, dir, "key.pem", keyPEM)
	encKeyFile := writeFile(t, dir, "enc.pem", encKey)

	t.Run("happy path", func(t *testing.T) {
		cfg, err := Server(&Options{CertFile: certFile, KeyFile: keyFile})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(cfg.Certificates) != 1 {
			t.Fatalf("expected 1 certificate, got %d", len(cfg.Certificates))
		}
	})

	t.Run("missing key pair", func(t *testing.T) {
		_, err := Server(&Options{CertFile: filepath.Join(dir, "nope.pem"), KeyFile: filepath.Join(dir, "nope2.pem")})
		if err == nil || !strings.Contains(err.Error(), "could not load X509 key pair") {
			t.Fatalf("expected load error, got %v", err)
		}
	})

	t.Run("encrypted key", func(t *testing.T) {
		_, err := Server(&Options{CertFile: certFile, KeyFile: encKeyFile})
		if err == nil || !strings.Contains(err.Error(), "error reading X509 key pair") {
			t.Fatalf("expected read error, got %v", err)
		}
	})

	t.Run("client auth with ca", func(t *testing.T) {
		cfg, err := Server(&Options{
			CertFile:   certFile,
			KeyFile:    keyFile,
			ClientAuth: tls.VerifyClientCertIfGiven,
			CAFile:     caFile,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if cfg.ClientCAs == nil {
			t.Fatal("expected client CAs to be set")
		}
	})
}
