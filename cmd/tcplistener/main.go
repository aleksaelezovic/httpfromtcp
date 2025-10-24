package main

import (
	"fmt"
	"io"
	"net"
	"os"
	"strings"
)

func getLinesChannel(f io.ReadCloser) <-chan string {
	ch := make(chan string)
	go func() {
		defer f.Close()
		line := ""
		b := make([]byte, 8)
		for {
			n, err := f.Read(b)
			if err != nil {
				if err == io.EOF {
					break
				}
				fmt.Println(err)
				os.Exit(1)
			}
			if n == 0 {
				break
			}

			parts := strings.Split(string(b[:n]), "\n")
			line += parts[0]
			if len(parts) == 1 {
				continue
			} else {
				ch <- line
				for i, part := range parts[1:] {
					line = part
					if i != len(parts[1:])-1 {
						ch <- line
						line = ""
					}
				}
			}
		}
		ch <- line
		close(ch)
	}()
	return ch
}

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

		for line := range getLinesChannel(conn) {
			fmt.Println(line)
		}
		conn.Close()
		fmt.Printf("A connection has been closed: %s\n", conn.RemoteAddr().String())
	}
}
