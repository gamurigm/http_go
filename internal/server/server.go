package server

import (
	"fmt"
	"net"
	"sync/atomic"

	"boot.gm.tcphttp/internal/request"
	"boot.gm.tcphttp/internal/response"
)

type Handler func(w *response.Writer, req *request.Request)

type Server struct {
	listener net.Listener
	closed   atomic.Bool
	handler  Handler
}

func Serve(port int, handler Handler) (*Server, error) {
	l, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return nil, err
	}

	s := &Server{
		listener: l,
		handler:  handler,
	}

	go s.listen()

	return s, nil
}

func (s *Server) Close() error {
	s.closed.Store(true)
	return s.listener.Close()
}

func (s *Server) listen() {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			if s.closed.Load() {
				return
			}
			fmt.Printf("accept error: %v\n", err)
			continue
		}
		go s.handle(conn)
	}
}

func (s *Server) handle(conn net.Conn) {
	defer conn.Close()

	req, err := request.RequestFromReader(conn)
	if err != nil {
		w := response.NewWriter(conn)
		_ = w.WriteStatusLine(response.StatusCodeBadRequest)
		h := response.GetDefaultHeaders(len(err.Error()))
		_ = w.WriteHeaders(h)
		_, _ = w.WriteBody([]byte(err.Error()))
		return
	}

	w := response.NewWriter(conn)
	s.handler(w, req)
}
