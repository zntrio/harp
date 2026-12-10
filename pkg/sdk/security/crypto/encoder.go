// SPDX-FileCopyrightText: 2019 Elasticsearch B.V.
// SPDX-FileCopyrightText: 2019-2023 Thibault NORMAND <me@zenithar.org>
//
// SPDX-License-Identifier: Apache-2.0 AND MIT

package crypto

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/x509"
	"encoding/asn1"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"fmt"

	"github.com/lestrrat-go/jwx/v4/jwa"
	"github.com/lestrrat-go/jwx/v4/jwe"
	"github.com/lestrrat-go/jwx/v4/jwk"
	"github.com/lestrrat-go/jwx/v4/jws"
	"github.com/pkg/errors"
	"go.step.sm/crypto/pemutil"
	"zntr.io/harp/v2/build/fips"
	"zntr.io/harp/v2/pkg/sdk/security/crypto/bech32"
	"zntr.io/harp/v2/pkg/sdk/types"

	// Import Blake2b.
	_ "golang.org/x/crypto/blake2b"
	"golang.org/x/crypto/ssh"
)

// ToJWK encodes given key using JWK.
func ToJWK(key any) (string, error) {
	// Check key
	if types.IsNil(key) {
		return "", fmt.Errorf("unable to encode nil key")
	}

	// Don't process Ed25519 keys
	if fips.Enabled() {
		switch key.(type) {
		case ed25519.PrivateKey, ed25519.PublicKey:
			return "", errors.New("ed25519 key processing is disabled in FIPS Mode")
		}
	}

	// Import key as JWK
	jwkKey, err := jwk.Import[jwk.Key](key)
	if err != nil {
		return "", err
	}

	// Generate thumbprint
	thumb, err := jwkKey.Thumbprint(crypto.SHA512_256)
	if err != nil {
		return "", err
	}

	// Assign thumbprint
	if err := jwkKey.Set("kid", base64.URLEncoding.EncodeToString(thumb)); err != nil {
		return "", err
	}

	// Marshal private as JSON
	payload, err := json.Marshal(jwkKey)
	if err != nil {
		return "", err
	}

	// No error
	return string(payload), nil
}

// FromJWK parses a JWK and return wrapped keys.
func FromJWK(jwkStr string) (any, error) {
	// Decode JWK
	jwkKey, err := jwk.ParseKey([]byte(jwkStr))
	if err != nil {
		return nil, fmt.Errorf("unable to decode JWK: %w", err)
	}

	// Extract the raw key
	rawKey, err := jwk.Export[any](jwkKey)
	if err != nil {
		return nil, fmt.Errorf("unable to decode JWK: %w", err)
	}

	// Don't process Ed25519 keys
	if fips.Enabled() {
		switch rawKey.(type) {
		case ed25519.PrivateKey, ed25519.PublicKey:
			return "", errors.New("ed25519 key processing is disabled in FIPS Mode")
		}
	}

	isPrivate, errPriv := jwk.IsPrivateKey(jwkKey)
	if errPriv != nil {
		// Symmetric (oct) key: go-jose's IsPublic() reports false for these
		// and Public() yields a zero JWK, so mirror {Private: raw, Public: nil}.
		return struct {
			Private any
			Public  any
		}{Private: rawKey}, nil
	}

	if isPrivate {
		pubKey, errPub := jwkKey.PublicKey()
		if errPub != nil {
			return nil, fmt.Errorf("unable to decode JWK: %w", errPub)
		}

		var pubRaw any
		pubRaw, err = jwk.Export[any](pubKey)
		if err != nil {
			return nil, fmt.Errorf("unable to decode JWK: %w", err)
		}

		return struct {
			Private any
			Public  any
		}{Private: rawKey, Public: pubRaw}, nil
	}

	return struct {
		Public any
	}{Public: rawKey}, nil
}

// ToPEM encodes the given key using PEM.
func ToPEM(key any) (string, error) {
	// Check key
	if types.IsNil(key) {
		return "", fmt.Errorf("unable to encode nil key")
	}

	// Don't process Ed25519 keys
	if fips.Enabled() {
		switch key.(type) {
		case ed25519.PrivateKey, ed25519.PublicKey:
			return "", errors.New("ed25519 key processing is disabled in FIPS Mode")
		}
	}

	// Delegate to smallstep library
	pemBlock, err := pemutil.Serialize(key, pemutil.WithPKCS8(true))
	if err != nil {
		return "", fmt.Errorf("unable to serialize input as PEM: %w", err)
	}

	return string(pem.EncodeToMemory(pemBlock)), nil
}

