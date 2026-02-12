package ssl

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestReadLeafCertificateExpiry(t *testing.T) {
	t.Parallel()

	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate private key: %v", err)
	}

	expires := time.Now().UTC().Add(48 * time.Hour).Truncate(time.Second)
	template := &x509.Certificate{
		SerialNumber:          bigInt(1),
		Subject:               pkix.Name{CommonName: "example.com"},
		NotBefore:             time.Now().UTC().Add(-1 * time.Hour),
		NotAfter:              expires,
		KeyUsage:              x509.KeyUsageDigitalSignature,
		BasicConstraintsValid: true,
	}

	der, err := x509.CreateCertificate(rand.Reader, template, template, &privateKey.PublicKey, privateKey)
	if err != nil {
		t.Fatalf("create certificate: %v", err)
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "fullchain.pem")
	file, err := os.Create(path)
	if err != nil {
		t.Fatalf("create pem file: %v", err)
	}
	defer file.Close()

	if err := pem.Encode(file, &pem.Block{Type: "CERTIFICATE", Bytes: der}); err != nil {
		t.Fatalf("encode pem: %v", err)
	}

	actual, err := readLeafCertificateExpiry(path)
	if err != nil {
		t.Fatalf("read expiry: %v", err)
	}

	if !actual.Equal(expires) {
		t.Fatalf("expected expiry %v, got %v", expires, actual)
	}
}

func bigInt(value int64) *big.Int {
	return big.NewInt(value)
}
