package server

import (
	"log"
	"net"
	"sync/atomic"

	"github.com/aleksaelezovic/httpfromtcp/internal/response"
)

type Server struct {
	port     int
	listener net.Listener
	closed   atomic.Bool
}

func (s *Server) Close() error {
	s.closed.Store(true)
	return s.listener.Close()
}

func (s *Server) listen() {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			if s.closed.Load() {
				break
			}
			log.Printf("Could not accept connection: %v", err)
			continue
		}
		go s.handle(conn)
	}
}

func (s *Server) handle(conn net.Conn) {
	defer conn.Close()
	headers := response.GetDefaultHeaders(0)
	err := response.WriteStatusLine(conn, response.OK)
	if err != nil {
		log.Printf("Could not write status line: %v", err)
		return
	}
	err = response.WriteHeaders(conn, headers)
	if err != nil {
		log.Printf("Could not write headers: %v", err)
		return
	}
}

func Serve(port int) (*Server, error) {
	l, err := net.Listen("tcp", ":42069")
	if err != nil {
		return nil, err
	}
	server := &Server{
		port:     port,
		listener: l,
		closed:   atomic.Bool{},
	}
	server.closed.Store(false)
	go server.listen()
	return server, nil
}
