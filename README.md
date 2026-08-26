<p align="center">
  <img src="docs/banner.png" alt="go_http" width="820" />
</p>

<p align="center">
  <img alt="Boot.dev Learn HTTP Protocol course completion certificate" src="https://github.com/user-attachments/assets/19153b03-d38c-43b2-aec7-b8520c3a523f" width="820" />
</p>

# 📡 HTTP Server in Go

> A from-scratch HTTP/1.1 server built directly on raw TCP — request parsing,
> response serialization, routing, **chunked transfer encoding with trailers**,
> and file streaming, all by hand. `net/http` is never used for the server
> itself.

![Go](https://img.shields.io/badge/Go-1.24-00ADD8?logo=go&logoColor=white)
![Protocol](https://img.shields.io/badge/protocol-HTTP%2F1.1%20over%20TCP-1f6feb)
![Encoding](https://img.shields.io/badge/encoding-chunked%20%2B%20trailers-8957e5)
![Concurrency](https://img.shields.io/badge/server-goroutine%20per%20conn-2ea44f)

Built as the [Boot.dev "Learn HTTP Protocol"](https://www.boot.dev/courses/learn-http-protocol-golang)
course — completed end to end, from raw UDP datagrams up through a working
HTTP/1.1 server with routing, proxying, and streaming.

---

## ✨ What it does

- **Parses requests off the wire** — reads a TCP byte stream and cuts the
  request line, header block, and body out of it, CRLF by CRLF, without ever
  over-reading into the next section.
- **Validates headers by the spec** — field names checked against the RFC
  `tchar` set, lowercased (names are case-insensitive), and duplicate names
  folded into a single comma-joined value.
- **Reads bodies strictly** — driven by `Content-Length`: short of it is an
  error, and so is one byte more.
- **Serializes responses by hand** — status line, header block, and body, with a
  `Writer` that supports fixed bodies, streamed `io.ReadCloser` sources, and
  chunked encoding.
- **Chunked transfer with trailers** — streams a body of unknown length, then
  emits `X-Content-SHA256` and `X-Content-Length` trailer fields computed once
  the last byte is out.
- **Serves and proxies** — routes to handlers, streams `assets/vim.mp4` straight
  to the client, and proxies httpbin responses back as chunked.
- **Concurrent, and shuts down cleanly** — a goroutine per accepted connection,
  with graceful shutdown on `SIGINT`/`SIGTERM`.

## 🧩 The request, by hand

Nothing is handed to you — a connection is just a byte stream, and the message
has to be carved out of it:

```
GET /video HTTP/1.1\r\n        ← request line: method · target · version
Host: localhost:42069\r\n      ← headers, one per line, until…
User-Agent: curl/8.4\r\n
Content-Length: 11\r\n
\r\n                            ← …the empty line ends the header block
hello world                     ← body: exactly Content-Length bytes, no more
```

A `linesReader` pulls bytes one at a time and emits a line every time it sees
`\r\n`, which is what keeps the header parser from swallowing the first bytes of
the body. Only then is `Content-Length` consulted and the body read.

Responses go back out the same way. Chunked encoding is the interesting half:
the length is written **per frame** instead of up front, so a body of unknown
size can start flowing immediately.

```
HTTP/1.1 200 OK\r\n
Transfer-Encoding: chunked\r\n
Trailer: X-Content-SHA256, X-Content-Length\r\n
\r\n
40\r\n<64 bytes>\r\n            ← chunk size in hex, the data, then CRLF
40\r\n<64 bytes>\r\n
1a\r\n<26 bytes>\r\n
0\r\n                            ← zero-length chunk = end of body
X-Content-SHA256: 9f86d0…\r\n    ← trailers, computed *after* the last byte
X-Content-Length: 154\r\n
\r\n
```

The trailers are the whole point of the exercise: a SHA-256 of the body can only
be known once the body has been fully sent, and trailer fields are the only
place in HTTP/1.1 you can put it.

## 🏗️ Architecture

```
go_http/
├── cmd/
│   ├── udpsender/        # stdin → UDP datagrams (networking warm-up)
│   ├── tcplistener/      # raw TCP listener, channel-based line reader
│   ├── httplistener/     # parses HTTP requests off a bare TCP connection
│   └── httpserver/       # the real thing — routing, proxying, streaming
└── internal/
    ├── headers/          # tchar validation, lowercasing, duplicate folding
    │   └── headers.go    #   ParseHeaders([]string) → Headers
    ├── request/          # request line + headers + Content-Length body
    │   └── request.go    #   RequestFromReader(io.Reader) → Request
    ├── response/         # status line, headers, body serialization
    │   └── response.go   #   Writer: SetBody / SetBodySource / SetChunkedBody
    └── server/           # TCP accept loop, goroutine per connection
        └── server.go     #   Serve(port, Handler) → *Server
```

## ✅ Progress

| Chapter            | Covers                                              | Status |
|--------------------|-----------------------------------------------------|:------:|
| UDP                | datagrams from stdin (`udpsender`)                  |   ✅   |
| TCP                | accept loop, channel-based line reading             |   ✅   |
| Request parsing    | request line, headers, `Content-Length` body        |   ✅   |
| Headers            | `tchar` validation, case-folding, duplicate joining |   ✅   |
| Response writing   | status line + header + body serialization           |   ✅   |
| Server & handlers  | goroutine per connection, routing, error responses  |   ✅   |
| Chunked encoding   | chunked framing + `X-Content-*` trailers            |   ✅   |
| Streaming & proxy  | `video/mp4` streaming, httpbin proxy                |   ✅   |

**Course completed** 🎉

## 🚀 Run it

Requires Go `1.24`.

```sh
# start the server on :42069
go run ./cmd/httpserver

# run the tests
go test ./...
```

Demo routes:

| Route           | Description                                      |
|-----------------|--------------------------------------------------|
| `/`             | 200 OK with a text response                      |
| `/yourproblem`  | 400 Bad Request                                  |
| `/myproblem`    | 500 Internal Server Error                        |
| `/httpbin/html` | Proxied httpbin response, re-sent as chunked     |
| `/video`        | Streams `assets/vim.mp4` to the client           |

## 📚 Concepts explored

HTTP/1.1 message framing · CRLF line scanning without over-reading · RFC `tchar`
field-name validation · case-insensitive headers & duplicate folding ·
`Content-Length` vs chunked transfer encoding · trailer fields · streaming
responses over `io.ReadCloser` · reverse proxying · goroutine-per-connection TCP
servers · graceful shutdown via OS signals · UDP datagrams.
