package server

import (
	"bytes"
	"io"

	"github.com/aleksaelezovic/httpfromtcp/internal/request"
	"github.com/aleksaelezovic/httpfromtcp/internal/response"
)

type HandlerError struct {
	Code    int
	Message string
}

type Handler func(w io.Writer, req *request.Request) *HandlerError

func NewHandlerError(code response.StatusCode, message string) *HandlerError {
	return &HandlerError{
		Code:    int(code),
		Message: message,
	}
}

func (h *HandlerError) Error() string {
	return h.Message
}

func (h *HandlerError) WriteResponse(w io.Writer) error {
	err := response.WriteStatusLine(w, response.StatusCode(h.Code))
	if err != nil {
		return err
	}
	err = response.WriteHeaders(w, response.GetDefaultHeaders(len(h.Message)))
	if err != nil {
		return err
	}
	_, err = io.Copy(w, bytes.NewBuffer([]byte(h.Message)))
	if err != nil {
		return err
	}
	return nil
}
