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
		fmt.Printf("read: %s\n", s)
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
