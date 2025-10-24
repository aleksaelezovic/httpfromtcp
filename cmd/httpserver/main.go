package main

import (
	"io"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/aleksaelezovic/httpfromtcp/internal/request"
	"github.com/aleksaelezovic/httpfromtcp/internal/response"
	"github.com/aleksaelezovic/httpfromtcp/internal/server"
)

const port = 42069

func main() {
	server, err := server.Serve(port, func(w io.Writer, req *request.Request) *server.HandlerError {
		if req.RequestLine.RequestTarget == "/yourproblem" {
			return server.NewHandlerError(response.BadRequest, "Your problem is not my problem\n")
		}
		if req.RequestLine.RequestTarget == "/myproblem" {
			return server.NewHandlerError(response.InternalServerError, "Woopsie, my bad\n")
		}
		w.Write([]byte("All good, frfr\n"))
		return nil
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
