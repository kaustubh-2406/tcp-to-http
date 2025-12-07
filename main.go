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

	buf := make([]byte, 8)
	var sb strings.Builder

	for {
		n, err := file.Read(buf)
		if err == io.EOF {
			break
		}
		if err != nil {
			panic(err)
		}

		for i := range n {
			b := buf[i]
			sb.WriteByte(b)
			if b == '\n' {
				fmt.Printf("read: %s", sb.String())
				sb.Reset()
				continue
			}
		}
	}
}
