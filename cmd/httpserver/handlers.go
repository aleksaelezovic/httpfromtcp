package main

import (
	"crypto/sha256"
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
	h := headers.NewHeaders()
	for key, val := range resp.Header {
		h.Set(key, strings.Join(val, ", "))
	}
	delete(h, "content-length")
	h.Set("Transfer-Encoding", "chunked")
	h.Set("Trailer", "X-Content-SHA256, X-Content-Length")
	err = w.WriteStatusLine(response.StatusCode(resp.StatusCode))
	if err != nil {
		fmt.Printf("Error writing status line: %v", err)
		return
	}
	err = w.WriteHeaders(h)
	if err != nil {
		fmt.Printf("Error writing headers: %v", err)
		return
	}
	b := make([]byte, 1024)
	body := make([]byte, 0)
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
		body = append(body, b[:n]...)
		n, err = w.WriteChunkedBody(b[:n])
		if err != nil {
			fmt.Printf("Error writing response: %v", err)
			return
		}
	}
	t := headers.NewHeaders()
	t["X-Content-SHA256"] = fmt.Sprintf("%x", sha256.Sum256(body))
	t["X-Content-Length"] = fmt.Sprintf("%d", len(body))
	_, err = w.WriteChunkedBodyDone(t)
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
