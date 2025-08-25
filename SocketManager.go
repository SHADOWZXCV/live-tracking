package main

import (
	"encoding/base64"
	"encoding/binary"
	"math/rand"
	"sync"

	"github.com/gorilla/websocket"
)

type SocketId string
type SocketsManager struct {
	sockets map[SocketId]*Socket
	mutex   sync.Mutex
}

func (sm *SocketsManager) createNewSocket(connection *websocket.Conn) *Socket {
	// Generate a UUID
	random := rand.Uint64()
	binaryBuffer := binary.AppendUvarint([]byte{}, random)
	id := SocketId(base64.URLEncoding.EncodeToString(binaryBuffer))

	// create a socket and store it in heap
	socket := &Socket{
		id:         id,
		connection: connection,
	}

	sm.mutex.Lock()
	defer sm.mutex.Unlock()

	sm.sockets[id] = socket

	return socket
}

func (sm *SocketsManager) closeConnection(id SocketId) {
	ws := sm.sockets[id]

	if ws == nil {
		return
	}

	defer ws.connection.Close()
	delete(sm.sockets, id)
}
