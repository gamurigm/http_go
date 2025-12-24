package request

import (
	"bytes"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode"

	"boot.gm.tcphttp/internal/headers"
)

type state int

const (
	stateInitialized state = iota
	stateParsingHeaders
	stateParsingBody
	stateDone
)

type Request struct {
	RequestLine RequestLine
	Headers     headers.Headers
	Body        []byte
	state       state
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	req := &Request{
		state:   stateInitialized,
		Headers: headers.NewHeaders(),
	}
	buffer := make([]byte, 0, 8)
	readBuf := make([]byte, 8)

	for req.state != stateDone {
		n, err := reader.Read(readBuf)
		if n > 0 {
			buffer = append(buffer, readBuf[:n]...)
			consumed, err := req.parse(buffer)
			if err != nil {
				return nil, err
			}
			buffer = buffer[consumed:]
		}
		if err != nil {
			if err == io.EOF {
				break
			}
			return nil, err
		}
	}

	if req.state != stateDone {
		return nil, fmt.Errorf("incomplete request")
	}

	return req, nil
}

func (r *Request) parse(data []byte) (int, error) {
	totalBytesParsed := 0
	for r.state != stateDone {
		n, err := r.parseSingle(data[totalBytesParsed:])
		if err != nil {
			return 0, err
		}
		if n == 0 {
			break
		}
		totalBytesParsed += n
	}
	return totalBytesParsed, nil
}

func (r *Request) parseSingle(data []byte) (int, error) {
	switch r.state {
	case stateInitialized:
		consumed, rl, err := parseRequestLine(data)
		if err != nil {
			return 0, err
		}
		if consumed > 0 {
			r.RequestLine = rl
			r.state = stateParsingHeaders
			return consumed, nil
		}
		return 0, nil
	case stateParsingHeaders:
		consumed, done, err := r.Headers.Parse(data)
		if err != nil {
			return 0, err
		}
		if consumed > 0 {
			if done {
				contentLengthStr := r.Headers.Get("Content-Length")
				if contentLengthStr == "" {
					r.state = stateDone
				} else {
					r.state = stateParsingBody
				}
			}
			return consumed, nil
		}
		return 0, nil
	case stateParsingBody:
		contentLengthStr := r.Headers.Get("Content-Length")
		contentLength, err := strconv.Atoi(contentLengthStr)
		if err != nil {
			return 0, fmt.Errorf("invalid Content-Length: %s", contentLengthStr)
		}

		r.Body = append(r.Body, data...)
		if len(r.Body) > contentLength {
			return 0, fmt.Errorf("body longer than Content-Length")
		}

		if len(r.Body) == contentLength {
			r.state = stateDone
		}
		return len(data), nil
	case stateDone:
		return 0, nil
	default:
		return 0, fmt.Errorf("unknown state")
	}
}

func parseRequestLine(data []byte) (int, RequestLine, error) {
	idx := bytes.Index(data, []byte("\r\n"))
	if idx == -1 {
		return 0, RequestLine{}, nil
	}

	line := string(data[:idx])
	parts := strings.Split(line, " ")
	if len(parts) != 3 {
		return 0, RequestLine{}, fmt.Errorf("invalid request line: %s", line)
	}

	method := parts[0]
	target := parts[1]
	version := parts[2]

	// Verify method is capital alphabetic characters
	for _, r := range method {
		if !unicode.IsUpper(r) || !unicode.IsLetter(r) {
			return 0, RequestLine{}, fmt.Errorf("invalid method: %s", method)
		}
	}

	// Verify version is HTTP/1.1
	if !strings.HasPrefix(version, "HTTP/") {
		return 0, RequestLine{}, fmt.Errorf("invalid version format: %s", version)
	}
	verParts := strings.Split(version, "/")
	if len(verParts) != 2 || verParts[1] != "1.1" {
		return 0, RequestLine{}, fmt.Errorf("unsupported version: %s", version)
	}

	return idx + 2, RequestLine{
		Method:        method,
		RequestTarget: target,
		HttpVersion:   verParts[1],
	}, nil
}
