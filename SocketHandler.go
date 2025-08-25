package main

import (
	"log"

	"github.com/gorilla/websocket"
)

func handleSocketConnection(ws *Socket) {
	defer socketsManager.closeConnection(ws.id)

	for {
		messageType, message, error := ws.connection.ReadMessage()

		if error != nil {
			log.Printf("Could not read the message from the socket. Error: %s", error)
			break
		}

		if messageType == websocket.BinaryMessage {
			log.Println("Binary messages are not supported!")
			continue
		} else {
			stringMessage := string(message)

			switch stringMessage {
			case ":quit":
				log.Println("A user is disconnected")
				return
			default:
				log.Printf("A message has come through: %s", message)
			}
		}
	}
}
