package server

import (
	"fmt"
	"net"
	"os"

	"github.com/alex-popov-tech/go_http/internal/request"
	"github.com/alex-popov-tech/go_http/internal/response"
)

type Server struct {
	listener *net.TCPListener
	handler  Handler
}

type HandlerError struct {
	Status  response.StatusCode
	Message string
}

type Handler func(w *response.Writer, req *request.Request)

// Creates a net.Listener and returns a new Server instance. Starts listening for requests inside a goroutine.
func Serve(port int, handler Handler) (*Server, error) {
	s := Server{handler: handler}
	addr, err := net.ResolveTCPAddr("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return &s, err
	}
	listener, err := net.ListenTCP("tcp", addr)
	if err != nil {
		return &s, err
	}

	s.listener = listener

	go s.listen()

	return &s, nil
}

// Closes the listener and the server
func (s *Server) Close() error {
	return s.listener.Close()
}

// Uses a loop to .Accept new connections as they come in, and handles each one in a new goroutine. I used an atomic.Bool to track whether the server is closed or not so that I can ignore connection errors after the server is closed.
func (s *Server) listen() {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			fmt.Fprintf(os.Stderr, "could not accept connection: %v\n", err)
			continue
		}
		go s.handle(conn)
	}
}

// Handles a single connection by writing the following response and then closing the connection:
func (s *Server) handle(conn net.Conn) {
	req, err := request.RequestFromReader(conn)
	if err != nil {
		fmt.Fprintf(os.Stderr, "could not read request: %v\n", err)
		err := response.WriteStatusLine(conn, response.BadRequest)
		if err != nil {
			fmt.Fprintf(os.Stderr, "could not write status line: %v\n", err)
			return
		}
		err = response.WriteHeaders(conn, response.GetDefaultHeaders(0))
		if err != nil {
			fmt.Fprintf(os.Stderr, "could not write headers: %v\n", err)
			return
		}
		err = conn.Close()
		if err != nil {
			fmt.Fprintf(os.Stderr, "could not close connection: %v\n", err)
		}
		return
	}

	responseWriter := response.NewWriter()
	s.handler(responseWriter, &req)

	if responseWriter.WriteTo(conn) != nil {
		fmt.Fprintf(os.Stderr, "could not write response: %v\n", err)
	}
	err = conn.Close()
	if err != nil {
		fmt.Fprintf(os.Stderr, "could not close connection: %v\n", err)
	}
}
