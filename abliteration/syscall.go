// Appels directs aux DLL Windows, sans passer par des wrappers
// haut niveau → les EDR qui hookent l'API userland ne voient rien passer.
package commands

import "golang.org/x/sys/windows"

// Exemple : ouverture d'un process pour le dump creds (creds.go) via
// kernel32.dll directement :
var (
	kernel32      = windows.NewLazyDLL("kernel32.dll")
	procOpenProc  = kernel32.NewProc("OpenProcess")
)

// idem pour les vrais syscalls bas niveau (ntdll) si besoin :
// ntdll = windows.NewLazyDLL("ntdll.dll")
