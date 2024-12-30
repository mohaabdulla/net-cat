package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
)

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
		clientsLock.Lock()
		if len(clients) >= maxClients {
			clientsLock.Unlock()
			fmt.Fprint(conn, "Server is full. Try again later.\n\r")
			conn.Close()
			continue
		}
		clientsLock.Unlock()
		go handleClient(conn)
	}
}

func startClient(port string) {
	if len(os.Args) != 3 {
		log.Fatalf("[USAGE]: %s $port client\n", os.Args[0])
	}
	address := fmt.Sprintf("localhost:%s", port)
	conn, err := net.Dial("tcp", address)
	if err != nil {
		log.Fatal("Error connecting:", err)
	}
	defer conn.Close()
	go handleServerMessages(conn)
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter your name: ")
	name, _ := reader.ReadString('\n')
	name = strings.TrimSpace(name)
	fmt.Fprintf(conn, "%s\n\r", name)
	for {
		fmt.Print("Enter message: ")
		os.Stdout.Sync()
		message, _ := reader.ReadString('\n')
		message = strings.TrimSpace(message)
		if message != "" {
			fmt.Fprintf(conn, "%s\n\r", message)
			if strings.ToLower(message) == "exit" {
				break
			}
		}
	}
}
