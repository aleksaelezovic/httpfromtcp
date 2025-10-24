package main

import (
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/aleksaelezovic/httpfromtcp/internal/headers"
	"github.com/aleksaelezovic/httpfromtcp/internal/request"
	"github.com/aleksaelezovic/httpfromtcp/internal/response"
)

func handlerProxyHttpbin(w *response.Writer, r *request.Request) {
	resp, err := http.Get(fmt.Sprintf("https://httpbin.org%s", r.RequestLine.RequestTarget))
	if err != nil {
		fmt.Printf("Error getting response from httpbin.org: %v", err)
		return
	}
	headers := headers.NewHeaders()
	for key, val := range resp.Header {
		headers.Set(key, strings.Join(val, ", "))
	}
	delete(headers, "content-length")
	headers.Set("Transfer-Encoding", "chunked")
	err = w.WriteStatusLine(response.StatusCode(resp.StatusCode))
	if err != nil {
		fmt.Printf("Error writing status line: %v", err)
		return
	}
	err = w.WriteHeaders(headers)
	if err != nil {
		fmt.Printf("Error writing headers: %v", err)
		return
	}
	b := make([]byte, 1024)
	for {
		n, err := resp.Body.Read(b)
		if err != nil {
			if err == io.EOF {
				break
			}
			fmt.Printf("Error reading response from httpbin.org: %v", err)
			return
		}
		fmt.Printf("Read %d bytes from httpbin.org\n", n)
		n, err = w.WriteChunkedBody(b[:n])
		if err != nil {
			fmt.Printf("Error writing response: %v", err)
			return
		}
	}
	_, err = w.WriteChunkedBodyDone()
	if err != nil {
		fmt.Printf("Error writing response: %v", err)
		return
	}
}

func handlerOK(w *response.Writer) {
	err := w.WriteResponseWithBody(response.OK, "text/html", []byte(`
		<html>
		  <head>
		    <title>200 OK</title>
		  </head>
		  <body>
		    <h1>Success!</h1>
		    <p>Your request was an absolute banger.</p>
		  </body>
		</html>`))
	if err != nil {
		fmt.Printf("Error writing response: %v", err)
	}
}

func handlerYourProblem(w *response.Writer) {
	err := w.WriteResponseWithBody(response.BadRequest, "text/html", []byte(`
		<html>
		  <head>
		    <title>400 Bad Request</title>
		  </head>
		  <body>
		    <h1>Bad Request</h1>
		    <p>Your request honestly kinda sucked.</p>
		  </body>
		</html>`))
	if err != nil {
		fmt.Printf("Error writing response: %v", err)
	}
}

func handlerMyProblem(w *response.Writer) {
	err := w.WriteResponseWithBody(response.InternalServerError, "text/html", []byte(`
		<html>
		  <head>
		    <title>500 Internal Server Error</title>
		  </head>
		  <body>
		    <h1>Internal Server Error</h1>
		    <p>Okay, you know what? This one is on me.</p>
		  </body>
		</html>`))
	if err != nil {
		fmt.Printf("Error writing response: %v", err)
	}
}
