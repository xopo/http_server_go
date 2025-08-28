// Package request  to deal with request
package request

import (
	"bytes"
	"io"
	"log/slog"
	"slices"

	"daniel.http.go/cmd/internal/headers"
)

type RequestError string

func (er RequestError) Error() string {
	return string(er)
}

var (
	InvalidRequestError   RequestError = "incorrect request receive"
	ErrBadFormatedRequest RequestError = "request is incorrect formated"
	ErrParseSateError     RequestError = "parser in error state"
	ErrUnsuportedRequest  RequestError = "request format not supported"
	SEPARATOR                          = []byte("\r\n")
)

type RequestLine struct {
	HTTPVersion   string
	Method        string
	RequestTarget string
}

type (
	parserState string

	Request struct {
		RequestLine RequestLine
		Headers     headers.Headers
		state       parserState
		Body        string
	}
)

const (
	StatusBody   parserState = "body"
	StatusDone   parserState = "done"
	StatusError  parserState = "error"
	StatusHeader parserState = "headers"
	StatusInit   parserState = "init"
)

var SEP = []byte("\r\n")

func (r *Request) parse(data []byte) (int, error) {
	bytesRead := 0
dance:
	for {
		curData := data[bytesRead:]
		switch r.state {
		case StatusError:
			return 0, ErrParseSateError
		case StatusInit:
			reqLine, size, err := parseRequestLine(curData)
			if err != nil {
				r.state = StatusError
				return 0, err
			}
			if size == 0 {
				break dance
			}
			r.RequestLine = *reqLine
			bytesRead += size
			r.state = StatusHeader // status done, can continue to next

		case StatusHeader:
			n, done, err := r.Headers.Parse(curData)
			if err != nil { // if err or empty line == end of request headers, will be follow by body
				return 0, err
			}
			bytesRead += n
			if done {
				bytesRead += len(SEP)
				if r.Headers.HasBody() {
					r.state = StatusBody
				} else {
					r.state = StatusDone
				}
				slog.Info("on done -> body", "data", data)
				continue
			}
			if n == 0 || !done { // not found \r\n yet
				break dance
			}

		case StatusBody:
			// if ifx := bytes.Index(curData, SEP); len(r.Body) == 0 && ifx == 0 {
			// 	slog.Info("got you")
			// }
			bodySize := r.Headers.GetBodySize()
			remaining := min(bodySize-len(r.Body), len(curData))
			slog.Info("-- body state", "curData: ", string(curData), "remaining", remaining, "bytes read", bytesRead)
			r.Body += string(curData[:remaining])
			bytesRead += remaining
			if len(r.Body) == bodySize {
				r.state = StatusDone
			}
			break dance
		case StatusDone:
			break dance
		default:
			panic("boom bad programming")
		}
	}

	return bytesRead, nil
}

func (r *Request) done() bool {
	return r.state == StatusDone
}

func (r *Request) error() bool {
	return r.state == StatusError
}

/**
* HTTP Protocol is a text communication protocol in the form:
* GET /segment  -- first segment
* * headers 		-- parts
* \r\n					-- empty line
* body					-- body
* func parseRequest() extracts this informations
 */
func parseRequestLine(b []byte) (*RequestLine, int, error) {
	requestLine := &RequestLine{}
	idx := bytes.Index(b, SEPARATOR)
	// separator not found
	if idx == -1 {
		return requestLine, 0, nil
	}

	startLine := b[:idx]
	// index of separator = first char of \r\n + len of it since we don't want to read it again
	read := idx + len(SEPARATOR)

	// split start line
	parts := bytes.Split(startLine, []byte(" "))
	if len(parts) != 3 {
		return requestLine, 0, ErrBadFormatedRequest
	}

	httpParts := bytes.Split(parts[2], []byte("/"))
	if len(httpParts) != 2 || string(httpParts[1]) != "1.1" ||
		!slices.Contains([]string{"GET", "POST", "PUT", "DELETE", "UPDATE"}, string(parts[0])) {
		return requestLine, 0, ErrBadFormatedRequest
	}

	requestLine = &RequestLine{
		Method:        string(parts[0]),
		RequestTarget: string(parts[1]),
		HTTPVersion:   string(httpParts[1]),
	}

	return requestLine, read, nil
}

func newRequest() *Request {
	return &Request{
		state:   StatusInit,
		Headers: *headers.NewHeaders(),
	}
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	request := newRequest()

	buf := make([]byte, 1024)
	bufLength := 0
	for !request.done() {
		n, err := reader.Read(buf[bufLength:])
		// Todo what to do with errors? should send them back or kill
		if err != nil {
			return nil, err
		}

		bufLength += n
		readN, err := request.parse(buf[:bufLength])
		if err != nil {
			return nil, err
		}

		// remove parsed part by moving data forward inside the slice
		copy(buf, buf[readN:bufLength])
		bufLength -= readN // update buffer size

	}
	return request, nil
}
