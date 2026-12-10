package input

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFileReader_Read(t *testing.T) {
	path := filepath.Join(t.TempDir(), "post.md")
	if err := os.WriteFile(path, []byte("This is a test post\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := NewReader(path, nil).Read()
	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}
	if want := "This is a test post"; got != want {
		t.Errorf("Read() = %q, want %q", got, want)
	}
}

func TestFileReader_Read_MissingFile(t *testing.T) {
	_, err := NewReader(filepath.Join(t.TempDir(), "does-not-exist"), nil).Read()
	if err == nil {
		t.Fatal("expected an error for a missing file")
	}
}

func TestFileReader_Read_Empty(t *testing.T) {
	path := filepath.Join(t.TempDir(), "empty.md")
	if err := os.WriteFile(path, []byte("\n  \n"), 0o600); err != nil {
		t.Fatal(err)
	}

	_, err := NewReader(path, nil).Read()
	if !errors.Is(err, ErrEmptyPost) {
		t.Fatalf("Read() error = %v, want %v", err, ErrEmptyPost)
	}
}

func TestStdinReader_Read(t *testing.T) {
	got, err := NewReader(Stdin, strings.NewReader("piped post\n")).Read()
	if err != nil {
		t.Fatal(err)
	}
	if want := "piped post"; got != want {
		t.Errorf("Read() = %q, want %q", got, want)
	}
}

func TestStdinReader_Read_Empty(t *testing.T) {
	_, err := NewReader(Stdin, strings.NewReader("")).Read()
	if !errors.Is(err, ErrEmptyStdin) {
		t.Fatalf("Read() error = %v, want %v", err, ErrEmptyStdin)
	}
}
