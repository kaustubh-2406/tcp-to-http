package main

import (
	"fmt"
	"io"
	"os"
)

var filename string = "message.txt"

func main() {
	file, err := os.Open(filename)
	if err != nil {
		panic(fmt.Sprintf("File %s not found", filename))
	}

	buf := make([]byte, 8)
	for {
		n, err := file.Read(buf)
		if err == io.EOF {
			break
		}
		if err != nil {
			panic(err)
		}
		fmt.Printf("read: %s\n", string(buf[:n]))
	}
}
