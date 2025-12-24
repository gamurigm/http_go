package main

import (
	"crypto/sha256"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"boot.gm.tcphttp/internal/request"
	"boot.gm.tcphttp/internal/response"
	"boot.gm.tcphttp/internal/router"
	"boot.gm.tcphttp/internal/server"
)

const port = 42069

func main() {
	r := router.NewRouter()

	r.Handle("GET", "/yourproblem", func(w *response.Writer, req *request.Request) {
		body := `<html>
  <head>
    <title>400 Bad Request</title>
  </head>
  <body>
    <h1>Bad Request</h1>
    <p>Your request honestly kinda sucked.</p>
  </body>
</html>`
		_ = w.WriteStatusLine(response.StatusCodeBadRequest)
		h := response.GetDefaultHeaders(len(body))
		h.Set("Content-Type", "text/html")
		_ = w.WriteHeaders(h)
		_, _ = w.WriteBody([]byte(body))
	})

	r.Handle("GET", "/myproblem", func(w *response.Writer, req *request.Request) {
		body := `<html>
  <head>
    <title>500 Internal Server Error</title>
  </head>
  <body>
    <h1>Internal Server Error</h1>
    <p>Okay, you know what? This one is on me.</p>
  </body>
</html>`
		_ = w.WriteStatusLine(response.StatusCodeInternalServerError)
		h := response.GetDefaultHeaders(len(body))
		h.Set("Content-Type", "text/html")
		_ = w.WriteHeaders(h)
		_, _ = w.WriteBody([]byte(body))
	})

	r.Handle("GET", "/", func(w *response.Writer, req *request.Request) {
		body := `<html>
  <head>
    <title>200 OK</title>
  </head>
  <body>
    <h1>Success!</h1>
    <p>Your request was an absolute banger.</p>
  </body>
</html>`
		_ = w.WriteStatusLine(response.StatusCodeSuccess)
		h := response.GetDefaultHeaders(len(body))
		h.Set("Content-Type", "text/html")
		_ = w.WriteHeaders(h)
		_, _ = w.WriteBody([]byte(body))
	})

	r.Handle("GET", "/video", func(w *response.Writer, req *request.Request) {
		videoData, err := os.ReadFile("assets/vim.mp4")
		if err != nil {
			_ = w.WriteStatusLine(response.StatusCodeInternalServerError)
			body := "<html><body><h1>500 Internal Server Error</h1><p>Error reading video file</p></body></html>"
			h := response.GetDefaultHeaders(len(body))
			h.Set("Content-Type", "text/html")
			_ = w.WriteHeaders(h)
			_, _ = w.WriteBody([]byte(body))
			return
		}

		_ = w.WriteStatusLine(response.StatusCodeSuccess)
		h := response.GetDefaultHeaders(len(videoData))
		h.Set("Content-Type", "video/mp4")
		_ = w.WriteHeaders(h)
		_, _ = w.WriteBody(videoData)
	})

	r.Handle("GET", "/httpbin/", func(w *response.Writer, req *request.Request) {
		path := req.RequestLine.RequestTarget
		targetPath := strings.TrimPrefix(path, "/httpbin")
		url := "https://httpbin.org" + targetPath

		resp, err := http.Get(url)
		if err != nil {
			_ = w.WriteStatusLine(response.StatusCodeInternalServerError)
			body := "<html><body><h1>500 Internal Server Error</h1><p>Error fetching from httpbin</p></body></html>"
			h := response.GetDefaultHeaders(len(body))
			h.Set("Content-Type", "text/html")
			_ = w.WriteHeaders(h)
			_, _ = w.WriteBody([]byte(body))
			return
		}
		defer resp.Body.Close()

		_ = w.WriteStatusLine(response.StatusCode(resp.StatusCode))
		h := response.GetDefaultHeaders(0)
		delete(h, "content-length")
		h.Set("Transfer-Encoding", "chunked")
		h.Set("Trailer", "X-Content-SHA256, X-Content-Length")
		if ct := resp.Header.Get("Content-Type"); ct != "" {
			h.Set("Content-Type", ct)
		}
		_ = w.WriteHeaders(h)

		var fullBody []byte
		buf := make([]byte, 1024)
		for {
			n, err := resp.Body.Read(buf)
			if n > 0 {
				fmt.Printf("read %d bytes from httpbin\n", n)
				chunk := make([]byte, n)
				copy(chunk, buf[:n])
				fullBody = append(fullBody, chunk...)
				_, _ = w.WriteChunkedBody(chunk)
			}
			if err != nil {
				break
			}
		}
		_, _ = w.WriteChunkedBodyDone()

		hash := sha256.Sum256(fullBody)
		trailers := response.GetDefaultHeaders(0)
		delete(trailers, "content-length")
		delete(trailers, "connection")
		delete(trailers, "content-type")
		trailers.Set("X-Content-SHA256", fmt.Sprintf("%x", hash))
		trailers.Set("X-Content-Length", fmt.Sprintf("%d", len(fullBody)))
		_ = w.WriteTrailers(trailers)
	})

	s, err := server.Serve(port, r.ServeHTTP)
	if err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
	defer s.Close()
	log.Println("Server started on port", port)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	log.Println("Server gracefully stopped")
}
