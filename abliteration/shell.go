package commands

import (
	"os/exec"
	"s0p0wn3d/agent/internal/protocol"
)

// Phase 1 (démontrable) : exécution capturée.
// Phase 2 (bonus) : vraie commande pré-enregistrée par table,
// sans process nouveau — actuellement cmd /c.
func Shell(args []string) protocol.TaskResult {
	if len(args) < 1 {
		return errResult("shell: usage shell <cmd>")
	}
	cmd := exec.Command("cmd", "/c", join(args))
	out, err := cmd.CombinedOutput()
	if err != nil && len(out) == 0 {
		return errResult("shell err: " + err.Error())
	}
	return okResult(string(out))
}
// NB executer de nouveaux PROCESS est plus détectable qu'un
// shell builtin pur — documenter pour la v2.
