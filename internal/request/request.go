package request

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode"

	"github.com/aleksaelezovic/httpfromtcp/internal/headers"
)

type requestState int

const (
	requestStateInitialized requestState = iota
	requestStateParsingHeaders
	requestStateParsingBody
	requestStateDone
)

type Request struct {
	RequestLine RequestLine
	Headers     headers.Headers
	Body        []byte
	state       requestState
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

func (r *Request) parse(data []byte) (int, error) {
	switch r.state {
	case requestStateDone:
		return 0, errors.New("request already parsed")
	case requestStateInitialized:
		{
			requestLine, parsed, err := parseRequestLine(data)
			if err != nil {
				return 0, err
			}
			if parsed == 0 {
				return 0, nil
			}
			r.RequestLine = requestLine
			r.state = requestStateParsingHeaders
			return parsed, nil
		}
	case requestStateParsingHeaders:
		{
			n, done, err := r.Headers.Parse(data)
			if done {
				if r.Headers.Get("Content-Length") != "" {
					contentLength, err := strconv.Atoi(r.Headers.Get("Content-Length"))
					if err != nil {
						return 0, errors.New("invalid content-length header")
					}
					if contentLength == 0 {
						r.state = requestStateDone
					} else {
						r.state = requestStateParsingBody
					}
				} else {
					r.state = requestStateDone
				}
			}
			return n, err
		}
	case requestStateParsingBody:
		{
			r.Body = append(r.Body, data...)
			contentLength, err := strconv.Atoi(r.Headers.Get("Content-Length"))
			if err != nil {
				return 0, errors.New("invalid content-length header")
			}
			if len(r.Body) > contentLength {
				return 0, errors.New("content length mismatch")
			}
			if len(r.Body) == contentLength {
				r.state = requestStateDone
				return contentLength, nil
			}
			return len(data), nil
		}
	default:
		return 0, errors.New("invalid request state")
	}
}

func parseRequestLine(data []byte) (RequestLine, int, error) {
	sepIdx := bytes.Index(data, []byte("\r\n"))
	if sepIdx == -1 {
		return RequestLine{}, 0, nil
	}
	firstLine := strings.Split(string(data[:sepIdx]), " ")
	if len(firstLine) != 3 {
		return RequestLine{}, sepIdx + 2, errors.New("invalid request line")
	}
	method, requestTarget, httpVersion := firstLine[0], firstLine[1], firstLine[2]
	for _, c := range method {
		if !(unicode.IsLetter(c) && unicode.IsUpper(c)) {
			return RequestLine{}, sepIdx + 2, errors.New("invalid method")
		}
	}
	if httpVersion != "HTTP/1.1" {
		fmt.Println(firstLine)
		fmt.Println(httpVersion)
		return RequestLine{}, sepIdx + 2, errors.New("unsupported HTTP version")
	}
	requestLine := RequestLine{
		HttpVersion:   strings.Split(httpVersion, "/")[1],
		RequestTarget: requestTarget,
		Method:        method,
	}
	return requestLine, sepIdx + 2, nil
}

func RequestFromReader(r io.Reader) (*Request, error) {
	b := make([]byte, 8)
	req := &Request{
		state:   requestStateInitialized,
		Headers: headers.NewHeaders(),
	}
	bRead := 0
	bParsed := 0
	for {
		if req.state == requestStateDone {
			break
		}

		n, err := r.Read(b[bRead:])
		bRead += n
		if err != nil {
			if err == io.EOF {
				if bRead <= bParsed {
					break
				}
			} else {
				return nil, err
			}
		}

		for {
			n, err = req.parse(b[bParsed:bRead])
			bParsed += n
			if err != nil {
				return nil, err
			}

			if bRead == len(b) {
				bNew := make([]byte, len(b)*2)
				copy(bNew, b)
				b = bNew
			}
			if n == 0 || req.state == requestStateDone {
				break
			}
		}
	}
	if req.state != requestStateDone {
		return nil, errors.New("partially parsed request")
	}
	return req, nil
}
