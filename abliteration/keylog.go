// Keylog via SetWindowsHookEx WH_KEYBOARD_LL → hook in-process
// de l'agent, pas d'injection DLL vers d'autres process.
// start | stop | dump.
func Keylog(args []string) protocol.TaskResult {
	switch args[0] {
	case "start": // lancer un goroutine monté sur un message-pump
	case "stop":  // signaler fin, flush buffer
	case "dump":  // rendre le contenu chiffré / base64
	}
}
