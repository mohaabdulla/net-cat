package main

import (
	"fmt"
	"log"
	"os"
	"regexp"
	"time"
)

func broadcaster() {
	file, err := os.OpenFile(chatFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		log.Fatal("Error opening chat file:", err)
	}
	defer file.Close()
	for {
		select {
		case clientMsg := <-messages:
			clientsLock.Lock()
			messageHistory = append(messageHistory, clientMsg.message)
			for conn := range clients {

				if conn != clientMsg.conn {
					fmt.Fprint(conn, clientMsg.message)
				}
			}
			clientsLock.Unlock()

			saveChatToFile(file, removeAnsiCodes(clientMsg.message))
		case conn := <-join:
			clientsLock.Lock()
			name := clients[conn]

			for _, msg := range messageHistory {
				fmt.Fprint(conn, msg)
			}

			timestamp := time.Now().Format("2006-01-02 15:04:05")
			coloredTimestamp := fmt.Sprintf("%s[%s]%s", colorYellow, timestamp, colorReset)
			coloredName := fmt.Sprintf("%s[%s]%s", colorCyan, name, colorReset)
			joinMsg := fmt.Sprintf("%s%s: has joined the chat...\n\r", coloredTimestamp, coloredName)
			messageHistory = append(messageHistory, joinMsg)
			for c := range clients {
				fmt.Fprint(c, joinMsg)
			}
			clientsLock.Unlock()

			saveChatToFile(file, removeAnsiCodes(joinMsg))
		case conn := <-leave:
			clientsLock.Lock()
			name := clients[conn]
			delete(clients, conn)

			coloredName := fmt.Sprintf("%s[%s]%s", colorCyan, name, colorReset)
			leaveMsg := fmt.Sprintf("%s has left the chat...\n\r", coloredName)
			messageHistory = append(messageHistory, leaveMsg)
			for c := range clients {
				fmt.Fprint(c, leaveMsg)
			}
			clientsLock.Unlock()

			saveChatToFile(file, removeAnsiCodes(leaveMsg))
		}
	}
}

func removeAnsiCodes(input string) string {
	re := regexp.MustCompile(`\x1b\[[0-9;]*m`)
	return re.ReplaceAllString(input, "")
}
