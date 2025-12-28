package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"log"
	"math/big"
	"net"
	"os"
	"time"
)

func main() {
	check(os.MkdirAll("certs", 0o755))

	// 1. Generate CA
	caPriv, err := rsa.GenerateKey(rand.Reader, 2048)
	check(err)
	caTmpl := x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "NATS Lab CA"},
		NotBefore:             time.Now(),
		NotAfter:              time.Now().Add(365 * 24 * time.Hour),
		IsCA:                  true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
		BasicConstraintsValid: true,
	}
	caBytes, err := x509.CreateCertificate(rand.Reader, &caTmpl, &caTmpl, &caPriv.PublicKey, caPriv)
	check(err)
	writePem("certs/ca-cert.pem", "CERTIFICATE", caBytes)
	writePem("certs/ca-key.pem", "RSA PRIVATE KEY", x509.MarshalPKCS1PrivateKey(caPriv))

	// 2. Generate Server Cert (signed by CA)
	srvPriv, err := rsa.GenerateKey(rand.Reader, 2048)
	check(err)
	srvTmpl := x509.Certificate{
		SerialNumber: big.NewInt(2),
		Subject:      pkix.Name{CommonName: "localhost"},
		NotBefore:    time.Now(),
		NotAfter:     time.Now().Add(365 * 24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("0.0.0.0")},
		DNSNames:     []string{"localhost", "nats", "lab15-nats-1"},
	}
	srvBytes, err := x509.CreateCertificate(rand.Reader, &srvTmpl, &caTmpl, &srvPriv.PublicKey, caPriv)
	check(err)
	writePem("certs/server-cert.pem", "CERTIFICATE", srvBytes)
	writePem("certs/server-key.pem", "RSA PRIVATE KEY", x509.MarshalPKCS1PrivateKey(srvPriv))

	log.Println("Certificates generated in ./certs/")
}

func writePem(filename, typeStr string, bytes []byte) {
	check(os.WriteFile(filename, pem.EncodeToMemory(&pem.Block{Type: typeStr, Bytes: bytes}), 0o600))
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
