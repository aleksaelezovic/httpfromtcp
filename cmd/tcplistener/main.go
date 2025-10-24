package main

import (
	"fmt"
	"net"
	"os"

	"github.com/aleksaelezovic/httpfromtcp/internal/request"
)

func main() {
	l, err := net.Listen("tcp", ":42069")
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	defer l.Close()

	for {
		conn, err := l.Accept()
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		fmt.Printf("New connection has been accepted: %s\n", conn.RemoteAddr().String())

		req, err := request.RequestFromReader(conn)
		if err != nil {
			fmt.Println(err)
		} else {
			fmt.Println("Request line:")
			fmt.Printf("- Method: %s\n", req.RequestLine.Method)
			fmt.Printf("- Target: %s\n", req.RequestLine.RequestTarget)
			fmt.Printf("- Version: %s\n", req.RequestLine.HttpVersion)
			fmt.Println("Headers:")
			for key, values := range req.Headers {
				fmt.Printf("- %s: %s\n", key, values)
			}
			fmt.Println("Body:")
			fmt.Println(string(req.Body))
		}

		conn.Close()
		fmt.Printf("A connection has been closed: %s\n", conn.RemoteAddr().String())
	}
}
