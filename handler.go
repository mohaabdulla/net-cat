package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
)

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
