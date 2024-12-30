package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
)

var messages = make(chan string)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "client" {
		startClient("8080")
	} else {
		startServer("8080")
	}
}

func startServer(port string) {
	ln, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatal("Error listening:", err)
	}
	defer ln.Close()
	log.Println("Listening on the port:", port)
	go broadcaster()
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
	reader := bufio.NewReader(conn)
	for {
		message, err := reader.ReadString('\n')
		if err != nil {
			break
		}
		messages <- message
	}
}

func broadcaster() {
	for {
		msg := <-messages
		fmt.Println("Broadcasting:", msg)
	}
}

func startClient(port string) {
	address := fmt.Sprintf("localhost:%s", port)
	conn, err := net.Dial("tcp", address)
	if err != nil {
		log.Fatal("Error connecting:", err)
	}
	defer conn.Close()
	fmt.Println("Connected to the server.")
	handleServerMessages(conn)
}

func handleServerMessages(conn net.Conn) {
	reader := bufio.NewReader(conn)
	for {
		message, err := reader.ReadString('\n')
		if err != nil {
			log.Println("Connection closed by server:", err)
			return
		}
		fmt.Print(message)
	}
}
