package main

import (
	"flag"
	"log"

	"virology/c2/internal/controller"
)

func main() {
	agentPort := flag.Int("agent-port", 8765, "port local de l'agent")
	webPort := flag.Int("web-port", 8080, "port local du tableau de bord")
	useTLS := flag.Bool("tls", false, "active TLS pour l'agent et le tableau de bord")
	certFile := flag.String("cert-file", "certs/lab-cert.pem", "certificat TLS")
	keyFile := flag.String("key-file", "certs/lab-key.pem", "clé privée TLS")
	flag.Parse()

	if err := controller.Run(*agentPort, *webPort, *useTLS, *certFile, *keyFile); err != nil {
		log.Fatal(err)
	}
}
