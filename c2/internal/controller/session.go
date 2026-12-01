package controller

import (
	"bufio"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"sync"
	"time"

	"virology/c2/internal/protocol"
)

var SimulatedCapabilities = map[string]struct {
	Label     string
	Technique string
}{
	"remote_shell":         {"Shell distant", "T1059"},
	"credential_access":    {"Accès aux identifiants", "T1003"},
	"persistence":          {"Persistance", "T1547"},
	"av_evasion":           {"Évasion antivirus", "T1027"},
	"keylogging":           {"Keylogging", "T1056.001"},
	"rdp":                  {"Activation RDP", "T1021.001"},
	"phishing":             {"Phishing", "T1566"},
	"lateral_movement":     {"Propagation latérale", "T1021"},
	"privilege_escalation": {"Élévation de privilèges", "T1068"},
	"pass_the_hash":        {"Pass-the-hash", "T1550.002"},
	"password_cracking":    {"Cracking de mots de passe", "T1110"},
	"file_collection":      {"Collecte de fichiers", "T1005"},
	"log_tampering":        {"Modification de journaux", "T1070"},
	"syscall":              {"Appel système", "T1106"},
	"whatever":             {"Capacité créative de laboratoire", "LAB-CREATIVITY"},
}

type event map[string]string

type Session struct {
	mu              sync.Mutex
	connection      net.Conn
	reader          *bufio.Reader
	history         []event
	auditLog        []event
	syntheticAlerts []event
	enabled         bool
	agents          []event
}

func NewSession() *Session {
	return &Session{
		enabled: true,
		agents: []event{
			{"id": "demo-agent", "kind": "connected", "status": "offline"},
			{"id": "sim-agent-01", "kind": "synthetic", "status": "simulated"},
			{"id": "sim-agent-02", "kind": "synthetic", "status": "simulated"},
		},
	}
}

func (session *Session) record(action, detail string) {
	session.auditLog = append(session.auditLog, event{
		"time": time.Now().UTC().Format(time.RFC3339Nano), "action": action, "detail": detail,
	})
}

func (session *Session) Attach(connection net.Conn) error {
	reader := bufio.NewReader(connection)
	rawHello, err := reader.ReadBytes('\n')
	if err != nil {
		connection.Close()
		return err
	}
	hello, err := protocol.Decode(rawHello)
	if err != nil || hello.Kind != "hello" {
		connection.Close()
		if err != nil {
			return err
		}
		return errors.New("message d'accueil inattendu")
	}

	session.mu.Lock()
	defer session.mu.Unlock()
	if !session.enabled {
		connection.Close()
		return errors.New("laboratoire désactivé par le kill switch")
	}
	if session.connection != nil {
		session.connection.Close()
	}
	session.connection = connection
	session.reader = reader
	session.agents[0]["status"] = "online"
	session.record("agent_connected", hello.AgentID)
	return nil
}

func (session *Session) Execute(command string) (map[string]any, error) {
	if !protocol.ValidateCommand(command) {
		return nil, errors.New("commande refusée")
	}
	session.mu.Lock()
	defer session.mu.Unlock()
	if !session.enabled {
		session.record("command_blocked", command)
		return nil, errors.New("laboratoire désactivé par le kill switch")
	}
	if session.connection == nil || session.reader == nil {
		return nil, errors.New("aucun agent connecté")
	}
	if _, err := fmt.Fprintln(session.connection, command); err != nil {
		return nil, fmt.Errorf("envoi de commande: %w", err)
	}
	rawResponse, err := session.reader.ReadBytes('\n')
	if err != nil {
		return nil, fmt.Errorf("lecture de la réponse de l'agent: %w", err)
	}
	response, err := protocol.Decode(rawResponse)
	if err != nil {
		return nil, err
	}
	session.history = append(session.history, event{
		"time": time.Now().UTC().Format(time.RFC3339Nano), "command": command,
	})
	session.record("command_executed", command)
	return response.Payload, nil
}

func (session *Session) State() map[string]any {
	session.mu.Lock()
	defer session.mu.Unlock()
	return map[string]any{
		"connected": session.connection != nil,
		"enabled":   session.enabled,
		"history":   cloneEvents(session.history),
	}
}

func (session *Session) Agents() []event {
	session.mu.Lock()
	defer session.mu.Unlock()
	return cloneEvents(session.agents)
}

func (session *Session) Alerts() []event {
	session.mu.Lock()
	defer session.mu.Unlock()
	alerts := make([]event, 0, len(session.syntheticAlerts)+1)
	if session.connection != nil {
		alerts = append(alerts, event{
			"severity": "info", "rule": "LAB-C2-001", "message": "Agent de démonstration connecté",
		})
	}
	return append(alerts, cloneEvents(session.syntheticAlerts)...)
}

func (session *Session) SimulateCapability(capability string) (map[string]string, error) {
	details, ok := SimulatedCapabilities[capability]
	if !ok {
		return nil, errors.New("capacité de simulation inconnue")
	}
	session.mu.Lock()
	defer session.mu.Unlock()
	if !session.enabled {
		session.record("simulation_blocked", capability)
		return nil, errors.New("laboratoire désactivé par le kill switch")
	}
	session.record("synthetic_event", capability)
	session.syntheticAlerts = append(session.syntheticAlerts, event{
		"severity":  "medium",
		"rule":      "LAB-SIM-" + details.Technique,
		"message":   "Simulation : " + details.Label,
		"technique": details.Technique,
	})
	return map[string]string{
		"capability": details.Label, "technique": details.Technique, "simulated": "true",
	}, nil
}

func (session *Session) Audit() []event {
	session.mu.Lock()
	defer session.mu.Unlock()
	return cloneEvents(session.auditLog)
}

func (session *Session) KillSwitch() {
	session.mu.Lock()
	defer session.mu.Unlock()
	session.enabled = false
	if session.connection != nil {
		session.connection.Close()
		session.connection = nil
		session.reader = nil
	}
	session.agents[0]["status"] = "offline"
	session.record("kill_switch", "global laboratory shutdown")
}

func ListenForAgent(session *Session, port int, tlsConfig *tls.Config) error {
	listener, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return err
	}
	defer listener.Close()
	fmt.Printf("Contrôleur agent en écoute sur 127.0.0.1:%d\n", port)
	for {
		connection, err := listener.Accept()
		if err != nil {
			return err
		}
		go func(connection net.Conn) {
			if tlsConfig != nil {
				tlsConnection := tls.Server(connection, tlsConfig)
				if err := tlsConnection.Handshake(); err != nil {
					connection.Close()
					fmt.Println("Connexion TLS refusée:", err)
					return
				}
				connection = tlsConnection
			}
			if err := session.Attach(connection); err != nil {
				fmt.Println("Connexion refusée:", err)
			} else {
				fmt.Println("Agent connecté pour le tableau de bord")
			}
		}(connection)
	}
}

func cloneEvents(source []event) []event {
	result := make([]event, len(source))
	for i, item := range source {
		copy := make(event, len(item))
		for key, value := range item {
			copy[key] = value
		}
		result[i] = copy
	}
	return result
}
