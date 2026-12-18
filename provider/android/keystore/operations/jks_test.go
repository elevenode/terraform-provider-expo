package operations

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/pem"
	"math/big"
	"testing"
	"time"

	keystore "github.com/pavlo-v-chernykh/keystore-go/v4"
	"github.com/stretchr/testify/require"
)

func testKeyAndCert(t *testing.T) (string, string, []byte) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "test"}, NotBefore: time.Now(), NotAfter: time.Now().AddDate(1, 0, 0)}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	require.NoError(t, err)
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	return string(keyPEM), string(certPEM), der
}

func TestJKSFromPEM(t *testing.T) {
	keyPEM, certPEM, certDER := testKeyAndCert(t)

	encoded, err := jksFromPEM(keyPEM, certPEM, "upload", "storepass123", "")
	require.NoError(t, err)

	raw, err := base64.StdEncoding.DecodeString(encoded)
	require.NoError(t, err)
	ks := keystore.New()
	require.NoError(t, ks.Load(bytes.NewReader(raw), []byte("storepass123")))
	require.Equal(t, []string{"upload"}, ks.Aliases())

	entry, err := ks.GetPrivateKeyEntry("upload", []byte("storepass123"))
	require.NoError(t, err)
	require.Equal(t, certDER, entry.CertificateChain[0].Content)
	_, err = x509.ParsePKCS8PrivateKey(entry.PrivateKey)
	require.NoError(t, err)
}

func TestJKSFromPEMRejectsGarbage(t *testing.T) {
	_, certPEM, _ := testKeyAndCert(t)
	_, err := jksFromPEM("not a key", certPEM, "upload", "storepass123", "")
	require.Error(t, err)
}
