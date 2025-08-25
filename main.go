package main

import (
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{}
var socketsManager = &SocketsManager{
	sockets: make(map[SocketId]*Socket),
	mutex:   sync.Mutex{},
}

func convertToWebSockets(res http.ResponseWriter, req *http.Request, socketsManager *SocketsManager) {
	connection, err := upgrader.Upgrade(res, req, nil)

	if err != nil {
		fmt.Printf("Error upgrading socket connection: %s", err)
		return
	}

	var socket *Socket = socketsManager.createNewSocket(connection)

	handleSocketConnection(socket)
}

func main() {
	http.HandleFunc("/", func(res http.ResponseWriter, req *http.Request) {
		convertToWebSockets(res, req, socketsManager)
	})

	fmt.Println("Starting server at port 3000...")
	log.Fatal(http.ListenAndServe("localhost:3000", nil))
}
