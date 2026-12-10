// Package input reads the text of a post from the user, either from a file or
// by opening an editor.
package input

// Reader defines how to read input from the user.
type Reader interface {
	Read() (string, error)
}

// NewReader returns the correct Reader implementation based on whether an
// input file was supplied or not.
func NewReader(inputFile string) Reader {
	if inputFile == "" {
		return newEditor("")
	}
	return newFileReader(inputFile)
}
