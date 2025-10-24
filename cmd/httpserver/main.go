package main

import (
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/aleksaelezovic/httpfromtcp/internal/request"
	"github.com/aleksaelezovic/httpfromtcp/internal/response"
	"github.com/aleksaelezovic/httpfromtcp/internal/server"
)

const port = 42069

func main() {
	server, err := server.Serve(port, func(w *response.Writer, req *request.Request) {
		if req.RequestLine.RequestTarget == "/video" {
			bytes, err := os.ReadFile("assets/vim.mp4")
			if err != nil {
				log.Printf("Error reading file: %v", err)
				return
			}
			w.WriteResponseWithBody(200, "video/mp4", bytes)
			return
		}
		if path, found := strings.CutPrefix(req.RequestLine.RequestTarget, "/httpbin"); found {
			req.RequestLine.RequestTarget = path
			handlerProxyHttpbin(w, req)
			return
		}
		if req.RequestLine.RequestTarget == "/yourproblem" {
			handlerYourProblem(w)
			return
		}
		if req.RequestLine.RequestTarget == "/myproblem" {
			handlerMyProblem(w)
			return
		}
		handlerOK(w)
	})
	if err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
	defer server.Close()
	log.Println("Server started on port", port)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	log.Println("Server gracefully stopped")
}
