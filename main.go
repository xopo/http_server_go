package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

const fileName = "messages.txt"

func main() {
	fmt.Println(strings.Repeat("===", 20))
	file, error := os.Open(fileName)
	if error != nil {
		log.Fatal("cannot read file with err %w", error)
	}

	lines := getLinesChannel(file)
	for line := range lines {
		fmt.Printf("read: %s\n", line)
	}
}

func getLinesChannel(f io.ReadCloser) <-chan string {
	out := make(chan string, 1)
	go func() {
		defer f.Close()
		defer close(out)
		str := ""
		for {
			data := make([]byte, 8)
			n, err := f.Read(data)
			if err != nil {
				break
			}
			data = data[:n]
			if i := bytes.IndexByte(data, '\n'); i != -1 {
				str += string(data[:i])
				out <- str
				data = data[i+1:]
				str = ""
			}
			str += string(data)
		}
	}()
	return out
}
