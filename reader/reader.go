package reader

import (
	"fmt"
	"io"
	"strings"
)

type readCloserCapture struct {
	r   io.Reader
	err error
}

func (c *readCloserCapture) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	if err != nil && err != io.EOF {
		c.err = err
	}
	return n, err
}

func (c *readCloserCapture) Close() error {
	if closer, ok := c.r.(io.Closer); ok {
		return closer.Close()
	}
	return nil
}

// GetLinesChannel reads from the provided io.ReadCloser 8 bytes at a time,
// accumulates bytes into full lines separated by '\n', and sends each
// completed line (without the trailing newline) on the returned channel.
// The reading runs in a goroutine; when EOF is reached the goroutine closes
// the file and the channel.
func GetLinesChannel(f io.ReadCloser) <-chan string {
	ch := make(chan string)
	go func() {
		defer close(ch)
		defer f.Close()

		buf := make([]byte, 8)
		var curLine string
		for {
			n, err := f.Read(buf)
			if n > 0 {
				parts := strings.Split(string(buf[:n]), "\n")
				for i := 0; i < len(parts)-1; i++ {
					curLine += parts[i]
					ch <- curLine
					curLine = ""
				}
				curLine += parts[len(parts)-1]
			}
			if err != nil {
				if err == io.EOF {
					if curLine != "" {
						ch <- curLine
					}
					return
				}
				// For non-EOF errors we just return and close channel.
				return
			}
		}
	}()
	return ch
}

func StreamMessages(r io.Reader, w io.Writer) error {
	rc := &readCloserCapture{r: r}
	for line := range GetLinesChannel(rc) {
		if _, err := fmt.Fprintf(w, "read: %s\n", line); err != nil {
			return err
		}
	}
	if rc.err != nil {
		return rc.err
	}
	return nil
}
