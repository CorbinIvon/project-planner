package main

import (
	"log"
	"os"
	"path/filepath"

	"github.com/user/tui-planner/internal/planner"
)

func main() {
	home, err := os.UserHomeDir()
	if err != nil {
		log.Fatal(err)
	}

	appDir := filepath.Join(home, ".tui-planner")
	if err := os.MkdirAll(appDir, 0755); err != nil {
		log.Fatal(err)
	}

	store, err := planner.NewStore(filepath.Join(appDir, "data.json"))
	if err != nil {
		log.Fatal(err)
	}

	server := planner.NewServer(store)
	socketPath := filepath.Join(appDir, "planner.sock")

	log.Printf("Starting plannerd on %s", socketPath)
	if err := server.Start(socketPath); err != nil {
		log.Fatal(err)
	}
}
