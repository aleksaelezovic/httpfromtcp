package main

import (
	"fmt"
	"io"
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
	f, err := os.Open("messages.txt")
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	ch := getLinesChannel(f)
	for line := range ch {
		fmt.Printf("read: %s\n", line)
	}
}
