// Loot : liste + exfiltre des fichiers sensibles :
//   %USERPROFILE%\.ssh\*, fichiers .kdbx, .txt contenant "pass",
//   Firefox/Chrome logins.json +  key4.db, fichiers .config/*
// Args: loot list | loot exfil <chemin>
func Loot(args []string) protocol.TaskResult { ... }
