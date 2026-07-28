package kube

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"testing"
	"time"
)

// helper: produce a self-signed cert + matching key in PEM form.
func selfSignedPEM(t *testing.T) (keyPEM, certPEM []byte) {
	t.Helper()
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("genkey: %v", err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "test"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &priv.PublicKey, priv)
	if err != nil {
		t.Fatalf("createcert: %v", err)
	}
	keyPEM = pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(priv)})
	certPEM = pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	return keyPEM, certPEM
}

func TestValidateTLSDataHappyPath(t *testing.T) {
	keyPEM, certPEM := selfSignedPEM(t)
	if err := ValidateTLSData(map[string][]byte{
		"tls.crt": certPEM, "tls.key": keyPEM,
	}); err != nil {
		t.Errorf("expected nil, got %v", err)
	}
}

func TestValidateTLSDataMissingKey(t *testing.T) {
	err := ValidateTLSData(map[string][]byte{"tls.crt": []byte("anything")})
	if err == nil || !contains(err.Error(), "tls.key") {
		t.Errorf("expected missing tls.key error, got %v", err)
	}
}

func TestValidateTLSDataBadKeyPEM(t *testing.T) {
	err := ValidateTLSData(map[string][]byte{
		"tls.key": []byte("not a pem block"),
	})
	if err == nil {
		t.Error("expected PEM parse error")
	}
}

func TestValidateTLSDataUnsupportedKeyType(t *testing.T) {
	// Encode arbitrary non-key bytes as PEM "PRIVATE KEY" so the parser
	// accepts the shape but can't recognise the contents.
	err := ValidateTLSData(map[string][]byte{
		"tls.key": pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: []byte("not a key")}),
	})
	if err == nil {
		t.Error("expected unsupported key error")
	}
}

func TestValidateTLSDataBadCertPEM(t *testing.T) {
	keyPEM, _ := selfSignedPEM(t)
	err := ValidateTLSData(map[string][]byte{
		"tls.key": keyPEM,
		"tls.crt": []byte("not pem at all"),
	})
	if err == nil {
		t.Error("expected cert parse error")
	}
}

func TestValidateTLSDataCertOnly(t *testing.T) {
	_, certPEM := selfSignedPEM(t)
	// tls.key is mandatory; a TLS secret without it is rejected.
	err := ValidateTLSData(map[string][]byte{"tls.crt": certPEM})
	if err == nil {
		t.Error("expected missing tls.key error")
	}
}

func TestValidateTLSDataECDSAKey(t *testing.T) {
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("genkey: %v", err)
	}
	keyBytes, err := x509.MarshalECPrivateKey(priv)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyBytes})
	if err := ValidateTLSData(map[string][]byte{"tls.key": keyPEM}); err != nil {
		t.Errorf("ECDSA key should validate, got %v", err)
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}