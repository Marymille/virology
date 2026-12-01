agent/go.mod
(En pratique : golang.org/x/sys suffit. Le follow-up « appeler l'API Windows directement par DLL » = syscall.NewLazyDLL + NewProc, cf. syscall.go.)



module s0p0wn3d/agent

go 1.22

require (
	github.com/user-systems/go-windows-dll v0.0.0 // ex.: appels DLL — remplacer par golang.org/x/sys
	golang.org/x/sys v0.21.0                       // SEULE grosse dépendance autorisée
)
