package request

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"unicode"
)

type Request struct {
	RequestLine RequestLine
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

func parseRequestLine(request []byte) (RequestLine, error) {
	lines := bytes.Split(request, []byte("\r\n"))
	if len(lines) == 0 {
		return RequestLine{}, errors.New("empty request")
	}
	firstLine := strings.Split(string(lines[0]), " ")
	if len(firstLine) != 3 {
		return RequestLine{}, errors.New("invalid request line")
	}
	method, requestTarget, httpVersion := firstLine[0], firstLine[1], firstLine[2]
	for _, c := range method {
		if !(unicode.IsLetter(c) && unicode.IsUpper(c)) {
			return RequestLine{}, errors.New("invalid method")
		}
	}
	if httpVersion != "HTTP/1.1" {
		return RequestLine{}, errors.New("unsupported HTTP version")
	}
	return RequestLine{
		HttpVersion:   strings.Split(httpVersion, "/")[1],
		RequestTarget: requestTarget,
		Method:        method,
	}, nil
}

func RequestFromReader(r io.Reader) (*Request, error) {
	request, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	requestLine, err := parseRequestLine(request)
	if err != nil {
		return nil, err
	}
	return &Request{
		RequestLine: requestLine,
	}, nil
}
