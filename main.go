package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("Usage: broadcast-server <start|connect>")
	}
	command := os.Args[1]
	switch command {
	case "start":
		fmt.Println("Starting broadcast server...")
		runServer()
	case "connect":
		runClient()
	default:
		fmt.Printf("Unknown command: %s\n", command)
		os.Exit(1)
	}
}
