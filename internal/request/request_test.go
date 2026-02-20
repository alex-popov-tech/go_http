package request

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRequestLineParse(t *testing.T) {
	// Test: Good GET Request line
	r, err := RequestFromReader(
		strings.NewReader(
			"GET / HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n",
		),
	)
	require.NoError(t, err)
	require.NotNil(t, r)
	assert.Equal(t, "GET", r.RequestLine.Method)
	assert.Equal(t, "/", r.RequestLine.RequestTarget)
	assert.Equal(t, "1.1", r.RequestLine.HttpVersion)

	// Test: Good GET Request line with path
	r, err = RequestFromReader(
		strings.NewReader(
			"GET /coffee HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n",
		),
	)
	require.NoError(t, err)
	require.NotNil(t, r)
	assert.Equal(t, "GET", r.RequestLine.Method)
	assert.Equal(t, "/coffee", r.RequestLine.RequestTarget)
	assert.Equal(t, "1.1", r.RequestLine.HttpVersion)

	// Test: Good POST Request with path
	r, err = RequestFromReader(
		strings.NewReader(
			"POST /coffee HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n",
		),
	)
	require.NoError(t, err)
	require.NotNil(t, r)
	assert.Equal(t, "POST", r.RequestLine.Method)
	assert.Equal(t, "/coffee", r.RequestLine.RequestTarget)
	assert.Equal(t, "1.1", r.RequestLine.HttpVersion)

	// Test: Invalid number of parts in request line
	_, err = RequestFromReader(
		strings.NewReader(
			"/coffee HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n",
		),
	)
	require.Error(t, err)

	// Test: Invalid method (out of order) Request line
	_, err = RequestFromReader(
		strings.NewReader(
			"/coffee POST HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n",
		),
	)
	require.Error(t, err)

	// Test: Invalid version in Request line
	_, err = RequestFromReader(
		strings.NewReader(
			"OPTIONS /prime/rib TCP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n",
		),
	)
	require.Error(t, err)
}

func TestRequestHeadersParsed(t *testing.T) {
	r, err := RequestFromReader(
		strings.NewReader(
			"GET / HTTP/1.1\r\nHost: localhost:42069\r\nContent-Type: application/json\r\nAccept: */*\r\n\r\n",
		),
	)
	require.NoError(t, err)
	assert.Equal(t, "localhost:42069", r.Headers["host"])
	assert.Equal(t, "application/json", r.Headers["content-type"])
	assert.Equal(t, "*/*", r.Headers["accept"])
}

func TestRequestHeadersCaseInsensitive(t *testing.T) {
	r, err := RequestFromReader(
		strings.NewReader(
			"GET / HTTP/1.1\r\nHOST: localhost:42069\r\nContent-TYPE: application/json\r\n\r\n",
		),
	)
	require.NoError(t, err)
	// All header names should be normalized to lowercase
	assert.Equal(t, "localhost:42069", r.Headers["host"])
	assert.Equal(t, "application/json", r.Headers["content-type"])
}

func TestRequestHeadersDuplicatesCombined(t *testing.T) {
	r, err := RequestFromReader(
		strings.NewReader(
			"GET / HTTP/1.1\r\nHost: localhost\r\nAccept: text/html\r\nAccept: application/json\r\n\r\n",
		),
	)
	require.NoError(t, err)
	assert.Equal(t, "text/html,application/json", r.Headers["accept"])
}

func TestRequestHeadersDuplicatesDifferentCasing(t *testing.T) {
	r, err := RequestFromReader(
		strings.NewReader(
			"GET / HTTP/1.1\r\nHost: localhost\r\nX-Custom: foo\r\nx-custom: bar\r\nX-CUSTOM: baz\r\n\r\n",
		),
	)
	require.NoError(t, err)
	assert.Equal(t, "foo,bar,baz", r.Headers["x-custom"])
}

func TestRequestHeadersWithColonInValue(t *testing.T) {
	r, err := RequestFromReader(
		strings.NewReader(
			"GET / HTTP/1.1\r\nHost: localhost:8080\r\nLocation: http://example.com:3000/path\r\n\r\n",
		),
	)
	require.NoError(t, err)
	assert.Equal(t, "localhost:8080", r.Headers["host"])
	assert.Equal(t, "http://example.com:3000/path", r.Headers["location"])
}

func TestRequestHeadersInvalidFormat(t *testing.T) {
	_, err := RequestFromReader(
		strings.NewReader(
			"GET / HTTP/1.1\r\nInvalidHeader\r\n\r\n",
		),
	)
	require.Error(t, err)
}

func TestRequestHeadersInvalidCharInName(t *testing.T) {
	_, err := RequestFromReader(
		strings.NewReader(
			"GET / HTTP/1.1\r\nHost: localhost\r\nInvalid,Header: value\r\n\r\n",
		),
	)
	require.Error(t, err)
}

func TestRequestBodyStandard(t *testing.T) {
	r, err := RequestFromReader(
		strings.NewReader(
			"POST /submit HTTP/1.1\r\nHost: localhost\r\nContent-Length: 13\r\n\r\nHello, World!",
		),
	)
	require.NoError(t, err)
	assert.Equal(t, "Hello, World!", string(r.Body))
}

func TestRequestBodyEmptyWithZeroContentLength(t *testing.T) {
	r, err := RequestFromReader(
		strings.NewReader(
			"POST /submit HTTP/1.1\r\nHost: localhost\r\nContent-Length: 0\r\n\r\n",
		),
	)
	require.NoError(t, err)
	assert.Empty(t, r.Body)
}

func TestRequestBodyEmptyNoContentLength(t *testing.T) {
	r, err := RequestFromReader(
		strings.NewReader(
			"GET / HTTP/1.1\r\nHost: localhost\r\n\r\n",
		),
	)
	require.NoError(t, err)
	assert.Empty(t, r.Body)
}

func TestRequestBodyShorterThanContentLength(t *testing.T) {
	_, err := RequestFromReader(
		strings.NewReader(
			"POST /submit HTTP/1.1\r\nHost: localhost\r\nContent-Length: 100\r\n\r\nShort body",
		),
	)
	require.Error(t, err)
}

func TestRequestBodyExistsButNoContentLength(t *testing.T) {
	// No Content-Length header, body is ignored (assumed no body)
	r, err := RequestFromReader(
		strings.NewReader(
			"POST /submit HTTP/1.1\r\nHost: localhost\r\n\r\nThis body should be ignored",
		),
	)
	require.NoError(t, err)
	assert.Empty(t, r.Body)
}
