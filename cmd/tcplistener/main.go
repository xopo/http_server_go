package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net"
	"strings"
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
	fmt.Println("listening")
	for {
		con, err := listener.Accept()
		if err != nil {
			break
		}
		for line := range getLinesChannel(con) {
			fmt.Printf("read: %s\n", line)
		}
		fmt.Println("chanel closed")
	}
}

func getLinesChannel(f io.ReadCloser) <-chan string {
	out := make(chan string, 1)
	go func() {
		defer f.Close()
		defer close(out)
		fmt.Println("Chanel open")
		str := ""
		for {
			data := make([]byte, 8)
			n, err := f.Read(data)
			if err != nil {
				break
			}
			// fmt.Println("-- ", string(data[:n]))
			data = data[:n]
			if i := bytes.IndexByte(data, '\n'); i != -1 {
				str += string(data[:i])
				out <- str
				data = data[i+1:]
				str = ""
			}
			str += string(data)
		}
		out <- str
	}()
	return out
}
