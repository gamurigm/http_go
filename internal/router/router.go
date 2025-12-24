package router

import (
	"strings"

	"boot.gm.tcphttp/internal/request"
	"boot.gm.tcphttp/internal/response"
	"boot.gm.tcphttp/internal/server"
)

type Router struct {
	routes map[string]map[string]server.Handler
}

func NewRouter() *Router {
	return &Router{
		routes: make(map[string]map[string]server.Handler),
	}
}

func (r *Router) Handle(method, path string, handler server.Handler) {
	if _, ok := r.routes[path]; !ok {
		r.routes[path] = make(map[string]server.Handler)
	}
	r.routes[path][method] = handler
}

func (r *Router) ServeHTTP(w *response.Writer, req *request.Request) {
	path := req.RequestLine.RequestTarget
	method := req.RequestLine.Method

	// Exact match
	if methods, ok := r.routes[path]; ok {
		if handler, ok := methods[method]; ok {
			handler(w, req)
			return
		}
		r.methodNotAllowed(w)
		return
	}

	// Prefix match
	var longestPrefix string
	var bestMethods map[string]server.Handler

	for routePath, methods := range r.routes {
		if routePath == "/" {
			continue
		}
		if strings.HasSuffix(routePath, "/") && strings.HasPrefix(path, routePath) {
			if len(routePath) > len(longestPrefix) {
				longestPrefix = routePath
				bestMethods = methods
			}
		}
	}

	if bestMethods != nil {
		if handler, ok := bestMethods[method]; ok {
			handler(w, req)
			return
		}
		r.methodNotAllowed(w)
		return
	}

	// Not Found
	r.notFound(w)
}

func (r *Router) notFound(w *response.Writer) {
	body := "<html><body><h1>404 Not Found</h1></body></html>"
	_ = w.WriteStatusLine(response.StatusCodeNotFound)
	h := response.GetDefaultHeaders(len(body))
	h.Set("Content-Type", "text/html")
	_ = w.WriteHeaders(h)
	_, _ = w.WriteBody([]byte(body))
}

func (r *Router) methodNotAllowed(w *response.Writer) {
	body := "<html><body><h1>405 Method Not Allowed</h1></body></html>"
	_ = w.WriteStatusLine(response.StatusCodeMethodNotAllowed)
	h := response.GetDefaultHeaders(len(body))
	h.Set("Content-Type", "text/html")
	_ = w.WriteHeaders(h)
	_, _ = w.WriteBody([]byte(body))
}