// KeyToBytes encodes the given crypto key as a byte array.
func KeyToBytes(key any) ([]byte, error) {
	// Check key
	if types.IsNil(key) {
		return nil, fmt.Errorf("unable to encode nil key")
	}

	var (
		out []byte
		err error
	)
	switch k := key.(type) {
	// Private keys ------------------------------------------------------------
	case *rsa.PrivateKey, *ecdsa.PrivateKey:
		out, err = x509.MarshalPKCS8PrivateKey(k)
		if err != nil {
			return nil, err
		}
	case ed25519.PrivateKey:
		if fips.Enabled() {
			return nil, errors.New("ed25519 private key processing is disabled in FIPS Mode")
		}
		out = []byte(k)
	// Public keys ------------------------------------------------------------
	case *rsa.PublicKey:
		out, err = x509.MarshalPKIXPublicKey(k)
		if err != nil {
			return nil, err
		}
	case *ecdsa.PublicKey:
		out, err = CompressedPublicKey(k)
		if err != nil {
			return nil, err
		}
	case ed25519.PublicKey:
		if fips.Enabled() {
			return nil, errors.New("ed25519 private key processing is disabled in FIPS Mode")
		}
		out = []byte(k)
	default:
		return nil, fmt.Errorf("given key type is not supported")
	}

	return out, nil
}

// EncryptPEM returns an encrypted PEM block using the given passphrase.
func EncryptPEM(pemData, passphrase string) (string, error) {
	// Check passphrase
	if len(passphrase) < 32 {
		return "", fmt.Errorf("passphrase must contains more than 32 characters, usage of a diceware passphrase is recommended")
	}

	// Decode PEM
	out, err := pemutil.Parse([]byte(pemData))
	if err != nil {
		return "", fmt.Errorf("unable to parse input PEM data: %w", err)
	}

	// Encrypt PEM
	encryptedBlock, err := pemutil.Serialize(out, pemutil.WithPKCS8(true), pemutil.WithPassword([]byte(passphrase)))
	if err != nil {
		return "", fmt.Errorf("unable to export encrypted PEM: %w", err)
	}

	// Build output
	outPem := pem.EncodeToMemory(encryptedBlock)

	// No error
	return string(outPem), nil
}

// ToSSH encodes the given key as SSH key.
func ToSSH(key any) (string, error) {
	var result []byte

	// Check key
	if types.IsNil(key) {
		return "", fmt.Errorf("unable to encode nil key")
	}

	switch k := key.(type) {
	// Public keys ------------------------------------------------------------
	case *rsa.PublicKey, *ecdsa.PublicKey, ed25519.PublicKey:
		if _, ok := k.(ed25519.PublicKey); ok && fips.Enabled() {
			return "", errors.New("ed25519 public key processing is disabled in FIPS Mode")
		}
		pubKey, err := ssh.NewPublicKey(k)
		if err != nil {
			return "", fmt.Errorf("unable to convert key as ssh public key: %w", err)
		}
		result = ssh.MarshalAuthorizedKey(pubKey)
	// Private keys --------------------------------------------------------
	default:
		if _, ok := k.(ed25519.PrivateKey); ok && fips.Enabled() {
			return "", errors.New("ed25519 private key processing is disabled in FIPS Mode")
		}
		pemBlock, err := pemutil.Serialize(key, pemutil.WithOpenSSH(true))
		if err != nil {
			return "", fmt.Errorf("unable to encode SSH key: %w", err)
		}
		result = pem.EncodeToMemory(pemBlock)
	}

	// No error
	return string(result), nil
}

// defaultPBES2Count is the PBKDF2 iteration count used by EncryptJWE.
// It follows the jwx/v4 default and OWASP guidance for PBES2-HS256+A128KW.
// NOTE: jwx/v3 consumers enforce a 10000-iteration ceiling and will reject
// tokens produced here; acceptable once v3 consumers are retired.
const defaultPBES2Count = 600000

// maxPBES2Count is the highest PBKDF2 iteration count DecryptJWE accepts.
// It covers tokens produced with earlier jwx/v4 defaults (up to 600000)
// as well as any other PBES2 producer in the ecosystem.
const maxPBES2Count = 1000000

// EncryptJWE encrypts input as JWE token.
func EncryptJWE(key string, payload any) (string, error) {
	// Marshal payload
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("unable to marshal content: %w", err)
	}

	// Encrypt
	object, err := jwe.Encrypt(payloadBytes,
		jwe.WithKey(jwa.PBES2_HS256_A128KW(), []byte(key)),
		jwe.WithContentEncryption(jwa.A128GCM()),
		jwe.WithPBES2Count(defaultPBES2Count),
	)
	if err != nil {
		return "", fmt.Errorf("unable to encrypt payload: %w", err)
	}

	// Return JWE
	return string(object), nil
}

// DecryptJWE decrypt a JWE token.
func DecryptJWE(key, token string) (any, error) {
	// Decrypt token using given key.
	payloadBytes, err := jwe.Decrypt([]byte(token),
		jwe.WithKey(jwa.PBES2_HS256_A128KW(), []byte(key)),
		jwe.WithMaxPBES2Count(maxPBES2Count),
	)
	if err != nil {
		return nil, fmt.Errorf("unable to decrypt JWE: %w", err)
	}

	// Decode payload
	var data any
	if err := json.Unmarshal(payloadBytes, &data); err != nil {
		return nil, fmt.Errorf("unable to decode payload: %w", err)
	}

	// No error
	return data, nil
}

