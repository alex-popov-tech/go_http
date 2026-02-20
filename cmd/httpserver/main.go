package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/alex-popov-tech/go_http/internal/request"
	"github.com/alex-popov-tech/go_http/internal/response"
	"github.com/alex-popov-tech/go_http/internal/server"
)

const port = 42069

func main() {
	server, err := server.Serve(
		port,
		func(w *response.Writer, req *request.Request) {
			switch req.RequestLine.RequestTarget {
			case "/":
				w.SetStatusCode(response.OK)
				w.SetHeader("Content-Type", "text/html")
				w.SetBody([]byte("Your request was an absolute banger."))
			case "/yourproblem":
				w.SetStatusCode(response.BadRequest)
				w.SetHeader("Content-Type", "text/html")
				w.SetBody([]byte("Your request honestly kinda sucked."))
			case "/myproblem":
				w.SetStatusCode(response.InternalServerError)
				w.SetHeader("Content-Type", "text/html")
				w.SetBody([]byte("Okay, you know what? This one is on me."))
			case "/httpbin/html":
				resp, err := http.Get("https://httpbin.org/html")
				if err != nil {
					fmt.Fprint(os.Stderr, err)
					return
				}
				for k, v := range resp.Header {
					w.SetHeader(k, v[0])
				}
				w.SetChunkedBody(resp.Body)
			case "/video":
				video, err := os.OpenFile("./assets/vim.mp4", os.O_RDONLY, os.ModePerm)
				if err != nil {
					w.SetStatusCode(response.InternalServerError)
					w.SetBody([]byte(err.Error()))
					return
				}
				w.SetStatusCode(response.OK)
				w.DeleteHeader("Content-Length")
				w.SetHeader("Content-Type", "video/mp4")
				w.SetBodySource(video)

			default:
				fmt.Printf("Route '%s' not found!\n", req.RequestLine.RequestTarget)
				w.SetStatusCode(response.NotFound)
				w.SetBody([]byte("Route is not found!"))
			}
		},
	)
	if err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
	defer server.Close()
	log.Println("Server started on port", port)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	log.Println("Server gracefully stopped")
}
