package main

import (
	"bufio"
	"log"
	"os"

	"github.com/gorilla/websocket"
)

func runClient() {
	conn, _, err := websocket.DefaultDialer.Dial("ws://localhost:8080/ws", nil)
	if err != nil {
		panic("Could not connect to server: " + err.Error())
	}
	defer conn.Close()
	go func() {
		for {
			_, message, err := conn.ReadMessage()
			if err != nil {
				break
			}
			log.Printf("Received message: %s", message)
		}
	}()
	scanner := bufio.NewScanner(os.Stdin)
	for {
		log.Print("Enter message to send: ")
		if !scanner.Scan() {
			break
		}
		message := scanner.Text()
		if message == "" {
			continue
		}

		if err := conn.WriteMessage(websocket.TextMessage, []byte(message)); err != nil {
			log.Printf("Error sending message: %s", err)
		}

	}
	log.Print("Client exiting...")

}
