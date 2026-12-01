server/cmd/server/main.go



package main

import (
	"flag"
	"log"

	"s0p0wn3d/server/internal/api"
)

func main() {
	listen := flag.String("listen", ":8443", "adresse d'écoute")
	caPath := flag.String("ca", "ca.pem", "certificat CA")
	flag.Parse()

	srv, err := api.New(*listen, *caPath)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("[*] s0p0wn3d serveur prêt sur https://0.0.0.0%s", *listen)
	log.Fatal(srv.Run())
}
