package headers

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHeadersParsing(t *testing.T) {
	// Test: Valid single header
	headers := NewHeaders()
	data := []byte("Host: localhost:42069\r\n\r\n")
	n, done, err := headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	assert.Equal(t, "localhost:42069", headers["host"])
	assert.Equal(t, 23, n)
	assert.False(t, done)

	// Test: Invalid spacing header
	headers = NewHeaders()
	data = []byte("       Host : localhost:42069       \r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)

	// Test: Valid 2 headers with existing whitespace and done
	headers = NewHeaders()
	data = []byte(" Content-Type:   application/json  \r\n   Host: localhost:42069  \r\n\r\n")
	n1, done1, err1 := headers.Parse(data)
	n2, done2, err2 := headers.Parse(data[n1:])
	n3, done3, err3 := headers.Parse(data[n1+n2:])
	require.NoError(t, err1)
	require.NoError(t, err2)
	require.NoError(t, err3)
	require.NotNil(t, headers)
	assert.Equal(t, "localhost:42069", headers["host"])
	assert.Equal(t, "application/json", headers["content-type"])
	assert.Equal(t, len(data)-2, n1+n2)
	assert.Equal(t, 0, n3)
	assert.False(t, done1)
	assert.False(t, done2)
	assert.True(t, done3)

	// Test: Missing header field name
	headers = NewHeaders()
	data = []byte("       : localhost:42069       \r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)

	// Test: Invalid header field name
	headers = NewHeaders()
	data = []byte("H©st: localhost:42069\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)

	// Test: Multi-value header
	headers = NewHeaders()
	headers["accept"] = "application/json"
	data = []byte("Accept: text/html\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	assert.Equal(t, "application/json, text/html", headers["accept"])
	assert.Equal(t, len(data)-2, n)
	assert.False(t, done)
}
