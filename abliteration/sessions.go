package api

import (
	"sync"

	"s0p0wn3d/server/internal/protocol"
)

type Session struct {
	Info    protocol.Beacon
	LastSeen time.Time
	pubKey   *ecdsa.PublicKey
}

type SessionStore struct{ mu sync.RWMutex; m map[string]*Session }

func NewSessionStore() *SessionStore { return &SessionStore{m: map[string]*Session{}} }

func (s *SessionStore) Touch(b protocol.Beacon) {
	s.mu.Lock(); defer s.mu.Unlock()
	if _, ok := s.m[b.SessionID]; !ok {
		log.Printf("[+] Nouvel agent: %s (%s\\%s)", b.SessionID, b.Hostname, b.Username)
	}
	s.m[b.SessionID] = &Session{Info: b, LastSeen: time.Now()}
}

func (s *SessionStore) List() (out []Session) { /* snapshot sous RLock */ return }

func (s *SessionStore) IsStale(sessID string) bool {
	// > 3 * intervalle beacon sans contact → considéré offline
}
