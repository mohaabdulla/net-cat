package main

import (
	"log"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		startServer(defaultPort)
		return
	}
	if len(os.Args) > 3 {
		log.Fatalf("[USAGE]: %s $port [server|client]\n", os.Args[0])
	}
	port := defaultPort
	if len(os.Args) == 2 {
		port = os.Args[1]
	}
	mode := "server"
	if len(os.Args) == 3 {
		mode = os.Args[2]
	}
	if mode == "server" {
		startServer(port)
	} else if mode == "client" {
		startClient(port)
	} else {
		log.Fatalf("[USAGE]: %s $port [server|client]\n", os.Args[0])
	}
}
