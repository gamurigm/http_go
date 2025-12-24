package headers

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHeadersParse(t *testing.T) {
	t.Run("Valid single header", func(t *testing.T) {
		headers := NewHeaders()
		data := []byte("Host: localhost:42069\r\n\r\n")
		n, done, err := headers.Parse(data)
		require.NoError(t, err)
		require.NotNil(t, headers)
		assert.Equal(t, "localhost:42069", headers["host"])
		assert.Equal(t, 23, n)
		assert.False(t, done)
	})

	t.Run("Valid single header with extra whitespace", func(t *testing.T) {
		headers := NewHeaders()
		data := []byte("   Host:    localhost:42069    \r\n\r\n")
		n, done, err := headers.Parse(data)
		require.NoError(t, err)
		assert.Equal(t, "localhost:42069", headers["host"])
		assert.Equal(t, 33, n)
		assert.False(t, done)
	})

	t.Run("Valid 2 headers with existing headers", func(t *testing.T) {
		headers := NewHeaders()
		headers["existing"] = "Value"
		data := []byte("Host: localhost:42069\r\nUser-Agent: curl/7.81.0\r\n\r\n")

		// Parse first header
		n, done, err := headers.Parse(data)
		require.NoError(t, err)
		assert.Equal(t, 23, n)
		assert.False(t, done)
		assert.Equal(t, "localhost:42069", headers["host"])

		// Parse second header
		data = data[n:]
		n2, done2, err2 := headers.Parse(data)
		require.NoError(t, err2)
		assert.Equal(t, 25, n2)
		assert.False(t, done2)
		assert.Equal(t, "curl/7.81.0", headers["user-agent"])
		assert.Equal(t, "Value", headers["existing"])
	})

	t.Run("Multiple values for same header", func(t *testing.T) {
		headers := NewHeaders()
		data := []byte("Set-Person: lane-loves-go\r\nSet-Person: prime-loves-zig\r\n\r\n")

		// Parse first header
		n, done, err := headers.Parse(data)
		require.NoError(t, err)
		assert.Equal(t, "lane-loves-go", headers["set-person"])

		// Parse second header
		data = data[n:]
		_, done, err = headers.Parse(data)
		require.NoError(t, err)
		assert.Equal(t, "lane-loves-go, prime-loves-zig", headers["set-person"])
		assert.False(t, done)
	})

	t.Run("Invalid character in header key", func(t *testing.T) {
		headers := NewHeaders()
		data := []byte("H©st: localhost:42069\r\n\r\n")
		_, _, err := headers.Parse(data)
		require.Error(t, err)
	})

	t.Run("Valid done", func(t *testing.T) {
		headers := NewHeaders()
		data := []byte("\r\n")
		n, done, err := headers.Parse(data)
		require.NoError(t, err)
		assert.Equal(t, 2, n)
		assert.True(t, done)
	})

	t.Run("Invalid spacing header", func(t *testing.T) {
		headers := NewHeaders()
		data := []byte("       Host : localhost:42069       \r\n\r\n")
		n, done, err := headers.Parse(data)
		require.Error(t, err)
		assert.Equal(t, 0, n)
		assert.False(t, done)
	})
}
