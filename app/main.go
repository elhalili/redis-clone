package main

import (
	"fmt"
	"net"
	"strings"
	"os"
)

func main() {
	fmt.Println("Logs from your program will appear here!")

	
	l, err := net.Listen("tcp", "0.0.0.0:6379")
	if err != nil {
		fmt.Println("Failed to bind to port 6379")
		os.Exit(1)
	}

	// accept connection
	conn, err := l.Accept()
	if err != nil {
		fmt.Println("Error accepting connection: ", err.Error())
		os.Exit(1)
	}

	defer conn.Close()

	// read req
	buff := make([]byte, 4096)
	n, err := conn.Read(buff)
	if err != nil {
		fmt.Println("Error while reading req", err.Error())	
		os.Exit(1)	
	}

	req := strings.Trim(string(buff[:n]), "\n")
	if req == "PING" {
		conn.Write([]byte("+PONG\r\n"))
	}
}
