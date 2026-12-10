package input

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

// ErrEmptyStdin is returned when standard input holds no text.
var ErrEmptyStdin = errors.New("nothing to post: standard input is empty")

// FileReader reads user input from a file.
type FileReader struct {
	path string
}

func newFileReader(path string) Reader {
	return FileReader{path: path}
}

func (f FileReader) Read() (string, error) {
	contents, err := os.ReadFile(f.path)
	if err != nil {
		return "", fmt.Errorf("read input file: %w", err)
	}
	post := strings.TrimSpace(string(contents))
	if post == "" {
		return "", fmt.Errorf("%s: %w", f.path, ErrEmptyPost)
	}
	return post, nil
}

// streamReader reads user input from a stream such as standard input.
type streamReader struct {
	r io.Reader
}

func (s streamReader) Read() (string, error) {
	contents, err := io.ReadAll(s.r)
	if err != nil {
		return "", fmt.Errorf("read standard input: %w", err)
	}
	post := strings.TrimSpace(string(contents))
	if post == "" {
		return "", ErrEmptyStdin
	}
	return post, nil
}
