package response

import (
	"fmt"
	"io"
	"strconv"

	"github.com/aleksaelezovic/httpfromtcp/internal/headers"
)

type StatusCode int

const (
	OK                  StatusCode = 200
	BadRequest          StatusCode = 400
	InternalServerError StatusCode = 500
)

type writerState int

const (
	stateStatusLine writerState = iota
	stateHeaders
	stateBody
	stateTrailers
)

type Writer struct {
	writer io.Writer
	state  writerState
}

var ErrInvalidState = fmt.Errorf("invalid response state")

func NewWriter(writer io.Writer) *Writer {
	return &Writer{
		writer: writer,
		state:  stateStatusLine,
	}
}

func (w *Writer) WriteStatusLine(statusCode StatusCode) error {
	if w.state != stateStatusLine {
		return ErrInvalidState
	}

	reasonPhrase := ""
	switch statusCode {
	case OK:
		reasonPhrase = "OK"
	case BadRequest:
		reasonPhrase = "Bad Request"
	case InternalServerError:
		reasonPhrase = "Internal Server Error"
	}
	_, err := io.WriteString(w.writer, fmt.Sprintf("HTTP/1.1 %d %s\r\n", statusCode, reasonPhrase))
	if err != nil {
		return err
	}
	w.state = stateHeaders
	return nil
}

func (w *Writer) WriteHeaders(headers headers.Headers) error {
	if w.state != stateHeaders {
		return ErrInvalidState
	}

	for key, value := range headers {
		_, err := io.WriteString(w.writer, fmt.Sprintf("%s: %s\r\n", key, value))
		if err != nil {
			return err
		}
	}
	_, err := io.WriteString(w.writer, "\r\n")
	if err != nil {
		return err
	}
	w.state = stateBody
	return nil
}

func (w *Writer) WriteBody(body []byte) (int, error) {
	if w.state != stateBody {
		return 0, ErrInvalidState
	}
	n, err := w.writer.Write(body)
	return n, err
}

func (w *Writer) WriteResponseWithBody(statusCode StatusCode, contentType string, body []byte) error {
	headers := headers.NewHeaders()
	headers.Set("Content-Type", contentType)
	headers.Set("Content-Length", strconv.Itoa(len(body)))
	headers.Set("Connection", "close")
	if err := w.WriteStatusLine(statusCode); err != nil {
		return err
	}
	if err := w.WriteHeaders(headers); err != nil {
		return err
	}
	if _, err := w.WriteBody(body); err != nil {
		return err
	}
	return nil
}

func (w *Writer) WriteChunkedBody(body []byte) (int, error) {
	if w.state != stateBody {
		return 0, ErrInvalidState
	}
	size := len(body)
	if size == 0 {
		return 0, nil
	}
	n1, err := fmt.Fprintf(w.writer, "%x\r\n", size)
	if err != nil {
		return n1, err
	}
	n2, err := w.writer.Write(append(body, byte('\r'), byte('\n')))
	return n1 + n2, err
}

func (w *Writer) WriteChunkedBodyDone(trailers headers.Headers) (int, error) {
	if w.state != stateBody {
		return 0, ErrInvalidState
	}
	n1, err := w.writer.Write([]byte("0\r\n"))
	if err != nil {
		return n1, err
	}
	w.state = stateTrailers
	n2, err := w.writeTrailers(trailers)
	return n1 + n2, err
}

func (w *Writer) writeTrailers(headers headers.Headers) (int, error) {
	n1 := 0
	for key, value := range headers {
		n, err := io.WriteString(w.writer, fmt.Sprintf("%s: %s\r\n", key, value))
		if err != nil {
			return n1, err
		}
		n1 += n
	}
	n2, err := io.WriteString(w.writer, "\r\n")
	if err != nil {
		return n1, err
	}
	w.state = stateTrailers
	return n1 + n2, err
}

func (w *Writer) WriteTextResponse(body string, statusCode StatusCode) error {
	headers := getDefaultHeaders(len(body))
	if err := w.WriteStatusLine(statusCode); err != nil {
		return err
	}
	if err := w.WriteHeaders(headers); err != nil {
		return err
	}
	if _, err := w.WriteBody([]byte(body)); err != nil {
		return err
	}
	return nil
}

func getDefaultHeaders(contentLen int) headers.Headers {
	h := headers.NewHeaders()
	h["content-length"] = fmt.Sprintf("%d", contentLen)
	h["connection"] = "close"
	h["content-type"] = "text/plain"
	return h
}
