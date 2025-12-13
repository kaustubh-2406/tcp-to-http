package main

import (
	"fmt"
	"net"

	"github.com/bootdotdev/learn-http-protocol/internal/request"
)

func main() {
	listener, err := net.Listen("tcp", ":42069")
	if err != nil {
		fmt.Println("cannot listen on port", err)
		return
	}

	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("cannot accept the connection", err)
		}

		fmt.Println("Accepted a connection")

		r, err := request.RequestFromReader(conn)
		if err != nil {
			fmt.Println("request cannot be parsed")
		}

		fmt.Println("Request line:")
		fmt.Println("- Method:", r.RequestLine.Method)
		fmt.Println("- Target:", r.RequestLine.RequestTarget)
		fmt.Println("- Version:", r.RequestLine.HttpVersion)

		fmt.Println("Closing connection")
		conn.Close()
	}
}
