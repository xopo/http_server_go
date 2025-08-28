// Package response to deal with server response
package response

import (
	"fmt"
	"io"
	"strconv"

	"daniel.http.go/cmd/internal/headers"
)

type StatusError string

func (se StatusError) Error() string {
	return string(se)
}

const ErrorUnknownStatusCode StatusError = "Unknown status code"

type Response struct{}

type StatusCode int

const (
	StatusCodeOk              StatusCode = 200
	StatusBadRequest          StatusCode = 400
	StatusNotFound            StatusCode = 404
	StatusInternalServerError StatusCode = 500
)

func WriteStatusLine(w io.Writer, statusCode StatusCode) error {
	line := []byte("HTTP/1.1 ")
	switch statusCode {
	case StatusCodeOk:
		line = fmt.Append(line, 200, " OK ")
	case StatusBadRequest:
		line = fmt.Append(line, 400, " Bad Request ")
	case StatusNotFound:
		line = fmt.Append(line, 404, " Bad Request ")
	case StatusInternalServerError:
		line = fmt.Append(line, 500, " Internal Server Error ")
	default:
		return ErrorUnknownStatusCode
	}
	_, err := w.Write(line)
	return err
}

func GetDefaultHeaders(contentLen int) *headers.Headers {
	h := headers.NewHeaders()
	h.Set("Content-Length", strconv.Itoa(contentLen))
	h.Set("Connection", "close")
	h.Set("Content-Type", "text/plain")

	return h
}
