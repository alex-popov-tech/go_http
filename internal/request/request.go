package request

import (
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/alex-popov-tech/go_http/internal/headers"
)

type RequestLine struct {
	Method        string
	HttpVersion   string
	RequestTarget string
}

type Request struct {
	RequestLine RequestLine
	Headers     headers.Headers
	Body        []byte
}

var allowedMethods = []string{"GET", "POST"}

func RequestFromReader(reader io.Reader) (Request, error) {
	res := Request{}
	lines := &linesReader{r: reader}

	// parse request line
	line := lines.ReadLine()
	if line.err != nil {
		return res, fmt.Errorf("cannot read request line: %w", line.err)
	}

	requestLine, err := parseRequestLine(line.text)
	if err != nil {
		return res, fmt.Errorf("failed to parse request line: %w", err)
	}
	res.RequestLine = requestLine

	// parse all headers
	rawHeadersLines := []string{}
	for {
		line = lines.ReadLine()
		// if no more headers left
		if errors.Is(line.err, io.EOF) {
			break
		}
		if line.err != nil {
			return res, fmt.Errorf("failed to read headers line: %w", line.err)
		}

		if line.text != "" {
			rawHeadersLines = append(rawHeadersLines, line.text)
			continue
		}

		// empty line - end of headers/separator line
		headers, err := headers.ParseHeaders(rawHeadersLines)
		if err != nil {
			return res, fmt.Errorf("Failed to parse headers: %w", err)
		}
		res.Headers = headers
		break
	}

	// parse body if have
	lengthStr := res.Headers["content-length"]
	// if no header - no reading body
	if !isMoreThanZeroNumber(lengthStr) {
		return res, nil
	}

	expectedLength, _ := strconv.Atoi(lengthStr)
	bytes := make([]byte, expectedLength)
	read, err := reader.Read(bytes)

	// if non-EOF error
	if err != nil && err != io.EOF {
		return res, fmt.Errorf("could not read body: %w", err)
	}

	// if read less than expected till EOF
	if read < expectedLength {
		return res, fmt.Errorf(
			"expected body to have %d bytes, but was read %d till the EOF",
			expectedLength,
			read,
		)
	}

	// if read as expected, and no EOF
	if read, err := reader.Read(bytes); read != 0 || err != io.EOF {
		return res, fmt.Errorf(
			"expected to have %d bytes till EOF, but was more",
			expectedLength,
		)
	}

	// exactly as much as we wanted
	res.Body = bytes

	return res, nil
}

func parseRequestLine(requestLine string) (RequestLine, error) {
	res := RequestLine{}

	requestLineChunks := strings.Fields(requestLine)
	if len(requestLineChunks) != 3 {
		return res, fmt.Errorf(
			"request line should consist of three parts separated by ' ', but was %s",
			requestLine,
		)
	}

	if !slices.Contains(allowedMethods, requestLineChunks[0]) {
		return res, fmt.Errorf(
			"method must be one of [%s], but was '%s'",
			allowedMethods,
			requestLineChunks[0],
		)
	}
	res.Method = requestLineChunks[0]

	res.RequestTarget = requestLineChunks[1]
	r := regexp.MustCompile(`HTTP/\d\.\d`)
	if !r.Match([]byte(requestLineChunks[2])) {
		return res, fmt.Errorf(
			"http protocol must be of format 'HTTP/digit.digit', but was: %s",
			requestLineChunks[2],
		)
	}

	res.HttpVersion = strings.Split(requestLineChunks[2], "/")[1]

	return res, nil
}

func isMoreThanZeroNumber(length string) bool {
	int, err := strconv.Atoi(length)
	return err == nil && int > 0
}

type lineInfo struct {
	text string
	err  error
}

type linesReader struct {
	r   io.Reader
	buf []byte
}

func (lr linesReader) ReadLine() lineInfo {
	CR := byte('\r') // 13
	LF := byte('\n') // 10

	line := []byte{}
	for {
		b := make([]byte, 1)
		read, err := lr.r.Read(b)
		if err != nil && !errors.Is(err, io.EOF) {
			return lineInfo{string(line), err}
		}
		// if the end of the stream
		if errors.Is(err, io.EOF) && read == 0 {
			return lineInfo{string(line), err}
		}

		// if its LF and prev was CR
		if b[0] == LF && len(line) > 0 && line[len(line)-1] == CR {
			return lineInfo{string(line[0 : len(line)-1]), nil}
		}
		line = append(line, b[0])
	}
}

func readLines(r io.Reader, bufsize int) <-chan lineInfo {
	res := make(chan lineInfo)

	lineChunk := ""
	buf := make([]byte, bufsize)
	go func() {
		for {
			read, err := r.Read(buf)
			// if some error happens during reading
			if err != nil && !errors.Is(err, io.EOF) {
				res <- lineInfo{"", err}
			}
			// if the end of the stream
			if errors.Is(err, io.EOF) && read == 0 {
				res <- lineInfo{lineChunk, err}
				close(res)
				break
			}
			data := buf[0:read]

			lines := strings.Split(string(data), "\r\n")
			// partial string, just append to acc and read more
			if len(lines) == 1 {
				lineChunk = lineChunk + string(lines[0])
				continue
			}
			// send first line with rest of prev
			res <- lineInfo{lineChunk + string(lines[0]), nil}

			// send all complete lines ( except last one, which is not )
			for i := 1; i < len(lines)-1; i++ {
				res <- lineInfo{string(lines[i]), nil}
			}

			lineChunk = string(lines[len(lines)-1])
		}
	}()

	return res
}
