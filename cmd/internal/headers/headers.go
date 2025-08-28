// Package headers this guy should parse headers from a TCP connection
package headers

import (
	"bytes"
	"fmt"
	"io"
	"strconv"
	"strings"
)

type (
	HeaderError string
)

func (he HeaderError) Error() string {
	return string(he)
}

const (
	HeaderInvalidChar HeaderError = "Invalid characters in header"
	HeaderFormatError HeaderError = "Bad formated header"
	HeaderKeyError    HeaderError = "Header key invalid"
)

func isToken(str string) bool {
	for _, ch := range str {
		found := false
		if ch >= 'A' && ch <= 'Z' || ch >= 'a' && ch <= 'z' || ch >= '0' && ch <= '9' {
			found = true
		}
		switch ch {
		case '#', '$', '&', '\\', '*', '-', '.', '^', '_', '`', '~', '|', '!', '%':
			found = true
		}
		if !found {
			fmt.Printf("Bad char %c\n", ch)
			return found
		}

	}
	return true
}

var (
	rn     = []byte("\r\n")
	bspace = []byte(" ")
)

type Headers struct {
	headers map[string]string
}

func (h *Headers) Get(key string) (string, bool) {
	value, found := h.headers[strings.ToLower(key)]
	return value, found
}

func (h *Headers) GetBodySize() int {
	value, found := h.Get("content-length")
	if !found {
		return 0
	}
	val, err := strconv.Atoi(value)
	if err != nil {
		return 0
	}
	return val
}

func (h *Headers) Set(key, val string) {
	key = strings.ToLower(key)
	// check if key already exists
	if v, ok := h.headers[key]; ok {
		h.headers[key] = fmt.Sprintf("%s, %s", v, val)
	} else {
		h.headers[key] = val
	}
}

func (h *Headers) ForEach(cb func(key, value string)) {
	for key, value := range h.headers {
		cb(key, value)
	}
}

func (h *Headers) HasBody() bool {
	bodySize := h.GetBodySize()
	return bodySize > 0
}

func (h *Headers) Parse(data []byte) (int, bool, error) {
	read := 0
	done := false
	for {
		idx := bytes.Index(data[read:], rn)
		if idx == -1 {
			break
		}
		// empty header or space between header and body
		if idx == 0 {
			done = true
			break
		}

		key, value, err := parseHeader(data[read : idx+read])
		if err != nil {
			return read, done, err
		}

		if !isToken(key) {
			return 0, done, HeaderInvalidChar
		}

		h.Set(key, value)
		// we read from 0 to idx - the place where \r\n is and also \r\n
		read += idx + len(rn)
		// done = true
		// data = data[read:]

	}
	return read, done, nil
}

func (h *Headers) WriteHeaders(w io.Writer) {
	line := []byte{}
	h.ForEach(func(key, val string) {
		line = fmt.Appendf(line, "%s: %s\r\n", key, val)
	})

	line = fmt.Appendf(line, "\r\n")

	w.Write(line)
}

func parseHeader(fieldLine []byte) (string, string, error) {
	parts := bytes.SplitN(fieldLine, []byte(":"), 2)
	if len(parts) != 2 {
		return "", "", HeaderFormatError
	}
	name := parts[0]
	value := bytes.TrimSpace(parts[1])

	if bytes.HasSuffix(name, bspace) || bytes.HasPrefix(name, bspace) || len(name) == 0 {
		return "", "", HeaderKeyError
	}

	return string(name), string(value), nil
}

func NewHeaders() *Headers {
	return &Headers{
		headers: map[string]string{},
	}
}
