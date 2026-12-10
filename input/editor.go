package input

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"unicode/utf8"
)

// MaxPostLength is the maximum number of characters in a post.
const MaxPostLength = 280

const separator = "----------"

const instructions = "\n" + separator + `
Type your post above this line.
The line and everything below it will be discarded before the post is published.
`

// ErrEmptyPost is returned when the user saved an empty post.
var ErrEmptyPost = errors.New("post is empty, nothing will be posted to micro.blog")

// Editor reads user input by opening an editor (as defined by $VISUAL or
// $EDITOR with fallback to vi).
type Editor struct {
	draft string
}

func newEditor(draft string) Reader {
	return &Editor{draft: draft}
}

// Read opens the editor and returns the text the user wrote. The editor is
// reopened until the post is short enough.
func (e *Editor) Read() (string, error) {
	var warning string
	for {
		post, err := e.edit(warning)
		if err != nil {
			return "", err
		}
		if post == "" {
			return "", ErrEmptyPost
		}

		if n := utf8.RuneCountInString(post); n > MaxPostLength {
			e.draft = post
			warning = fmt.Sprintf("The post is too long (%d characters, max %d), please make it shorter.", n, MaxPostLength)
			continue
		}
		return post, nil
	}
}

func (e *Editor) edit(warning string) (string, error) {
	contents := e.draft + instructions
	if warning != "" {
		contents += "\nWarning: " + warning + "\n"
	}

	path, err := writeTemporaryFile(contents)
	if err != nil {
		return "", err
	}
	defer func() { _ = os.Remove(path) }()

	if err := executeEditor(path); err != nil {
		return "", err
	}

	data, err := os.ReadFile(path) //nolint:gosec // G304: temp file created by writeTemporaryFile
	if err != nil {
		return "", fmt.Errorf("read temporary file: %w", err)
	}

	return stripInstructions(string(data)), nil
}

// stripInstructions removes the separator line and everything after it, as
// well as surrounding whitespace.
func stripInstructions(s string) string {
	if i := strings.LastIndex(s, separator); i > -1 {
		s = s[:i]
	}
	return strings.TrimSpace(s)
}

func writeTemporaryFile(data string) (string, error) {
	f, err := os.CreateTemp("", "micro.blog.post.draft.*.md")
	if err != nil {
		return "", fmt.Errorf("create temporary file: %w", err)
	}
	if _, err := f.WriteString(data); err != nil {
		_ = f.Close()
		_ = os.Remove(f.Name())
		return "", fmt.Errorf("write temporary file: %w", err)
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(f.Name())
		return "", fmt.Errorf("close temporary file: %w", err)
	}
	return f.Name(), nil
}

var execCommand = exec.Command

// editorCommand returns the editor to run along with any arguments, e.g.
// "code --wait".
func editorCommand() ([]string, error) {
	for _, env := range []string{"VISUAL", "EDITOR"} {
		if fields := strings.Fields(os.Getenv(env)); len(fields) > 0 {
			return fields, nil
		}
	}
	vi, err := exec.LookPath("vi")
	if err != nil {
		return nil, fmt.Errorf("no editor found: set $EDITOR (%w)", err)
	}
	return []string{vi}, nil
}

func executeEditor(path string) error {
	editor, err := editorCommand()
	if err != nil {
		return err
	}

	args := append(slices.Clone(editor[1:]), path)
	// The user chose this editor via $VISUAL/$EDITOR; running it is the point.
	cmd := execCommand(editor[0], args...) //nolint:gosec // G204: user-configured editor
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("run editor %q: %w", editor[0], err)
	}
	return nil
}
