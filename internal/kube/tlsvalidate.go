package kube

import (
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"strings"
)

// ValidateTLSData checks that a TLS secret's tls.crt / tls.key pair is
// well-formed. Returns nil if the secret data looks correct. The checks
// are deliberately strict: we don't trust user input to become a
// Secret until it has the right shape.
//
// data is the secret's Data map; we look for "tls.crt" and "tls.key".
// Missing tls.crt is OK (some workflows set only tls.key during cert
// rotation) but missing tls.key is not — a TLS secret without a private
// key is useless.
//
// Reference: kubernetes.io/docs/concepts/configuration/secret/#tls-secrets
func ValidateTLSData(data map[string][]byte) error {
	key, keyOK := data["tls.key"]
	crt, crtOK := data["tls.crt"]

	if !keyOK {
		return errors.New("TLS secret requires tls.key")
	}
	if len(key) == 0 {
		return errors.New("tls.key is empty")
	}

	keyBlock, _ := pem.Decode(key)
	if keyBlock == nil {
		return fmt.Errorf("tls.key is not PEM-encoded")
	}

	// Try PKCS#8 / PKCS#1 / EC private key parsing. If the block type is
	// "PRIVATE KEY" we get PKCS#8, otherwise it's likely PKCS#1 or EC.
	parsed, err := x509.ParsePKCS8PrivateKey(keyBlock.Bytes)
	if err != nil {
		// Fall back to PKCS#1 (RSA) or EC SEC1.
		if k, err2 := x509.ParsePKCS1PrivateKey(keyBlock.Bytes); err2 == nil {
			parsed = k
		} else if k, err3 := x509.ParseECPrivateKey(keyBlock.Bytes); err3 == nil {
			parsed = k
		} else {
			return fmt.Errorf("tls.key parse failed: PKCS#8=%v PKCS#1=%v EC=%v", err, err2, err3)
		}
	}
	// Validate key type. TLS allows RSA, ECDSA, Ed25519.
	switch parsed.(type) {
	case *rsa.PrivateKey, *ecdsa.PrivateKey, ed25519.PrivateKey:
		// ok
	default:
		return fmt.Errorf("unsupported key type %T", parsed)
	}

	if !crtOK {
		// No cert to validate against — that's fine, return now.
		return nil
	}
	if len(crt) == 0 {
		return errors.New("tls.crt is empty")
	}

	// tls.crt may be a chain of multiple PEM blocks; we verify each parses.
	rest := crt
	certCount := 0
	for {
		block, remaining := pem.Decode(rest)
		if block == nil {
			break
		}
		if !strings.HasSuffix(block.Type, "CERTIFICATE") {
			return fmt.Errorf("tls.crt contains unexpected PEM block type %q", block.Type)
		}
		if _, err := x509.ParseCertificate(block.Bytes); err != nil {
			return fmt.Errorf("tls.crt block %d parse failed: %w", certCount, err)
		}
		certCount++
		rest = remaining
	}
	if certCount == 0 {
		return errors.New("tls.crt contains no CERTIFICATE blocks")
	}
	return nil
}
