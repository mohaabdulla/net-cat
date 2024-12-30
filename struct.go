package main

import (
	"net"
	"regexp"
	"sync"
)

const (
	defaultPort = "8080"
	maxClients  = 10
	chatFile    = "chat_history.txt"
)

var (
	clients        = make(map[net.Conn]string)
	clientsLock    sync.Mutex
	messages       = make(chan clientMessage)
	join           = make(chan net.Conn)
	leave          = make(chan net.Conn)
	messageHistory []string
)

type clientMessage struct {
	conn    net.Conn
	message string
}

const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorBlue   = "\033[34m"
	colorPurple = "\033[35m"
	colorCyan   = "\033[36m"
	colorWhite  = "\033[37m"
)

var validInputRegex = regexp.MustCompile(`^[a-zA-Z0-9!@#$%^&*(),.?" ' ':{}|<>/\s]+$`)
