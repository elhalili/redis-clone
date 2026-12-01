package main

import (
	"fmt"
	"net"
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
  for {
    conn, err := l.Accept()
    if err != nil {
      fmt.Println("Error accepting connection: ", err.Error())
      os.Exit(1)
    }
    defer conn.Close()

   go HandleReq(conn)
  }
}

const _reqBufferSize = 4096

func HandleReq(conn net.Conn) {
  // read commands
  for {
    reqBuff := make([]byte, _reqBufferSize)
  
    // read req
    _, err := conn.Read(reqBuff)
    if err != nil {
      fmt.Println("Error while reading conn payload")
      os.Exit(1)
    }

    // respond
    conn.Write([]byte("+PONG\r\n"))
  }
}
