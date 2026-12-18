package operations

import (
	"bytes"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"time"

	keystore "github.com/pavlo-v-chernykh/keystore-go/v4"
)

func jksFromPEM(privateKeyPEM, certificatePEM, alias, keystorePassword, keyPassword string) (string, error) {
	keyDER, err := pkcs8FromPEM(privateKeyPEM)
	if err != nil {
		return "", err
	}

	certBlock, _ := pem.Decode([]byte(certificatePEM))
	if certBlock == nil {
		return "", errors.New("certificate_pem: no PEM block found")
	}
	if _, err := x509.ParseCertificate(certBlock.Bytes); err != nil {
		return "", fmt.Errorf("certificate_pem: %w", err)
	}

	if keyPassword == "" {
		keyPassword = keystorePassword
	}

	ks := keystore.New()
	entry := keystore.PrivateKeyEntry{
		CreationTime: time.Now(),
		PrivateKey:   keyDER,
		CertificateChain: []keystore.Certificate{{
			Type:    "X509",
			Content: certBlock.Bytes,
		}},
	}
	if err := ks.SetPrivateKeyEntry(alias, entry, []byte(keyPassword)); err != nil {
		return "", err
	}

	var buf bytes.Buffer
	if err := ks.Store(&buf, []byte(keystorePassword)); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}

func pkcs8FromPEM(privateKeyPEM string) ([]byte, error) {
	block, _ := pem.Decode([]byte(privateKeyPEM))
	if block == nil {
		return nil, errors.New("private_key_pem: no PEM block found")
	}

	if _, err := x509.ParsePKCS8PrivateKey(block.Bytes); err == nil {
		return block.Bytes, nil
	}
	if key, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return x509.MarshalPKCS8PrivateKey(key)
	}
	if key, err := x509.ParseECPrivateKey(block.Bytes); err == nil {
		return x509.MarshalPKCS8PrivateKey(key)
	}
	return nil, errors.New("private_key_pem: unsupported key, expected PKCS#8, PKCS#1 RSA or EC")
}
