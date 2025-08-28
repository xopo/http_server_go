package main

import (
	"fmt"
	"io"
	"log"
	"net"
	"strings"

	"daniel.http.go/cmd/internal/request"
)

const fileName = "messages.txt"

func main() {
	fmt.Println(strings.Repeat("===", 20))
	listener, error := net.Listen("tcp", ":42069")
	if error != nil {
		log.Fatal("cannot read file with err %w", error)
	}

	// lines := getLinesChannel(listener)
	// for line := range lines {
	// 	fmt.Printf("read: %s\n", line)
	// }
	fmt.Println("listening: 42069")
	for {
		con, err := listener.Accept()
		if err != nil {
			break
		}

		r, err := request.RequestFromReader(con)
		if err != nil && err != io.EOF {
			log.Fatal("error", "error", err)
		}
		fmt.Println("Request line:")
		fmt.Printf("Method: %s\n", r.RequestLine.Method)
		fmt.Printf("Target: %s\n", r.RequestLine.RequestTarget)
		fmt.Printf("Version: %s\n", r.RequestLine.HTTPVersion)
		fmt.Printf("\n\nHeaders:\n")
		r.Headers.ForEach(func(key, value string) {
			fmt.Printf("%s: %s\n", key, value)
		})
		fmt.Printf("\nBody:\n")
		fmt.Printf("%s\n", r.Body)
	}
}
