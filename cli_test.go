package reader_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCLIReadsMessagesIn8ByteChunks(t *testing.T) {
	// Build the binary in repo root
	repo := "/home/i/http_go"
	bin := filepath.Join(repo, "testbin")
	cmd := exec.Command("go", "build", "-o", bin, "./cmd/tcplistener")
	cmd.Dir = repo
	cmd.Env = os.Environ()
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build failed: %v\n%s", err, string(out))
	}

	// Start the server binary and capture its stdout to a file
	outPath := filepath.Join(repo, "server_out.txt")
	outFile, err := os.Create(outPath)
	if err != nil {
		t.Fatalf("failed to create output file: %v", err)
	}
	defer outFile.Close()

	serverCmd := exec.Command(bin)
	serverCmd.Dir = repo
	serverCmd.Stdout = outFile
	serverCmd.Stderr = outFile
	if err := serverCmd.Start(); err != nil {
		t.Fatalf("failed to start server: %v", err)
	}
	// Ensure server is killed at the end of the test
	defer func() {
		_ = serverCmd.Process.Kill()
		_ = serverCmd.Wait()
	}()

	// Give server a moment to start listening
	// (in tests this is acceptable; in production you'd use a readiness probe)
	time.Sleep(100 * time.Millisecond)

	// Connect to the server and send a valid HTTP request
	connCmd := exec.Command("python3", "-c", "import socket; s=socket.socket(); s.connect(('127.0.0.1',42069)); s.sendall(b'GET /prime/agen HTTP/1.1\\r\\nHost: localhost\\r\\n\\r\\n'); s.close()")
	connCmd.Dir = repo
	if out, err := connCmd.CombinedOutput(); err != nil {
		t.Fatalf("failed to send data to server: %v\n%s", err, string(out))
	}

	// Give server time to process the connection
	time.Sleep(100 * time.Millisecond)

	// Stop the server so the file is flushed
	if err := serverCmd.Process.Signal(os.Interrupt); err != nil {
		// If interrupt isn't supported, fall back to kill
		_ = serverCmd.Process.Kill()
	}
	_ = serverCmd.Wait()

	want := "Request line:\n- Method: GET\n- Target: /prime/agen\n- Version: 1.1\nHeaders:\n- host: localhost"

	// Read server output
	outFile.Sync()
	outBytes, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("failed to read server output: %v", err)
	}
	got := string(outBytes)
	// Filter out control lines produced by the server (listening/accepted/closed)
	var filteredLines []string
	for _, l := range strings.Split(got, "\n") {
		if strings.HasPrefix(l, "listening on") || strings.HasPrefix(l, "accepted connection from") || strings.HasPrefix(l, "connection closed from") || l == "" {
			continue
		}
		filteredLines = append(filteredLines, l)
	}
	filtered := strings.Join(filteredLines, "\n")
	if filtered != want {
		t.Fatalf("unexpected output\n got: %q\nwant: %q", filtered, want)
	}
}
