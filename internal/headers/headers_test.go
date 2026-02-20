package headers

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseHeadersValid(t *testing.T) {
	result, err := ParseHeaders([]string{"Host: localhost:42069"})
	require.NoError(t, err)
	assert.Equal(t, "localhost:42069", result["host"])
}

func TestParseHeadersMultiple(t *testing.T) {
	result, err := ParseHeaders([]string{
		"Host: localhost:42069",
		"Content-Type: application/json",
		"Accept: */*",
	})
	require.NoError(t, err)
	assert.Equal(t, "localhost:42069", result["host"])
	assert.Equal(t, "application/json", result["content-type"])
	assert.Equal(t, "*/*", result["accept"])
}

func TestParseHeadersEmptyValue(t *testing.T) {
	result, err := ParseHeaders([]string{"X-Empty:"})
	require.NoError(t, err)
	assert.Equal(t, "", result["x-empty"])
}

func TestParseHeadersColonInValue(t *testing.T) {
	result, err := ParseHeaders([]string{"Location: http://example.com:8080/path"})
	require.NoError(t, err)
	assert.Equal(t, "http://example.com:8080/path", result["location"])
}

func TestParseHeadersWhitespaceAroundValue(t *testing.T) {
	result, err := ParseHeaders([]string{"Host:    localhost:42069   "})
	require.NoError(t, err)
	assert.Equal(t, "localhost:42069", result["host"])
}

func TestParseHeadersEmptyInput(t *testing.T) {
	result, err := ParseHeaders([]string{})
	require.NoError(t, err)
	assert.Empty(t, result)
}

func TestParseHeadersInvalidNoColon(t *testing.T) {
	_, err := ParseHeaders([]string{"InvalidHeader"})
	require.Error(t, err)
}

func TestParseHeadersInvalidEmptyKey(t *testing.T) {
	_, err := ParseHeaders([]string{": value"})
	require.Error(t, err)
}

func TestParseHeadersInvalidSpaceBeforeColon(t *testing.T) {
	_, err := ParseHeaders([]string{"Host : localhost"})
	require.Error(t, err)
}

func TestParseHeadersInvalidLeadingSpace(t *testing.T) {
	_, err := ParseHeaders([]string{"   Host: localhost"})
	require.Error(t, err)
}

func TestParseHeadersCaseInsensitive(t *testing.T) {
	result, err := ParseHeaders([]string{
		"Content-Type: application/json",
	})
	require.NoError(t, err)
	// Field names are normalized to lowercase
	assert.Equal(t, "application/json", result["content-type"])
	// Original casing should not be a valid key
	_, exists := result["Content-Type"]
	assert.False(t, exists)
}

func TestParseHeadersDuplicatesCombined(t *testing.T) {
	result, err := ParseHeaders([]string{
		"Cache-Control: no-cache",
		"Cache-Control: no-store",
	})
	require.NoError(t, err)
	assert.Equal(t, "no-cache,no-store", result["cache-control"])
}

func TestParseHeadersDuplicatesDifferentCasing(t *testing.T) {
	result, err := ParseHeaders([]string{
		"foo: bar",
		"Foo: baz",
		"FOO: qux",
	})
	require.NoError(t, err)
	// All variations should be combined under lowercase key
	assert.Equal(t, "bar,baz,qux", result["foo"])
}

func TestParseHeadersDuplicatesMultipleFields(t *testing.T) {
	result, err := ParseHeaders([]string{
		"Accept: text/html",
		"Accept-Language: en-US",
		"Accept: application/json",
		"Accept-Language: fr",
	})
	require.NoError(t, err)
	assert.Equal(t, "text/html,application/json", result["accept"])
	assert.Equal(t, "en-US,fr", result["accept-language"])
}

func TestParseHeadersValidSpecialCharactersInName(t *testing.T) {
	// All valid tchar characters: ! # $ % & ' * + - . ^ _ ` | ~
	result, err := ParseHeaders([]string{
		"X-Custom!#$%&'*+.^`|~-Header: special",
	})
	require.NoError(t, err)
	assert.Equal(t, "special", result["x-custom!#$%&'*+.^`|~-header"])
}

func TestParseHeadersInvalidSpecialCharactersInName(t *testing.T) {
	invalidNames := []string{
		"X-Header,Name: value",  // comma
		"X-Header;Name: value",  // semicolon
		"X-Header(Name: value",  // parenthesis
		"X-Header)Name: value",  // parenthesis
		"X-Header<Name: value",  // angle bracket
		"X-Header>Name: value",  // angle bracket
		"X-Header@Name: value",  // at sign
		"X-Header[Name: value",  // bracket
		"X-Header]Name: value",  // bracket
		"X-Header{Name: value",  // brace
		"X-Header}Name: value",  // brace
		"X-Header\\Name: value", // backslash
		"X-Header\"Name: value", // quote
	}
	for _, header := range invalidNames {
		_, err := ParseHeaders([]string{header})
		require.Error(t, err, "expected error for header: %s", header)
	}
}
