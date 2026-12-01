package main

import (
	"flag"
	"log"

	"virology/c2/internal/agent"
)

func main() {
	port := flag.Int("port", 8765, "port du contrôleur local")
	useTLS := flag.Bool("tls", false, "active TLS pour le laboratoire")
	caFile := flag.String("ca-file", "certs/lab-cert.pem", "certificat CA du laboratoire")
	flag.Parse()

	caPath := ""
	if *useTLS {
		caPath = *caFile
	}
	if err := agent.Run(*port, caPath); err != nil {
		log.Fatal(err)
	}
}
