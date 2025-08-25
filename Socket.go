package main

import "github.com/gorilla/websocket"

type Socket struct {
	id         SocketId
	connection *websocket.Conn
}
