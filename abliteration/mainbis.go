server/cmd/certtool/main.go


// Génère une CA et un certificat serveur mTLS.
// Usage: certtool -o ca/
package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"flag"
	"fmt"
	"math/big"
	"net"
	"os"
	"time"
)

func main() {
	out := flag.String("o", "ca", "dossier de sortie")
	flag.Parse()

	os.MkdirAll(*out, 0o700)

	caKey, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	caTmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "s0p0wn3d CA"},
		NotAfter:              time.Now().AddDate(10, 0, 0),
		IsCA:                  true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature,
		BasicConstraintsValid: true,
	}
	caCertDER, _ := x509.CreateCertificate(rand.Reader, caTmpl, caTmpl, &caKey.PublicKey, caKey)
	save(*out+"/ca.pem", caCertDER)
	saveKey(*out+"/ca.key", caKey)

	srvKey, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	srvTmpl := &x509.Certificate{
		SerialNumber: big.NewInt(2),
		Subject:      pkix.Name{CommonName: "localhost"},
		NotAfter:     time.Now().AddDate(1, 0, 0),
		DNSNames:     []string{"localhost"},
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1")},
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	srvDER, _ := x509.CreateCertificate(rand.Reader, srvTmpl, caTmpl, &srvKey.PublicKey, caKey)
	save(*out+"/server.pem", srvDER)
	saveKey(*out+"/server.key", srvKey)

	fmt.Println("[+] CA + certificat serveur générés dans", *out)
}

func save(path string, der []byte) {
	pem.Encode(&singleWriter{mustCreate(path)}, &pem.Block{Type: "CERTIFICATE", Bytes: der})
}
// ... helper singleWriter + saveKey omis pour lisibilité :
// pem type "PRIVATE KEY" + x509.MarshalECPrivateKey
