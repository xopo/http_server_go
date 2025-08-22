package request

import (
	"bytes"
	"fmt"
	"io"
	"slices"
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
		state       parserState
	}
)

const (
	InitStatus  parserState = "init"
	ErrorStatus parserState = "error"
	DoneStatus  parserState = "done"
)

func (r *Request) parse(data []byte) (int, error) {
	bytesRead := 0
outer:
	switch r.state {
	case ErrorStatus:
		return 0, ErrParseSateError
	case InitStatus:
		reqLine, size, err := parseRequestLine(data[bytesRead:])
		if err != nil {
			return size, err
		}
		if size == 0 {
			break outer
		}
		r.RequestLine = *reqLine
		bytesRead += size
		r.state = DoneStatus
	case DoneStatus:
		break outer
	}
	return bytesRead, nil
}

func (r *Request) done() bool {
	return r.state == DoneStatus
}

func (r *Request) error() bool {
	return r.state == ErrorStatus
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
	// restOfMessage := b[idx+len(SEPARATOR):]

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
	fmt.Println("http parts", httpParts)

	requestLine = &RequestLine{
		Method:        string(parts[0]),
		RequestTarget: string(parts[1]),
		HTTPVersion:   string(httpParts[1]),
	}

	return requestLine, read, nil
}

func newRequest() *Request {
	return &Request{
		state: InitStatus,
	}
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	request := newRequest()

	buf := make([]byte, 1024)
	bufLength := 0
	for !request.done() && !request.error() {
		fmt.Printf("...reading buflen: %d\n", bufLength)
		n, err := reader.Read(buf[bufLength:])
		// Todo what to do with errors? should send them back or kill
		fmt.Printf("-- read buff -- %d %q\n", n, string(buf[:n]))
		if err != nil {
			return nil, err
		}
		bufLength += n
		readN, err := request.parse(buf[:bufLength+n])
		if err != nil {
			return nil, err
		}

		// remove parsed part by moving data forward inside the slice
		copy(buf, buf[readN:bufLength])
		bufLength -= readN // update buffer size

	}
	return request, nil

	// data, err := io.ReadAll(reader)
	// if err != nil {
	// 	return nil, fmt.Errorf("unable to io.ReadAll, %w", err)
	// }
	// fmt.Printf("parsing: %s\n", string(data))
	//
	// requestLine, reqString, err := parseRequestLine(string(data))
	// if err != nil {
	// 	return nil, fmt.Errorf("cannot extract http info: %w", err)
	// }
	// fmt.Println("req string", reqString)
	// return &Request{
	// 	RequestLine: *requestLine,
	// }, nil
}
