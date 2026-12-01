package main

import (
	"crypto/x509"
	"encoding/pem"
	"os"
	"path/filepath"
	"testing"
)

func TestGenerateCertificateCreatesLocalhostCertificateAndPrivateKey(t *testing.T) {
	directory := t.TempDir()
	if err := generateCertificate(directory); err != nil {
		t.Fatal(err)
	}
	certificatePEM, err := os.ReadFile(filepath.Join(directory, "lab-cert.pem"))
	if err != nil {
		t.Fatal(err)
	}
	block, _ := pem.Decode(certificatePEM)
	if block == nil {
		t.Fatal("certificate PEM is invalid")
	}
	certificate, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	if len(certificate.DNSNames) != 1 || certificate.DNSNames[0] != "localhost" {
		t.Fatalf("unexpected certificate DNS names: %v", certificate.DNSNames)
	}
	if len(certificate.IPAddresses) != 1 || !certificate.IPAddresses[0].IsLoopback() {
		t.Fatalf("unexpected certificate IP addresses: %v", certificate.IPAddresses)
	}
	if _, err := os.Stat(filepath.Join(directory, "lab-key.pem")); err != nil {
		t.Fatal(err)
	}
}
