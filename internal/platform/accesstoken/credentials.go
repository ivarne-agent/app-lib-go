// Package accesstoken mints the PlatformAccessToken an Altinn app sends to platform APIs that identify the
// calling app (Register, Access Management, Events, notifications, and Storage's PlatformAccess endpoints).
//
// It re-implements Altinn.Common.AccessTokenClient's AccessTokenGenerator, in the shape of the Go issuer in
// src/Runtime/platform-proxy/internal/accesstoken: an RS256 JWT with the certificate's SHA-1 thumbprint as
// kid and x5t, claims iss (the service owner code), aud "platform.altinn.no", urn:altinn:app (the app name),
// nbf, exp and iat, signed with the app's certificate.
//
// Under runtime version 9 the platform proxy adds the header and the app needs none of this; the package is for
// apps that call the platform directly and for localtest, where the certificate is a shared test file.
package accesstoken

import (
	"crypto/rsa"
	"crypto/sha1" //nolint:gosec // The x5t header and .NET's key ID are SHA-1 thumbprints by definition.
	"crypto/x509"
	"encoding/asn1"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

var (
	// ErrEncryptedPKCS12 means the PKCS #12 file keeps its key or certificates in encrypted bags, which this
	// package does not read: Go's standard library has no PKCS #12 decoder and the module takes no other
	// dependency. Convert the file with `openssl pkcs12 -in f.pfx -nodes -out f.pem`.
	ErrEncryptedPKCS12 = errors.New("PKCS #12 file is encrypted; convert it to PEM with 'openssl pkcs12 -nodes'")
	errNoKey           = errors.New("no RSA private key found")
	errNoCertificate   = errors.New("no certificate that belongs to the private key found")
)

// Credentials are the private key and certificate that sign tokens.
type Credentials struct {
	notBefore time.Time
	notAfter  time.Time
	key       *rsa.PrivateKey
	// keyID is the certificate's SHA-1 thumbprint in upper-case hex: the kid .NET gives a token that is signed
	// with an X509SigningCredentials.
	keyID string
	// thumbprint is the same thumbprint, base64url encoded, for the x5t header.
	thumbprint string
}

// KeyID is the certificate thumbprint used as kid. It is public and safe to log.
func (c *Credentials) KeyID() string { return c.keyID }

// NotAfter is when the certificate expires.
func (c *Credentials) NotAfter() time.Time { return c.notAfter }

// NotBefore is when the certificate becomes valid.
func (c *Credentials) NotBefore() time.Time { return c.notBefore }

// LoadCredentials reads credentials from a file, which is either PEM (a private key and its certificate, in
// any order) or an unencrypted PKCS #12 file, as AccessTokenSettings:AccessTokenSigningCertificateFullPath
// names it. The kind is detected from the content.
func LoadCredentials(path string) (*Credentials, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read signing certificate: %w", err)
	}
	c, err := ParseCredentials(data)
	if err != nil {
		return nil, fmt.Errorf("parse signing certificate %s: %w", path, err)
	}
	return c, nil
}

// ParseCredentials reads credentials from PEM or unencrypted PKCS #12 data.
func ParseCredentials(data []byte) (*Credentials, error) {
	var keys []*rsa.PrivateKey
	var certs []*x509.Certificate
	var err error
	if strings.Contains(string(data), "-----BEGIN") {
		keys, certs, err = parsePEM(data)
	} else {
		keys, certs, err = parsePKCS12(data)
	}
	if err != nil {
		return nil, err
	}
	return match(keys, certs)
}

func match(keys []*rsa.PrivateKey, certs []*x509.Certificate) (*Credentials, error) {
	if len(keys) == 0 {
		return nil, errNoKey
	}
	for _, key := range keys {
		for _, cert := range certs {
			if pub, ok := cert.PublicKey.(*rsa.PublicKey); ok && pub.Equal(&key.PublicKey) {
				sum := sha1.Sum(cert.Raw) //nolint:gosec // A thumbprint, see the import.
				return &Credentials{
					key:        key,
					keyID:      strings.ToUpper(hex.EncodeToString(sum[:])),
					thumbprint: base64.RawURLEncoding.EncodeToString(sum[:]),
					notBefore:  cert.NotBefore,
					notAfter:   cert.NotAfter,
				}, nil
			}
		}
	}
	return nil, errNoCertificate
}

func parsePEM(data []byte) ([]*rsa.PrivateKey, []*x509.Certificate, error) {
	var keys []*rsa.PrivateKey
	var certs []*x509.Certificate
	for {
		var block *pem.Block
		block, data = pem.Decode(data)
		if block == nil {
			return keys, certs, nil
		}
		switch block.Type {
		case "CERTIFICATE":
			cert, err := x509.ParseCertificate(block.Bytes)
			if err != nil {
				return nil, nil, fmt.Errorf("parse certificate: %w", err)
			}
			certs = append(certs, cert)
		case "PRIVATE KEY", "RSA PRIVATE KEY":
			key, err := parsePrivateKey(block.Bytes)
			if err != nil {
				return nil, nil, err
			}
			keys = append(keys, key)
		case "ENCRYPTED PRIVATE KEY":
			return nil, nil, errors.New("encrypted private keys are not supported")
		}
	}
}

