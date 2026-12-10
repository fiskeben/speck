// Package input reads the text of a post from the user: from a file, from
// standard input or by opening an editor.
package input

import "io"

// Stdin is the --from-file value that means "read from standard input".
const Stdin = "-"

// Reader defines how to read input from the user.
type Reader interface {
	Read() (string, error)
}

// NewReader returns the Reader for source: an editor when source is empty,
// stdin when it is [Stdin], and the named file otherwise.
func NewReader(source string, stdin io.Reader) Reader {
	switch source {
	case "":
		return newEditor("")
	case Stdin:
		return streamReader{r: stdin}
	default:
		return newFileReader(source)
	}
}
