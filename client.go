package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"time"
)

func handleClient(conn net.Conn) {
	defer func() {
		leave <- conn
		conn.Close()
	}()
	reader := bufio.NewReader(conn)

	fmt.Fprint(conn, "Welcome to TCP-Chat!\n\r")
	printWelcomeArt(conn)
	for {
		fmt.Fprint(conn, "ENTER YOUR NAME: ")
		name, err := reader.ReadString('\n')
		if err != nil || strings.TrimSpace(name) == "" || !validInputRegex.MatchString(strings.TrimSpace(name)) {
			fmt.Fprint(conn, "Invalid name. Please enter a valid name.\n\r")
			continue
		}
		name = strings.TrimSpace(name)

		clientsLock.Lock()
		nameTaken := false
		for _, existingName := range clients {
			if name == existingName {
				nameTaken = true
				break
			}
		}
		clientsLock.Unlock()
		if nameTaken {
			fmt.Fprint(conn, "Name already taken, please enter another name.\n\r")
		} else {
			clientsLock.Lock()
			clients[conn] = name
			clientsLock.Unlock()
			break
		}
	}

	join <- conn

	for {
		message, err := reader.ReadString('\n')
		if err != nil {
			break
		}
		message = strings.TrimSpace(message)
		if message == "" || !validInputRegex.MatchString(message) {
			fmt.Fprint(conn, "Invalid message. Please enter a valid message.\n\r")
			continue
		}
		timestamp := time.Now().Format("2006-01-02 15:04:05")

		coloredTimestamp := fmt.Sprintf("%s[%s]%s", colorYellow, timestamp, colorReset)
		coloredName := fmt.Sprintf("%s[%s]%s", colorCyan, clients[conn], colorReset)
		formattedMessage := fmt.Sprintf("%s%s: %s\n\r", coloredTimestamp, coloredName, message)
		messages <- clientMessage{conn, formattedMessage}
	}
}
