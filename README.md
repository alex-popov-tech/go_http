# go_http

A from-scratch HTTP/1.1 server implementation in Go, built without using `net/http` for the core server logic. The project progresses from raw UDP/TCP networking fundamentals up to a fully functional HTTP server with routing, chunked transfer encoding, and file streaming.

## Course

Built while completing the [Learn HTTP Protocol](https://www.boot.dev/courses/learn-http-protocol-golang) course on [Boot.dev](https://www.boot.dev).

<img alt="Boot.dev Learn HTTP Protocol course completion certificate" src="https://github.com/user-attachments/assets/19153b03-d38c-43b2-aec7-b8520c3a523f" />

## What was built

The entire HTTP/1.1 request/response cycle is implemented from raw TCP connections:

- **Request parsing** - reads raw bytes from a TCP connection and parses the request line, headers, and body according to the HTTP/1.1 spec
- **Response writing** - constructs and writes well-formed HTTP responses including status lines, headers, and body content
- **Server framework** - a TCP server that accepts connections concurrently and routes requests to handlers

## Key concepts covered

- UDP networking (sending datagrams)
- TCP server with goroutine-based concurrency
- HTTP/1.1 request line parsing (method, target, version)
- Header parsing with RFC-compliant field name validation (tchar set)
- Case-insensitive header names with duplicate value combining
- Body reading driven by `Content-Length`
- Response status line and header serialization
- Chunked Transfer-Encoding with trailer fields (`X-Content-SHA256`, `X-Content-Length`)
- Streaming file responses (video serving via `io.ReadCloser`)
- HTTP proxying (forwarding requests to external services)
- Graceful server shutdown via OS signals

## Project structure

```
cmd/
  udpsender/       - UDP client that sends stdin input as datagrams
  tcplistener/     - Raw TCP listener with channel-based line reading
  httplistener/    - HTTP request parser running on a raw TCP connection
  httpserver/      - Full HTTP server with routing and response handling
internal/
  headers/         - HTTP header parsing and validation
  request/         - HTTP request parsing (request line, headers, body)
  response/        - HTTP response writing (static, streaming, chunked)
  server/          - Concurrent TCP server with handler support
```

## Running

Start the HTTP server:

```sh
go run cmd/httpserver/main.go
```

The server listens on port `42069` and exposes a few demo routes:

| Route           | Description                              |
|-----------------|------------------------------------------|
| `/`             | 200 OK with a text response              |
| `/yourproblem`  | 400 Bad Request                          |
| `/myproblem`    | 500 Internal Server Error                |
| `/httpbin/html` | Proxied chunked response from httpbin    |
| `/video`        | Streams `assets/vim.mp4` to the client   |

Run the tests:

```sh
go test ./...
```
