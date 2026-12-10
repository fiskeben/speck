package input

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFileReader_Read(t *testing.T) {
	const postdata = "This is a test post"

	path := filepath.Join(t.TempDir(), "post.md")
	if err := os.WriteFile(path, []byte(postdata), 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := NewReader(path).Read()
	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}
	if got != postdata {
		t.Errorf("Read() = %q, want %q", got, postdata)
	}
}

func TestFileReader_Read_MissingFile(t *testing.T) {
	_, err := NewReader(filepath.Join(t.TempDir(), "does-not-exist")).Read()
	if err == nil {
		t.Fatal("expected an error for a missing file")
	}
}
