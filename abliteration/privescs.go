// Énumération locale de chemins d'élévation :
// - services avec chemin binaire inscriptible (T1574.011)
// - DLL HIJACKING via PATH process (T1574.001)
// - tâches planifiées vulnérables
// Pas d'exploitation automatique, retourner le verdict pour l'opérateur.
func Privescs(args []string) protocol.TaskResult { ... }
