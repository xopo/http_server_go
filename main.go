package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

const fileName = "messages.txt"

func main() {
	file, error := os.Open(fileName)
	if error != nil {
		log.Fatal("cannot read file with err %w", error)
	}
	defer file.Close()
	container := []string{}
	chunkSize := 6

	for {
		chunk := make([]byte, chunkSize)
		data, err := file.Read(chunk)
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Printf("got error reading chunk: %s\n", err)
			break
		}
		container = append(container, string(chunk[:data]))
		fmt.Printf("read: %s\n", string(chunk[:data]))
		if data < chunkSize {
			break
		}

	}

	fmt.Println(strings.Join(container, ""))
}
