package main

import (
	"fmt"
	"io"
	"net"
	"strings"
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
		for line := range getLinesChannel(conn) {
			fmt.Println(line)
		}
		fmt.Println("Closing connection")
		conn.Close()
	}
}

func getLinesChannel(file io.ReadCloser) <-chan string {
	ch := make(chan string)

	go (func() {
		defer file.Close()
		defer close(ch)

		buf := make([]byte, 8)
		var sb strings.Builder

		for {
			n, err := file.Read(buf)
			if err == io.EOF {
				if sb.Len() > 0 {
					ch <- sb.String()
				}
				return
			}
			if err != nil {
				panic(err)
			}

			// Nice trick
			buf = buf[:n]
			for _, b := range buf {
				if b == '\n' {
					ch <- sb.String()
					sb.Reset()
					continue
				}
				sb.WriteByte(b)
			}
		}
	})()

	return ch
}
