package input

import (
	"fmt"
	"os"
)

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
	return string(contents), nil
}
