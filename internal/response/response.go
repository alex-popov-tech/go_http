package response

import (
	"crypto/sha256"
	"fmt"
	"io"

	"github.com/alex-popov-tech/go_http/internal/headers"
)

type StatusCode int

const (
	OK                  = 200
	BadRequest          = 400
	NotFound            = 404
	InternalServerError = 500
)

type Writer struct {
	statusCode  StatusCode
	headers     headers.Headers
	body        []byte        // for static content
	bodySource  io.ReadCloser // for streaming files
	chunkedBody io.ReadCloser // for chunked context
}

func NewWriter() *Writer {
	return &Writer{
		statusCode: NotFound,
		headers:    GetDefaultHeaders(0),
	}
}

func (w *Writer) SetStatusCode(statusCode int) {
	switch statusCode {
	case 200:
		w.statusCode = OK
	case 400:
		w.statusCode = BadRequest
	case 404:
		w.statusCode = NotFound
	case 500:
		w.statusCode = InternalServerError
	default:
		panic(fmt.Sprintf("unknown status code %d", statusCode))
	}
}

func (w *Writer) SetBody(body []byte) {
	w.headers["Content-Length"] = fmt.Sprintf("%d", len(body))
	w.body = body
}

func (w *Writer) SetBodySource(body io.ReadCloser) {
	w.bodySource = body
}

func (w *Writer) SetChunkedBody(rc io.ReadCloser) {
	w.statusCode = OK
	w.headers["Transfer-Encoding"] = "chunked"
	w.chunkedBody = rc
}

func (w *Writer) SetHeader(key, value string) {
	w.headers[key] = value
}

func (w *Writer) DeleteHeader(key string) {
	delete(w.headers, key)
}

func (w *Writer) WriteTo(target io.Writer) error {
	err := WriteStatusLine(target, w.statusCode)
	if err != nil {
		return err
	}
	err = WriteHeaders(target, w.headers)
	if err != nil {
		return err
	}

	if w.body != nil {
		return WriteBody(target, w.body)
	}

	if w.bodySource != nil {
		return WriteBodySource(target, w.bodySource)
	}

	if w.chunkedBody != nil {
		return WriteChunkedBody(target, w.chunkedBody)
	}

	return nil
}

func WriteStatusLine(w io.Writer, statusCode StatusCode) error {
	// HTTP/1.1 200 OK
	statusText := statusTextFromCode(statusCode)
	_, err := w.Write([]byte("HTTP/1.1 " + statusText + "\r\n"))
	return err
}

func WriteHeaders(w io.Writer, headers headers.Headers) error {
	for name, value := range headers {
		_, err := w.Write([]byte(name + ": " + value + "\r\n"))
		if err != nil {
			return err
		}
	}
	return nil
}

func WriteBody(w io.Writer, body []byte) error {
	_, err := w.Write([]byte("\r\n"))
	if err != nil {
		return err
	}
	_, err = w.Write(body)
	return err
}

func WriteBodySource(target io.Writer, source io.ReadCloser) error {
	_, err := target.Write([]byte("\r\n"))
	if err != nil {
		return err
	}
	buf := make([]byte, 64)
	for {
		n, err := source.Read(buf)
		if err != nil && err != io.EOF {
			return err
		}
		if n == 0 && err == io.EOF {
			return source.Close()
		}
		_, err = target.Write(buf[0:n])
		if err != nil {
			return err
		}
	}
}

func WriteChunkedBody(target io.Writer, source io.ReadCloser) error {
	_, err := target.Write([]byte("\r\n"))
	if err != nil {
		return err
	}

	wholeContent := []byte{}
	buf := make([]byte, 64)
	for {
		n, err := source.Read(buf)
		if err != nil && err != io.EOF {
			return err
		}
		if n == 0 && err == io.EOF {
			_, err = fmt.Fprint(target, "0\r\n")
			if err != nil {
				return err
			}
			err = source.Close()
			if err != nil {
				return err
			}
			break
		}
		data := buf[0:n]
		wholeContent = append(wholeContent, data...)
		_, err = fmt.Fprintf(target, "%x\r\n", n)
		if err != nil {
			return err
		}
		_, err = target.Write(data)
		if err != nil {
			return err
		}
		_, err = target.Write([]byte("\r\n"))
		if err != nil {
			return err
		}
	}

	// write trailers
	hash := sha256.Sum256(wholeContent)
	err = WriteHeaders(target, headers.Headers{
		"X-Content-SHA256": fmt.Sprintf("%x", hash),
		"X-Content-Length": fmt.Sprintf("%d", len(wholeContent)),
	})
	if err != nil {
		return err
	}
	_, err = fmt.Fprint(target, "\r\n")
	return err
}

func statusTextFromCode(statusCode StatusCode) string {
	switch statusCode {
	case OK:
		return "200 OK"
	case BadRequest:
		return "400 Bad Request"
	case InternalServerError:
		return "500 Internal Server Error"
	}
	return ""
}

func GetDefaultHeaders(contentLen int) headers.Headers {
	return headers.Headers{
		"Content-Length": fmt.Sprintf("%d", contentLen),
		"Content-Type":   "text/plain",
		"Connection":     "close",
	}
}
