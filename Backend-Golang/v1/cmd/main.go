package main

import (
	"log/slog"
	"os"

	"github.com/PPunyapatt/Queue-System/v1/internal/server"
)

func main() {
	if err := server.Run(); err != nil {
		slog.Error("server exited with error", "error", err)
		os.Exit(1)
	}
}
