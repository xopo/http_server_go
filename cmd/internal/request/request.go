package request

import (
	"bytes"
	"fmt"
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
			break dance

		case StatusHeader:
			n, done, err := r.Headers.Parse(curData)
			if done && n == 0 {
				r.state = StatusBody
				bytesRead += len([]byte("\r\n"))
				break dance
			}
			if err != nil { // if err or empty line == end of request headers, will be follow by body
				return 0, err
			}
			if n == 0 || !done { // not found \r\n yet
				break dance
			}
			bytesRead += n

			return n, nil

		case StatusBody:
			r.Headers.ForEach(func(key, val string) {
				fmt.Printf("[%s] - %s\n", key, val)
			})
			bodySize := r.Headers.GetBodySize()
			if bodySize == 0 {
				r.state = StatusDone
				break dance
			}
			remaining := min(bodySize-len(r.Body), len(curData))
			slog.Info("\n Parse Body", "bodysize", bodySize, "data", string(curData), "parsed", r.Body, "remaining", remaining)
			r.Body += string(curData[:remaining])
			fmt.Println(r.Body)
			bytesRead += remaining
			if len(r.Body) == bodySize {
				slog.Info("here exit", "read body", r.Body, "bodysyze", bodySize)
				r.state = StatusDone
			}
			return remaining, nil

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
	for !request.done() && !request.error() {
		n, err := reader.Read(buf[bufLength:])
		// Todo what to do with errors? should send them back or kill
		if err == io.EOF {
			break
		}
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
