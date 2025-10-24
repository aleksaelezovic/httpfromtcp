package headers

import (
	"bytes"
	"errors"
	"strings"
	"unicode"
)

type Headers map[string]string

func (h Headers) Get(fieldname string) string {
	fieldname = strings.ToLower(fieldname)
	return h[fieldname]
}

func (h Headers) Set(fieldname, value string) {
	fieldname = strings.ToLower(fieldname)
	h[fieldname] = value
}

func (h Headers) Parse(data []byte) (n int, done bool, err error) {
	sepIdx := bytes.Index(data, []byte("\r\n"))
	if sepIdx == 0 {
		return 2, true, nil
	}
	if sepIdx == -1 {
		return 0, false, nil
	}
	headerStr := string(data[:sepIdx])
	headerStr = strings.TrimSpace(headerStr)
	words := strings.Split(headerStr, " ")
	if len(words) < 2 {
		return 0, false, errors.New("invalid header")
	}
	fieldName := words[0]
	if !strings.HasSuffix(fieldName, ":") {
		return 0, false, errors.New("invalid header")
	}
	fieldName = strings.TrimSuffix(fieldName, ":")
	if fieldName == "" {
		return 0, false, errors.New("invalid header")
	}
	fieldValue := ""
	for _, word := range words[1:] {
		if word == "" {
			continue
		}
		if fieldValue == "" {
			fieldValue = word
		} else {
			return 0, false, errors.New("invalid header")
		}
	}
	fieldName = strings.ToLower(fieldName)
	for _, ch := range fieldName {
		if !unicode.IsLetter(ch) && !unicode.IsNumber(ch) && !strings.ContainsRune("!#$%&'*+-.^_`|~", ch) {
			return 0, false, errors.New("invalid header")
		}
	}
	if h[fieldName] != "" {
		h[fieldName] += ", " + fieldValue
	} else {
		h[fieldName] = fieldValue
	}
	return sepIdx + 2, false, nil
}

func NewHeaders() Headers {
	return make(Headers)
}
