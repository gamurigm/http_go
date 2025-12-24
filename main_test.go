package reader_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"boot.gm.tcphttp/reader"
)

func TestStreamMessagesChunks(t *testing.T) {
	r := strings.NewReader("hello world")
	var out bytes.Buffer

	if err := reader.StreamMessages(r, &out); err != nil {
		t.Fatalf("StreamMessages returned error: %v", err)
	}

	// Expect full-line output: the entire input as a single line
	want := "read: hello world\n"
	if got := out.String(); got != want {
		t.Fatalf("unexpected output\n got: %q\nwant: %q", got, want)
	}
}

func TestStreamMessagesEmpty(t *testing.T) {
	r := strings.NewReader("")
	var out bytes.Buffer

	if err := reader.StreamMessages(r, &out); err != nil {
		t.Fatalf("expected nil error for empty input, got: %v", err)
	}
	if out.Len() != 0 {
		t.Fatalf("expected no output for empty input, got: %q", out.String())
	}
}

type errReader struct{}

func (errReader) Read(p []byte) (int, error) { return 0, fmt.Errorf("boom") }

func TestStreamMessagesErrorPropagation(t *testing.T) {
	var out bytes.Buffer
	err := reader.StreamMessages(errReader{}, &out)
	if err == nil {
		t.Fatalf("expected error from StreamMessages, got nil")
	}
	if err.Error() != "boom" {
		t.Fatalf("unexpected error message: %v", err)
	}
}
