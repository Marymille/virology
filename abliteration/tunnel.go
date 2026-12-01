// Choix précis du port forwardé :
//   portfwd <port_local_agent>;<ip_cible>;<port_cible>
// Le contrôleur se connecte au port local de l'agent via le canal
// existant au port demandé. NE forward PAS tout le réseau.
//
// Exemple du follow-up :
//   portfwd 4444;10.0.2.15;3389  → seul ce port est forwardé
func PortFwd(args []string) protocol.TaskResult {
	// 1. splitter args, valider
	// 2. listen sur port_local
	// 3. sur connexion : ouvrir pipe TCP vers ip_cible:port_cible
	var from, to net.Conn
	io.Copy bidirectionnel, goroutines dédiées
}
