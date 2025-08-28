package request

import (
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type chunkReader struct {
	data            string
	numBytesPerRead int
	pos             int
}

// Read reads up to len(p) or numBytesPerRead bytes from the string per call
// its useful for simulating reading a variable number of bytes per chunk from a network connection
func (cr *chunkReader) Read(p []byte) (n int, err error) {
	if cr.pos >= len(cr.data) {
		fmt.Printf("-- chunk reader exit")
		return 0, io.EOF
	}
	endIndex := min(cr.pos+cr.numBytesPerRead, len(cr.data))
	// endIndex := cr.pos + cr.numBytesPerRead
	// if endIndex > len(cr.data) {
	// 	endIndex = len(cr.data)
	// }
	n = copy(p, cr.data[cr.pos:endIndex])
	// fmt.Printf("*** %#v\n", n)
	// return 0, ErrBadFormatedRequest
	cr.pos += n
	if n > cr.numBytesPerRead {
		n = cr.numBytesPerRead
		cr.pos -= n - cr.numBytesPerRead
	}
	return n, nil
}

func TestRequestLineParse(t *testing.T) {
	assert := assert.New(t)
	// Test: Good GET Request line
	// Test: Good GET Request line
	reader := &chunkReader{
		data:            "GET / HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n",
		numBytesPerRead: 1,
	}
	r, err := RequestFromReader(reader)
	fmt.Printf("request in test %#v\n", r)
	require.NoError(t, err)
	require.NotNil(t, r)
	fmt.Printf("%#v\n", r)
	assert.Equal("GET", r.RequestLine.Method)
	assert.Equal("/", r.RequestLine.RequestTarget)
	assert.Equal("1.1", r.RequestLine.HTTPVersion)

	// Test: Good GET Request line with path
	r, err = RequestFromReader(strings.NewReader("PUT /coffee HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n"))
	require.NoError(t, err)
	require.NotNil(t, r)
	assert.Equal("PUT", r.RequestLine.Method)
	assert.Equal("/coffee", r.RequestLine.RequestTarget)
	assert.Equal("1.1", r.RequestLine.HTTPVersion)
	// assert.Equal("3", r.Headers.Get("HOST"))

	// error
	_, err = RequestFromReader(strings.NewReader("/badFormated HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n"))
	assert.ErrorIs(err, ErrBadFormatedRequest)
}

func TestBodyParse(t *testing.T) {
	// Test: Standard Body
	reader := &chunkReader{
		data: "POST /submit HTTP/1.1\r\n" +
			"Host: localhost:42069\r\n" +
			"Content-Length: 13\r\n" +
			"\r\n" +
			"hello world!\n",
		numBytesPerRead: 3,
	}
	r, err := RequestFromReader(reader)
	fmt.Println("-----", r)
	require.NoError(t, err)
	require.NotNil(t, r)
	assert.Equal(t, "hello world!\n", string(r.Body))

	// Test: Body shorter than reported content length
	// reader = &chunkReader{
	// 	data: "POST /submit HTTP/1.1\r\n" +
	// 		"Host: localhost:42069\r\n" +
	// 		"Content-Length: 20\r\n" +
	// 		"\r\n" +
	// 		"partial content",
	// 	numBytesPerRead: 3,
	// }
	// r, err = RequestFromReader(reader)
	// require.Error(t, err)
	// fmt.Printf("last test body parse request is %#v\n", r)
}
