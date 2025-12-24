package headers

import (
	"bytes"
	"fmt"
	"strings"
)

type Headers map[string]string

func NewHeaders() Headers {
	return make(Headers)
}

func (h Headers) Parse(data []byte) (n int, done bool, err error) {
	idx := bytes.Index(data, []byte("\r\n"))
	if idx == -1 {
		return 0, false, nil
	}

	// If the line is empty (just CRLF), we're done with headers
	if idx == 0 {
		return 2, true, nil
	}

	line := string(data[:idx])
	colonIdx := strings.Index(line, ":")
	if colonIdx == -1 {
		return 0, false, fmt.Errorf("invalid header line: %s", line)
	}

	key := line[:colonIdx]
	value := line[colonIdx+1:]

	// Check for invalid spacing: no spaces between key and colon
	if strings.HasSuffix(key, " ") {
		return 0, false, fmt.Errorf("invalid header spacing: %s", line)
	}

	trimmedKey := strings.TrimSpace(key)
	if len(trimmedKey) == 0 {
		return 0, false, fmt.Errorf("empty header key")
	}

	// Validate key characters (RFC 9110 token)
	for _, r := range trimmedKey {
		if !isValidTchar(r) {
			return 0, false, fmt.Errorf("invalid character in header key: %c", r)
		}
	}

	trimmedValue := strings.TrimSpace(value)

	// Always lowercase the key for case-insensitivity
	lowerKey := strings.ToLower(trimmedKey)
	if existing, ok := h[lowerKey]; ok {
		h[lowerKey] = existing + ", " + trimmedValue
	} else {
		h[lowerKey] = trimmedValue
	}

	return idx + 2, false, nil
}

func (h Headers) Get(key string) string {
	return h[strings.ToLower(key)]
}

func (h Headers) Set(key, value string) {
	h[strings.ToLower(key)] = value
}

func isValidTchar(r rune) bool {
	if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
		return true
	}
	switch r {
	case '!', '#', '$', '%', '&', '\'', '*', '+', '-', '.', '^', '_', '`', '|', '~':
		return true
	}
	return false
}
