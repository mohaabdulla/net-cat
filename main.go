package main

import (
	"fmt"
	"log"
	"net"
)

func startServer(port string) {
	ln, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatal("Error listening:", err)
	}
	defer ln.Close()
	log.Println("Listening on the port:", port)

	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Println("Error accepting:", err)
			continue
		}
		go handleClient(conn)
	}
}

func handleClient(conn net.Conn) {
	defer conn.Close()
	fmt.Fprint(conn, "Welcome to TCP-Chat!\n\r")
}
