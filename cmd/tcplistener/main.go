package main

import (
	"fmt"
	"net"
	"os"

	"boot.gm.tcphttp/internal/request"
)

func main() {
	l, err := net.Listen("tcp", ":42069")
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to listen on :42069: %v\n", err)
		os.Exit(1)
	}
	defer l.Close()

	fmt.Println("listening on :42069")
	for {
		conn, err := l.Accept()
		if err != nil {
			fmt.Fprintf(os.Stderr, "accept error: %v\n", err)
			continue
		}
		fmt.Printf("accepted connection from %s\n", conn.RemoteAddr())

		req, err := request.RequestFromReader(conn)
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to parse request: %v\n", err)
			conn.Close()
			continue
		}

		fmt.Println("Request line:")
		fmt.Printf("- Method: %s\n", req.RequestLine.Method)
		fmt.Printf("- Target: %s\n", req.RequestLine.RequestTarget)
		fmt.Printf("- Version: %s\n", req.RequestLine.HttpVersion)

		fmt.Println("Headers:")
		for k, v := range req.Headers {
			fmt.Printf("- %s: %s\n", k, v)
		}

		if len(req.Body) > 0 {
			fmt.Println("Body:")
			fmt.Println(string(req.Body))
		}

		conn.Close()
		fmt.Printf("connection closed from %s\n", conn.RemoteAddr())
	}
}
