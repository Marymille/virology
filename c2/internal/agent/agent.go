package agent

import (
	"bufio"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	"virology/c2/internal/protocol"
)

func HandleCommand(command string) protocol.Message {
	if !protocol.ValidateCommand(command) {
		return protocol.Message{Kind: "error", AgentID: "demo-agent", Payload: map[string]any{"reason": "command refused"}}
	}

	var payload map[string]any
	switch command {
	case "status":
		payload = map[string]any{"state": "running", "mode": "simulation"}
	case "heartbeat":
		payload = map[string]any{"alive": true}
	case "get_demo_log":
		payload = map[string]any{"events": []string{"DEMO_CREDENTIAL_ACCESS", "DEMO_PERSISTENCE"}}
	}
	return protocol.Message{Kind: "result", AgentID: "demo-agent", Payload: payload}
}

func Run(port int, caFile string) error {
	address := net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
	dialer := &net.Dialer{Timeout: 10 * time.Second}
	var connection net.Conn
	var err error
	if caFile == "" {
		connection, err = dialer.Dial("tcp", address)
	} else {
		roots := x509.NewCertPool()
		pem, readErr := os.ReadFile(caFile)
		if readErr != nil {
			return readErr
		}
		if !roots.AppendCertsFromPEM(pem) {
			return errors.New("aucun certificat valide dans le fichier CA")
		}
		connection, err = tls.DialWithDialer(dialer, "tcp", address, &tls.Config{
			MinVersion: tls.VersionTLS12,
			RootCAs:    roots,
			ServerName: "localhost",
		})
	}
	if err != nil {
		return fmt.Errorf("connexion au contrôleur local: %w", err)
	}
	defer connection.Close()

	hello, err := (protocol.Message{Kind: "hello", AgentID: "demo-agent", Payload: map[string]any{"mode": "simulation"}}).Encode()
	if err != nil {
		return err
	}
	if _, err := connection.Write(hello); err != nil {
		return err
	}

	scanner := bufio.NewScanner(connection)
	scanner.Buffer(make([]byte, 4096), 1<<20)
	for scanner.Scan() {
		command := strings.TrimSpace(scanner.Text())
		if command == "" {
			continue
		}
		response, err := HandleCommand(command).Encode()
		if err != nil {
			return err
		}
		if _, err := connection.Write(response); err != nil {
			return err
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	return nil
}
