package main

import (
	"log"
	"os"
)

func saveChatToFile(file *os.File, message string) {
	_, err := file.WriteString(message)
	if err != nil {
		log.Println("Error writing to chat file:", err)
	}
}
