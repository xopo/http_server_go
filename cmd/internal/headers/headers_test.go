package headers

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHeaderParser(t *testing.T) {
	// Test: Valid single header
	fmt.Println("-- start testing1")
	headers := NewHeaders()
	data := []byte("Host: localhost:42069\r\n\r\n")
	n, done, err := headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	h1, found := headers.Get("Host")
	assert.Equal(t, "localhost:42069", h1)
	assert.True(t, found)
	assert.Equal(t, 23, n)
	assert.True(t, done)

	// test multiple headers
	headers = NewHeaders()
	data = []byte("Host: localhost:42069     \r\nBam: bino\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	h1, found = headers.Get("Host")
	assert.Equal(t, "localhost:42069", h1)
	assert.True(t, found)
	h2, found2 := headers.Get("bam")
	assert.Equal(t, "bino", h2)
	assert.True(t, found2)
	assert.True(t, found)
	assert.Equal(t, 39, n)
	assert.True(t, done)

	// test multiple values for same header
	headers = NewHeaders()
	data = []byte("Host: localhost:42069     \r\nBam: bino\r\nBam: bino\r\nBam: bino2\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	h1, found = headers.Get("Host")
	assert.Equal(t, "localhost:42069", h1)
	assert.True(t, found)
	h1, found = headers.Get("bam")
	assert.Equal(t, "bino, bino, bino2", h1)
	assert.True(t, found)
	assert.Equal(t, 62, n)
	assert.True(t, done)

	// Test: Invalid character
	headers = NewHeaders()
	data = []byte("H®ost@: localhost:42069       \r\n\r\n")
	n, done, err = headers.Parse(data)
	fmt.Printf("%#v\n", headers)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)
	assert.ErrorIs(t, err, HeaderInvalidChar)

	// Test: Invalid spacing header
	headers = NewHeaders()
	data = []byte("       Host : localhost:42069       \r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)

	data = []byte(": localhost:42069\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)
	assert.ErrorIs(t, err, HeaderKeyError)
}
