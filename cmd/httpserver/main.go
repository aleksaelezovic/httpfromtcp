package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/aleksaelezovic/httpfromtcp/internal/headers"
	"github.com/aleksaelezovic/httpfromtcp/internal/request"
	"github.com/aleksaelezovic/httpfromtcp/internal/response"
	"github.com/aleksaelezovic/httpfromtcp/internal/server"
)

const port = 42069

func main() {
	server, err := server.Serve(port, func(w *response.Writer, req *request.Request) {
		statusCode := response.OK
		body := `<html>
		  <head>
		    <title>200 OK</title>
		  </head>
		  <body>
		    <h1>Success!</h1>
		    <p>Your request was an absolute banger.</p>
		  </body>
		</html>`
		if req.RequestLine.RequestTarget == "/yourproblem" {
			statusCode = response.BadRequest
			body = `<html>
			  <head>
			    <title>400 Bad Request</title>
			  </head>
			  <body>
			    <h1>Bad Request</h1>
			    <p>Your request honestly kinda sucked.</p>
			  </body>
			</html>`
		}
		if req.RequestLine.RequestTarget == "/myproblem" {
			statusCode = response.InternalServerError
			body = `<html>
			  <head>
			    <title>500 Internal Server Error</title>
			  </head>
			  <body>
			    <h1>Internal Server Error</h1>
			    <p>Okay, you know what? This one is on me.</p>
			  </body>
			</html>`
		}
		headers := headers.NewHeaders()
		headers.Set("Content-Type", "text/html")
		headers.Set("Content-Length", strconv.Itoa(len(body)))
		headers.Set("Connection", "close")
		err := w.WriteStatusLine(statusCode)
		if err != nil {
			fmt.Printf("Error writing status line: %v", err)
		}
		err = w.WriteHeaders(headers)
		if err != nil {
			fmt.Printf("Error writing headers: %v", err)
		}
		_, err = w.WriteBody([]byte(body))
		if err != nil {
			fmt.Printf("Error writing body: %v", err)
		}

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
