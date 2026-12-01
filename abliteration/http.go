package api

import (
	"crypto/tls"
	"encoding/json"
	"net/http"
	"time"
)

type Server struct{ http *http.Server; sessions *SessionStore; tasks *TaskQueue }

// Endpoints (tous sous /api) :
func (s *Server) routes() {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/beacon", s.handleBeacon)      // agent → beacon + pop tâches
	mux.HandleFunc("POST /api/result", s.handleResult)      // agent → résultat
	mux.HandleFunc("GET /api/sessions", s.listSessions)    // dashboard (auth)
	mux.HandleFunc("POST /api/task", s.createTask)           // dashboard (auth)
	mux.HandleFunc("GET /api/history/{sid}", s.getHistory)  // dashboard (auth)
	mux.Handle("/", http.FileServer(http.FS(web.Dist)))     // dashboard React
	s.http.Handler = mux
}

func (s *Server) handleBeacon(w http.ResponseWriter, r *http.Request) {
	var b protocol.Beacon
	json.NewDecoder(r.Body).Decode(&b)
	s.sessions.Touch(b)
	json.NewEncoder(w).Encode(s.tasks.Pop(b.SessionID))
}

func (s *Server) Run() error {
	s.http.TLSConfig = &tls.Config{MinVersion: tls.VersionTLS13}
	return s.http.ListenAndServeTLS("server.pem", "server.key")
}
