package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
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

		lines := getLinesChannel(conn, 8)
		for line := range lines {
			fmt.Println(line)
		}
	}
}

func getLinesChannel(f io.ReadCloser, bufsize int) <-chan string {
	res := make(chan string)

	lineChunk := ""
	buf := make([]byte, bufsize)
	go func() {
		for {
			read, err := f.Read(buf)
			if errors.Is(err, io.EOF) && read == 0 {
				err = f.Close()
				if err != nil {
					fmt.Fprint(os.Stderr, err)
				}
				res <- lineChunk
				close(res)
				break
			}
			data := buf[0:read]

			lines := bytes.Split(data, []byte("\n"))
			// partial string, just append to acc and read more
			if len(lines) == 1 {
				lineChunk = lineChunk + string(lines[0])
				continue
			}
			// send first line with rest of prev
			res <- lineChunk + string(lines[0])

			// send all complete lines ( except last one, which is not )
			for i := 1; i < len(lines)-1; i++ {
				res <- string(lines[i])
			}

			lineChunk = string(lines[len(lines)-1])
		}
	}()

	return res
}
