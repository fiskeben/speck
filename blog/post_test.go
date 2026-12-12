package blog

import (
	"context"
	"errors"
	"strings"
	"testing"

	api "github.com/fiskeben/microdotblog"
)

var errAPI = errors.New("api failure")

type clientMock struct {
	url     string
	err     error
	calls   int
	replyTo int64
	message string
	opts    int
}

func (c *clientMock) Publish(_ context.Context, content string, opts ...api.PublishOption) (string, error) {
	c.calls++
	c.message = content
	c.opts = len(opts)
	if c.err != nil {
		return "", c.err
	}
	return c.url, nil
}

func (c *clientMock) Reply(ctx context.Context, id int64, text string) error {
	c.replyTo = id
	_, err := c.Publish(ctx, text)
	return err
}

func TestPost(t *testing.T) {
	const want = "https://example.micro.blog/2026/12/10/post.html"
	mock := &clientMock{url: want}

	got, err := Post(t.Context(), mock, "This is the post", "", false)
	if err != nil {
		t.Fatalf("Post() error = %v", err)
	}
	if got != want {
		t.Errorf("Post() = %q, want %q", got, want)
	}
	if mock.message != "This is the post" {
		t.Errorf("posted message = %q", mock.message)
	}
	if mock.opts != 0 {
		t.Errorf("passed %d publish options, want none for the default blog", mock.opts)
	}
}

// The destination itself is checked against a real client in the command
// package's TestPostToBlog; the option is opaque here.
func TestPost_Destination(t *testing.T) {
	mock := &clientMock{}
	if _, err := Post(t.Context(), mock, "hi", "https://other.micro.blog/", false); err != nil {
		t.Fatal(err)
	}
	if mock.opts != 1 {
		t.Errorf("passed %d publish options, want 1", mock.opts)
	}

	preview, err := Post(t.Context(), mock, "hi", "https://other.micro.blog/", true)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(preview, "https://other.micro.blog/") {
		t.Errorf("dry run preview does not name the blog: %q", preview)
	}
}

func TestPost_Error(t *testing.T) {
	_, err := Post(t.Context(), &clientMock{err: errAPI}, "This is the post", "", false)
	if !errors.Is(err, errAPI) {
		t.Fatalf("Post() error = %v, want %v", err, errAPI)
	}
}

func TestReply(t *testing.T) {
	mock := &clientMock{}

	got, err := Reply(t.Context(), mock, 42, "@someone hi", false)
	if err != nil {
		t.Fatalf("Reply() error = %v", err)
	}
	if got != "" {
		t.Errorf("Reply() = %q, want empty", got)
	}
	if mock.replyTo != 42 || mock.message != "@someone hi" {
		t.Errorf("replied %q to %d", mock.message, mock.replyTo)
	}
}

func TestReply_Error(t *testing.T) {
	_, err := Reply(t.Context(), &clientMock{err: errAPI}, 42, "hi", false)
	if !errors.Is(err, errAPI) {
		t.Fatalf("Reply() error = %v, want %v", err, errAPI)
	}
}

func TestDryRun(t *testing.T) {
	mock := &clientMock{}

	post, err := Post(t.Context(), mock, "hello", "", true)
	if err != nil {
		t.Fatal(err)
	}
	reply, err := Reply(t.Context(), mock, 1, "hello", true)
	if err != nil {
		t.Fatal(err)
	}

	if mock.calls != 0 {
		t.Errorf("client called %d times in dry run mode", mock.calls)
	}
	for _, got := range []string{post, reply} {
		if !strings.Contains(got, "Dry run") || !strings.Contains(got, "hello") {
			t.Errorf("unexpected dry run output: %q", got)
		}
	}
}
