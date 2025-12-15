package headers

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHeaders(t *testing.T) {
	// Test: Valid single header
	headers := NewHeaders()
	data := []byte("Host: localhost:42069\r\n\r\n")
	n, done, err := headers.Parse(data)
	assert.NoError(t, err)
	assert.NotNil(t, headers)
	value, ok := headers.Get("Host")
	assert.True(t, ok)
	assert.Equal(t, "localhost:42069", value)
	assert.Equal(t, 25, n)
	assert.True(t, done)

	// Test: multiple headers with same key should return comma sepearted value in return
	headers = NewHeaders()
	n, done, err = headers.Parse([]byte("Host: localhost:42069\r\nHOst:other\r\nHOST:Some other host\r\n\r\n"))
	require.NoError(t, err)
	// assert.True(t, done)
	value, ok = headers.Get("host")
	assert.True(t, ok)
	assert.Equal(t, value, "localhost:42069, other, Some other host")

	// Test: Invalid spacing header
	headers = NewHeaders()
	data = []byte("       Host : localhost:42069       \r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)

	// Test: empty headers
	headers = NewHeaders()
	n, done, err = headers.Parse([]byte("\r\n"))
	require.NoError(t, err)
	assert.Equal(t, 2, n)
	assert.True(t, done)

	// Test: headerName is invalid
	headers = NewHeaders()
	n, done, err = headers.Parse([]byte("H©st: localhost:42069\r\n\r\n"))
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)

}
