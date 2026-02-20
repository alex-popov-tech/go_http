package main

import (
	"fmt"
	"net"
	"os"

	"github.com/alex-popov-tech/go_http/internal/request"
)

func main() {
	listener, err := net.Listen("tcp", ":42069")
	if err != nil {
		panic(err)
	}
	defer listener.Close()

	for {
		conn, err := listener.Accept()
		fmt.Printf("accepted %s\n", conn.RemoteAddr().String())
		if err != nil {
			fmt.Fprint(os.Stderr, err)
			continue
		}

		req, err := request.RequestFromReader(conn)
		if err != nil {
			fmt.Fprint(os.Stderr, err)
			continue
		}
		fmt.Println("Request line:")
		fmt.Println("- Method:", req.RequestLine.Method)
		fmt.Println("- Target:", req.RequestLine.RequestTarget)
		fmt.Println("- Version:", req.RequestLine.HttpVersion)
		fmt.Println("Headers:")
		for name, value := range req.Headers {
			fmt.Printf("- %s: %s\n", name, value)
		}
		fmt.Println("Body:")
		fmt.Println(string(req.Body))
	}
}
