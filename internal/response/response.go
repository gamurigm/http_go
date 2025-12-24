package response

import (
	"fmt"
	"io"
	"sort"

	"boot.gm.tcphttp/internal/headers"
)

type StatusCode int

const (
	StatusCodeSuccess             StatusCode = 200
	StatusCodeBadRequest          StatusCode = 400
	StatusCodeNotFound            StatusCode = 404
	StatusCodeMethodNotAllowed    StatusCode = 405
	StatusCodeInternalServerError StatusCode = 500
)

type writerState int

const (
	stateInitial writerState = iota
	stateStatusWritten
	stateHeadersWritten
	stateChunkingBody
	stateChunkingDone
	stateBodyWritten
)

type Writer struct {
	w     io.Writer
	state writerState
}

func NewWriter(w io.Writer) *Writer {
	return &Writer{w: w, state: stateInitial}
}

func (w *Writer) WriteStatusLine(statusCode StatusCode) error {
	if w.state != stateInitial {
		return fmt.Errorf("invalid state: status line already written or out of order")
	}

	reasonPhrase := ""
	switch statusCode {
	case StatusCodeSuccess:
		reasonPhrase = "OK"
	case StatusCodeBadRequest:
		reasonPhrase = "Bad Request"
	case StatusCodeNotFound:
		reasonPhrase = "Not Found"
	case StatusCodeMethodNotAllowed:
		reasonPhrase = "Method Not Allowed"
	case StatusCodeInternalServerError:
		reasonPhrase = "Internal Server Error"
	}
	if _, err := fmt.Fprintf(w.w, "HTTP/1.1 %d %s\r\n", statusCode, reasonPhrase); err != nil {
		return err
	}

	w.state = stateStatusWritten
	return nil
}

func (w *Writer) WriteHeaders(h headers.Headers) error {
	if w.state != stateStatusWritten {
		return fmt.Errorf("invalid state: status line must be written before headers")
	}

	// Sort keys for deterministic output
	keys := make([]string, 0, len(h))
	for k := range h {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, k := range keys {
		if _, err := fmt.Fprintf(w.w, "%s: %s\r\n", k, h[k]); err != nil {
			return err
		}
	}

	if _, err := fmt.Fprintf(w.w, "\r\n"); err != nil {
		return err
	}

	w.state = stateHeadersWritten
	return nil
}

func (w *Writer) WriteBody(p []byte) (int, error) {
	if w.state != stateHeadersWritten {
		return 0, fmt.Errorf("invalid state: headers must be written before body")
	}

	n, err := w.w.Write(p)
	if err == nil {
		w.state = stateBodyWritten
	}
	return n, err
}

func (w *Writer) WriteChunkedBody(p []byte) (int, error) {
	if w.state != stateHeadersWritten && w.state != stateChunkingBody {
		return 0, fmt.Errorf("invalid state: headers must be written before chunked body")
	}

	if len(p) == 0 {
		return 0, nil
	}

	// Write chunk size in hex
	if _, err := fmt.Fprintf(w.w, "%x\r\n", len(p)); err != nil {
		return 0, err
	}

	// Write chunk data
	n, err := w.w.Write(p)
	if err != nil {
		return n, err
	}

	// Write CRLF after chunk data
	if _, err := fmt.Fprintf(w.w, "\r\n"); err != nil {
		return n, err
	}

	w.state = stateChunkingBody
	return n, nil
}

func (w *Writer) WriteChunkedBodyDone() (int, error) {
	if w.state != stateHeadersWritten && w.state != stateChunkingBody {
		return 0, fmt.Errorf("invalid state: headers must be written before finishing chunked body")
	}

	n, err := fmt.Fprintf(w.w, "0\r\n")
	if err == nil {
		w.state = stateChunkingDone
	}
	return n, err
}

func (w *Writer) WriteTrailers(h headers.Headers) error {
	if w.state != stateChunkingDone {
		return fmt.Errorf("invalid state: chunked body must be finished before writing trailers")
	}

	// Sort keys for deterministic output
	keys := make([]string, 0, len(h))
	for k := range h {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, k := range keys {
		if _, err := fmt.Fprintf(w.w, "%s: %s\r\n", k, h[k]); err != nil {
			return err
		}
	}

	if _, err := fmt.Fprintf(w.w, "\r\n"); err != nil {
		return err
	}

	w.state = stateBodyWritten
	return nil
}

func GetDefaultHeaders(contentLen int) headers.Headers {
	h := headers.NewHeaders()
	h.Set("Content-Length", fmt.Sprintf("%d", contentLen))
	h.Set("Connection", "close")
	h.Set("Content-Type", "text/plain")
	return h
}
