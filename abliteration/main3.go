agent/cmd/agent/main.go


package main

import (
	"s0p0wn3d/agent/internal/core"
	"s0p0wn3d/agent/internal/persist"
)

func main() {
	persist.Ensure() // installé AVANT tout le reste → résilience
	core.Run("https://c2.lab.local:8443")
}
