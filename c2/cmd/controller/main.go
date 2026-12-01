package main

import (
	"bufio"
	"crypto/tls"
	"flag"
	"fmt"
	"log"
	"net"
	"strconv"

	"virology/c2/internal/protocol"
	"virology/c2/internal/transport"
)

func main() {
	port := flag.Int("port", 8765, "port local du contrôleur")
	useTLS := flag.Bool("tls", false, "active TLS pour le laboratoire")
	certFile := flag.String("cert-file", "certs/lab-cert.pem", "certificat TLS")
	keyFile := flag.String("key-file", "certs/lab-key.pem", "clé privée TLS")
	flag.Parse()

	if flag.NArg() != 1 || !protocol.ValidateCommand(flag.Arg(0)) {
		log.Fatal("commande refusée : utiliser status, heartbeat ou get_demo_log")
	}
	command := flag.Arg(0)

	listener, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(*port)))
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()
	fmt.Printf("Contrôleur en écoute sur 127.0.0.1:%d\n", *port)

	connection, err := listener.Accept()
	if err != nil {
		log.Fatal(err)
	}
	defer connection.Close()
	if *useTLS {
		config, err := transport.ServerTLSConfig(*certFile, *keyFile)
		if err != nil {
			log.Fatal(err)
		}
		tlsConnection := tls.Server(connection, config)
		if err := tlsConnection.Handshake(); err != nil {
			log.Fatal(err)
		}
		connection = tlsConnection
	}

	reader := bufio.NewReader(connection)
	rawHello, err := reader.ReadBytes('\n')
	if err != nil {
		log.Fatal(err)
	}
	hello, err := protocol.Decode(rawHello)
	if err != nil {
		log.Fatal(err)
	}
	if hello.Kind != "hello" {
		log.Fatal("message d'accueil inattendu")
	}
	fmt.Println("Agent connecté :", hello.AgentID)

	if _, err := fmt.Fprintln(connection, command); err != nil {
		log.Fatal(err)
	}
	rawResponse, err := reader.ReadBytes('\n')
	if err != nil {
		log.Fatal(err)
	}
	response, err := protocol.Decode(rawResponse)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(response.Payload)
}
