package main

import (
	"net-cat/handlers"

	"fmt"
	"log"
	"net"
	"os"
)

func main() {
	args := os.Args[1:]
	var port string
	if len(args) > 1 {
		fmt.Println("[USAGE]: ./TCPChat $port")
		return
	} else if len(args) == 1 {
		port = args[0]
	} else {
		port = "8989"
	}
	address := ":" + port

	listener, err := net.Listen("tcp", address)
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()

	fmt.Println("Listening on the port " + port)

	//creates a shared server state with a cap of 10 clients
	srv := handlers.NewServer(10)

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("accept error:", err)
			continue
		}

		// Handles each client in its own goroutine
		go handlers.HandleClient(srv, conn)
	}
}