// ToJWS returns a JWT token.
func ToJWS(payload, privkey any) (string, error) {
	var alg jwa.SignatureAlgorithm

	// Select appropriate algorithm
	switch k := privkey.(type) {
	case *rsa.PrivateKey:
		alg = jwa.RS256()
	case *ecdsa.PrivateKey:
		switch k.Curve {
		case elliptic.P256():
			alg = jwa.ES256()
		case elliptic.P384():
			alg = jwa.ES384()
		case elliptic.P521():
			alg = jwa.ES512()
		}
	case ed25519.PrivateKey:
		if fips.Enabled() {
			return "", errors.New("signature with Ed25519 key is disabled in FIPS Mode")
		}
		alg = jwa.EdDSA()
	default:
		return "", fmt.Errorf("this private key type is not supported '%T'", privkey)
	}

	// Encode payload
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("unable to marshal payload as json: %w", err)
	}

	// Sign the token
	object, err := jws.Sign(payloadBytes, jws.WithKey(alg, privkey))
	if err != nil {
		return "", fmt.Errorf("unable to sign payload: %w", err)
	}

	// No error
	return string(object), nil
}

// jwsHeaders converts each signature's protected headers to plain maps.
func jwsHeaders(msg *jws.Message) ([]map[string]any, error) {
	sigs := msg.Signatures()
	headers := make([]map[string]any, 0, len(sigs))
	for _, sig := range sigs {
		hdr := sig.ProtectedHeaders()
		m := make(map[string]any)
		for _, name := range hdr.Keys() {
			v, ok := hdr.Field(name)
			if !ok {
				return nil, fmt.Errorf("unable to extract claims from token: header %q missing", name)
			}
			m[name] = v
		}
		headers = append(headers, m)
	}
	return headers, nil
}

// ParseJWT unpack a JWT without signature verification.
func ParseJWT(token string) (any, error) {
	// Parse token
	msg, err := jws.Parse([]byte(token))
	if err != nil {
		return nil, fmt.Errorf("unable to parse input token: %w", err)
	}

	// Extract claims without verification
	var claims map[string]any
	if err := json.Unmarshal(msg.Payload(), &claims); err != nil {
		return nil, fmt.Errorf("unable to extract claims from token: %w", err)
	}

	headers, err := jwsHeaders(msg)
	if err != nil {
		return nil, err
	}

	return struct {
		Headers []map[string]any
		Claims  map[string]any
	}{
		Headers: headers,
		Claims:  claims,
	}, nil
}

func VerifyJWT(token string, key any) (any, error) {
	// Parse token
	msg, err := jws.Parse([]byte(token))
	if err != nil {
		return nil, fmt.Errorf("unable to parse input token: %w", err)
	}

	if len(msg.Signatures()) == 0 {
		return nil, fmt.Errorf("unable to parse input token: no signature found")
	}

	alg, ok := msg.Signatures()[0].ProtectedHeaders().Algorithm()
	if !ok {
		return nil, fmt.Errorf("unable to extract claims from token: token has no algorithm")
	}

	// Verify signature and extract claims
	payload, err := jws.Verify([]byte(token), jws.WithKey(alg, key))
	if err != nil {
		return nil, fmt.Errorf("unable to extract claims from token: %w", err)
	}

	var claims map[string]any
	if err := json.Unmarshal(payload, &claims); err != nil {
		return nil, fmt.Errorf("unable to extract claims from token: %w", err)
	}

	headers, err := jwsHeaders(msg)
	if err != nil {
		return nil, err
	}

	return struct {
		Headers []map[string]any
		Claims  map[string]any
	}{
		Headers: headers,
		Claims:  claims,
	}, nil
}

// Bech32Decode decodes given bech32 encoded string.
func Bech32Decode(in string) (any, error) {
	hrp, data, err := bech32.Decode(in)
	if err != nil {
		return nil, fmt.Errorf("unable to decode Bech32 encoding string: %w", err)
	}

	return struct {
		Hrp  string
		Data []byte
	}{
		Hrp:  hrp,
		Data: data,
	}, nil
}

// ToTLSA encodes the given certificate using TLSA encoding strategy.
// selector 0 - Raw / 1 - Public Key
// mtype 0 - Raw / 1 - SHA256 / 2 - SHA512.
func ToTLSA(selector, mtype uint8, cert *x509.Certificate) (string, error) {
	var (
		preimage asn1.RawContent
		output   []byte
		tmp256   [32]byte
		tmp512   [64]byte
	)

	switch selector {
	case 0:
		preimage = cert.Raw
	case 1:
		preimage = cert.RawSubjectPublicKeyInfo
	default:
		return "", fmt.Errorf("unknown TLSA selector: %d", selector)
	}

	switch mtype {
	case 0:
		output = preimage
	case 1:
		tmp256 = sha256.Sum256(preimage)
		output = tmp256[:]
	case 2:
		tmp512 = sha512.Sum512(preimage)
		output = tmp512[:]
	default:
		return "", fmt.Errorf("unknown TLSA matching type: %d", mtype)
	}

	// No error
	return hex.EncodeToString(output), nil
}
