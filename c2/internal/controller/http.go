package controller

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"strconv"

	"crypto/tls"

	"virology/c2/internal/transport"
)

//go:embed web/dist
var dashboardFiles embed.FS

func handler(session *Session) http.Handler {
	mux := http.NewServeMux()
	staticFiles, err := fs.Sub(dashboardFiles, "web/dist")
	if err != nil {
		log.Printf("lecture des fichiers du tableau de bord: %v", err)
		mux.Handle("/", http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			http.Error(writer, "dashboard unavailable", http.StatusInternalServerError)
		}))
	} else {
		mux.Handle("/", http.FileServer(http.FS(staticFiles)))
	}
	mux.HandleFunc("/api/state", getOnly(func() any { return session.State() }))
	mux.HandleFunc("/api/agents", getOnly(func() any { return session.Agents() }))
	mux.HandleFunc("/api/alerts", getOnly(func() any { return session.Alerts() }))
	mux.HandleFunc("/api/audit", getOnly(func() any { return session.Audit() }))
	mux.HandleFunc("/api/command", func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodGet {
			http.Error(writer, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		data, err := session.Execute(request.URL.Query().Get("command"))
		if err != nil {
			writeJSON(writer, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		writeJSON(writer, http.StatusOK, map[string]any{"ok": true, "data": data})
	})
	mux.HandleFunc("/api/simulate", func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPost {
			http.Error(writer, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		data, err := session.SimulateCapability(request.URL.Query().Get("capability"))
		if err != nil {
			writeJSON(writer, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		writeJSON(writer, http.StatusOK, map[string]any{"ok": true, "data": data})
	})
	mux.HandleFunc("/api/kill-switch", func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPost {
			http.Error(writer, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		session.KillSwitch()
		writeJSON(writer, http.StatusOK, map[string]any{"ok": true, "message": "laboratoire désactivé"})
	})
	return mux
}

func getOnly(data func() any) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodGet {
			http.Error(writer, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		writeJSON(writer, http.StatusOK, data())
	}
}

func writeJSON(writer http.ResponseWriter, status int, value any) {
	writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	writer.WriteHeader(status)
	if err := json.NewEncoder(writer).Encode(value); err != nil {
		log.Printf("écriture de la réponse JSON: %v", err)
	}
}

func Run(agentPort, webPort int, useTLS bool, certFile, keyFile string) error {
	session := NewSession()
	var tlsConfig *tls.Config
	if useTLS {
		var err error
		tlsConfig, err = transport.ServerTLSConfig(certFile, keyFile)
		if err != nil {
			return err
		}
	}

	agentErrors := make(chan error, 1)
	go func() {
		agentErrors <- ListenForAgent(session, agentPort, tlsConfig)
	}()

	address := net.JoinHostPort("127.0.0.1", strconv.Itoa(webPort))
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return err
	}
	defer listener.Close()

	scheme := "http"
	if useTLS {
		scheme = "https"
		listener = tls.NewListener(listener, tlsConfig)
	}
	fmt.Printf("Interface web disponible sur %s://127.0.0.1:%d\n", scheme, webPort)
	server := &http.Server{Handler: handler(session)}
	serveErrors := make(chan error, 1)
	go func() {
		serveErrors <- server.Serve(listener)
	}()

	select {
	case err := <-serveErrors:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case err := <-agentErrors:
		return fmt.Errorf("écoute agent: %w", err)
	}
}
