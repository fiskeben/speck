package input

import (
	"errors"
	"os"
	"os/exec"
	"testing"
)

// fakeEditor returns an execCommand replacement that re-runs the test binary
// as TestHelperProcess, which acts as the editor according to mode.
func fakeEditor(t *testing.T, mode string) {
	t.Helper()
	t.Setenv("EDITOR", "fake-editor")
	execCommand = func(command string, args ...string) *exec.Cmd {
		cs := append([]string{"-test.run=TestHelperProcess", "--", command}, args...)
		cmd := exec.Command(os.Args[0], cs...) //nolint:gosec // G204: re-runs the test binary as a fake editor
		cmd.Env = []string{"GO_WANT_HELPER_PROCESS=1", "GO_HELPER_MODE=" + mode}
		return cmd
	}
	t.Cleanup(func() { execCommand = exec.Command })
}

func TestHelperProcess(_ *testing.T) {
	if os.Getenv("GO_WANT_HELPER_PROCESS") != "1" {
		return
	}

	filename := os.Args[len(os.Args)-1]
	data, err := os.ReadFile(filename) //nolint:gosec // G304: temp file passed in by the code under test
	if err != nil {
		os.Exit(3)
	}

	switch os.Getenv("GO_HELPER_MODE") {
	case "fail":
		os.Exit(1)
	case "empty":
		// Leave the file untouched: only the instructions remain.
	default:
		data = append([]byte("this is the result"), data...)
	}

	if err := os.WriteFile(filename, data, 0o600); err != nil { //nolint:gosec // G703: temp file passed in by the code under test
		os.Exit(4)
	}
	os.Exit(0)
}

func TestEditor_Read(t *testing.T) {
	fakeEditor(t, "write")

	got, err := NewReader("", nil).Read()
	if err != nil {
		t.Fatal(err)
	}

	if want := "this is the result"; got != want {
		t.Errorf("Read() = %q, want %q", got, want)
	}
}

func TestEditor_Read_EditorFails(t *testing.T) {
	fakeEditor(t, "fail")

	if _, err := NewReader("", nil).Read(); err == nil {
		t.Fatal("expected an error when the editor exits with a non-zero code")
	}
}

func TestEditor_Read_Empty(t *testing.T) {
	fakeEditor(t, "empty")

	_, err := NewReader("", nil).Read()
	if !errors.Is(err, ErrEmptyPost) {
		t.Fatalf("Read() error = %v, want %v", err, ErrEmptyPost)
	}
}

func TestStripInstructions(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"no separator", "hello", "hello"},
		{"with instructions", "hello" + instructions, "hello"},
		{"only instructions", instructions, ""},
		{"separator at start", separator + "\nrest", ""},
		{"multi-line post", "line one\n\nline two\n" + instructions, "line one\n\nline two"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := stripInstructions(tt.in); got != tt.want {
				t.Errorf("stripInstructions() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestEditorCommand(t *testing.T) {
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "code --wait")

	got, err := editorCommand()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0] != "code" || got[1] != "--wait" {
		t.Errorf("editorCommand() = %q, want [code --wait]", got)
	}
}
