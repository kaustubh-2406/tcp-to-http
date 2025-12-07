package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

var filename string = "message.txt"

func main() {
	file, err := os.Open(filename)
	if err != nil {
		panic(fmt.Sprintf("File %s not found", filename))
	}

	ch := getLinesChannel(file)
	for s := range ch {
		fmt.Printf("read: %s", s)
	}
}

func getLinesChannel(file io.ReadCloser) <-chan string {
	ch := make(chan string)

	go (func() {
		buf := make([]byte, 8)
		var sb strings.Builder

		for {
			n, err := file.Read(buf)
			if err == io.EOF {
				file.Close()
				close(ch)
				return
			}
			if err != nil {
				panic(err)
			}

			// Nice trick
			buf = buf[:n]
			for _, b := range buf {
				sb.WriteByte(b)
				if b == '\n' {
					ch <- sb.String()
					sb.Reset()
					continue
				}
			}
		}
	})()

	return ch
}
