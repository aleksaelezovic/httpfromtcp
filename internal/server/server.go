package server

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net"
	"sync/atomic"

	"github.com/aleksaelezovic/httpfromtcp/internal/request"
	"github.com/aleksaelezovic/httpfromtcp/internal/response"
)

type Server struct {
	port     int
	listener net.Listener
	closed   atomic.Bool
	handler  Handler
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
	req, err := request.RequestFromReader(conn)
	if err != nil {
		err = NewHandlerError(400, "Bad request").WriteResponse(conn)
		if err != nil {
			log.Printf("Could not write error response: %v", err)
		}
		return
	}
	buf := bytes.NewBuffer([]byte{})
	handlerErr := s.handler(buf, req)
	if handlerErr != nil {
		err = handlerErr.WriteResponse(conn)
		if err != nil {
			log.Printf("Could not write error response: %v", err)
		}
	} else {
		headers := response.GetDefaultHeaders(buf.Len())
		err = response.WriteStatusLine(conn, response.OK)
		if err != nil {
			log.Printf("Could not write status line: %v", err)
		}
		err = response.WriteHeaders(conn, headers)
		if err != nil {
			log.Printf("Could not write headers: %v", err)
		}
		_, err = io.Copy(conn, buf)
		if err != nil {
			log.Printf("Could not write response body: %v", err)
		}
	}
}

func Serve(port int, handler Handler) (*Server, error) {
	l, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return nil, err
	}
	server := &Server{
		port:     port,
		listener: l,
		closed:   atomic.Bool{},
		handler:  handler,
	}
	server.closed.Store(false)
	go server.listen()
	return server, nil
}
