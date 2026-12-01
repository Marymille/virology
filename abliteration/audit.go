// Journal d'audit du côté opérateur : chaque tâche émise + résultat reçu,
// écrit en JSONL. Sert AUSSI à démontrer le rollback des logs côté cible :
// l'agent reçoit la commande "logrollback" avec les entrées à annuler
// identifiées ici (T1070.001 sans wiper tout le log).
package logging

type AuditEntry struct {
	Time    time.Time              `json:"t"`
	Event   string                 `json:"e"` // task_sent | result | agent_join
	Task    *protocol.Task         `json:"task,omitempty"`
	Result  *protocol.TaskResult   `json:"res,omitempty"`
}
