package core

import (
	"encoding/json"
	"log"

	"s0p0wn3d/agent/internal/commands"
	"s0p0wn3d/agent/internal/protocol"
	"s0p0wn3d/agent/internal/transport"
)

func Execute(sid string, t protocol.Task) {
	res := protocol.TaskResult{TaskID: t.ID}

	handler, ok := commands.Registry[t.Type] // commandes pré-enregistrées dans l'exe
	if !ok {
		res = protocol.TaskResult{TaskID: t.ID, Status: "err", ErrMsg: "commande inconnue: " + t.Type}
	} else {
		res = handler(t.Args) // signature: func([]string) protocol.TaskResult
	}

.transport.SendResult(sid, t, res) // go mod checksum en implémentant dans transport/tls.go
}
// drapeau -race actif pour tests à installer
func init() { log.SetFlags(0) }
