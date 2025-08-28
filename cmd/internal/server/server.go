// Package server - where server stuff happens
package server

import (
	"fmt"
	"io"
	"net"
)

type Server struct{ closed bool }

func (s *Server) Close() error {
	fmt.Println("Close me papa")
	s.closed = true
	return nil
}

func Serve(port uint16) (*Server, error) {
	server := &Server{}
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return server, err
	}
	fmt.Println("I am the server started at port", port)
	runServer(server, listener)
	return server, nil
}

func runServer(srv *Server, listener net.Listener) {
	for {
		conn, err := listener.Accept()
		if srv.closed {
			return
		}
		if err != nil {
			return
		}
		go runConnection(srv, conn)
	}
}

func runConnection(srv *Server, conn io.ReadWriteCloser) error {
	content := "Hello World!"
	out := fmt.Appendf(nil, "HTTP/1.1 200 OK\r\nContent-type: text/plain\r\nContent-length: %d\r\n\r\n%s", len(content), content)
	conn.Write(out)
	return conn.Close()
}
