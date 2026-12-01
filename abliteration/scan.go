// Scan réseau maison : pas nmap (signatures + volumineux),
// juste un SYN connect scan avec timeouts courts, en Go pur.
func Scan(args []string) protocol.TaskResult {
	// scan <cidr> [ports]  ex: scan 10.0.2.0/24 22,80,443,3389,445
	// - parser le CIDR (mathécuter net/netip)
	// - pour chaque IP (max ~50 goroutines), pour chaque port :
	//     net.DialTimeout("tcp", ip:port, 300*time.Millisecond)
	//     succès → liste "open"
	// retour : liste des {ip, port} ouverts + hostname si résolvable
}