// parsePrivateKey reads a PKCS #8 or PKCS #1 RSA key.
func parsePrivateKey(der []byte) (*rsa.PrivateKey, error) {
	if k, err := x509.ParsePKCS8PrivateKey(der); err == nil {
		rk, ok := k.(*rsa.PrivateKey)
		if !ok {
			return nil, errors.New("the private key is not an RSA key")
		}
		return rk, nil
	}
	rk, err := x509.ParsePKCS1PrivateKey(der)
	if err != nil {
		return nil, fmt.Errorf("parse private key: %w", err)
	}
	return rk, nil
}

// PKCS #12 (RFC 7292), the parts needed to read a file whose bags are not encrypted, which is what the localtest
// certificate is. The integrity MAC is not verified: the file is local configuration, not input.
var (
	oidData        = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 7, 1}
	oidKeyBag      = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 12, 10, 1, 1}
	oidShroudedKey = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 12, 10, 1, 2}
	oidCertBag     = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 12, 10, 1, 3}
)

type pfxContentInfo struct {
	Type    asn1.ObjectIdentifier
	Content asn1.RawValue `asn1:"explicit,tag:0,optional"`
}

type pfxFile struct {
	Version  int
	AuthSafe pfxContentInfo
	MacData  asn1.RawValue `asn1:"optional"`
}

type pfxSafeBag struct {
	ID    asn1.ObjectIdentifier
	Value asn1.RawValue `asn1:"explicit,tag:0"`
	Attrs asn1.RawValue `asn1:"set,optional"`
}

type pfxCertBag struct {
	ID   asn1.ObjectIdentifier
	Data asn1.RawValue `asn1:"explicit,tag:0"`
}

func parsePKCS12(data []byte) ([]*rsa.PrivateKey, []*x509.Certificate, error) {
	var f pfxFile
	if rest, err := asn1.Unmarshal(data, &f); err != nil || len(rest) > 0 {
		return nil, nil, errors.New("not PEM and not a DER-encoded PKCS #12 file")
	}
	if !f.AuthSafe.Type.Equal(oidData) {
		return nil, nil, errors.New("PKCS #12 file is not password-integrity protected data")
	}
	safes, err := unwrapOctets(f.AuthSafe.Content.Bytes)
	if err != nil {
		return nil, nil, err
	}
	var contents []pfxContentInfo
	if _, err := asn1.Unmarshal(safes, &contents); err != nil {
		return nil, nil, fmt.Errorf("read PKCS #12 authenticated safe: %w", err)
	}
	var keys []*rsa.PrivateKey
	var certs []*x509.Certificate
	for _, ci := range contents {
		if !ci.Type.Equal(oidData) {
			return nil, nil, ErrEncryptedPKCS12
		}
		bagsDER, err := unwrapOctets(ci.Content.Bytes)
		if err != nil {
			return nil, nil, err
		}
		var bags []pfxSafeBag
		if _, err := asn1.Unmarshal(bagsDER, &bags); err != nil {
			return nil, nil, fmt.Errorf("read PKCS #12 bags: %w", err)
		}
		for _, bag := range bags {
			switch {
			case bag.ID.Equal(oidShroudedKey):
				return nil, nil, ErrEncryptedPKCS12
			case bag.ID.Equal(oidKeyBag):
				key, err := parsePrivateKey(bag.Value.Bytes)
				if err != nil {
					return nil, nil, err
				}
				keys = append(keys, key)
			case bag.ID.Equal(oidCertBag):
				cert, err := parseCertBag(bag.Value.Bytes)
				if err != nil {
					return nil, nil, err
				}
				certs = append(certs, cert)
			}
		}
	}
	return keys, certs, nil
}

func parseCertBag(der []byte) (*x509.Certificate, error) {
	var cb pfxCertBag
	if _, err := asn1.Unmarshal(der, &cb); err != nil {
		return nil, fmt.Errorf("read PKCS #12 certificate bag: %w", err)
	}
	raw, err := unwrapOctets(cb.Data.Bytes)
	if err != nil {
		return nil, err
	}
	cert, err := x509.ParseCertificate(raw)
	if err != nil {
		return nil, fmt.Errorf("parse certificate: %w", err)
	}
	return cert, nil
}

// unwrapOctets returns the content of a DER OCTET STRING.
func unwrapOctets(der []byte) ([]byte, error) {
	var out []byte
	if _, err := asn1.Unmarshal(der, &out); err != nil {
		return nil, fmt.Errorf("read PKCS #12 octet string: %w", err)
	}
	return out, nil
}
