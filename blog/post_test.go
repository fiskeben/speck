package blog

import (
	"errors"
	"strings"
	"testing"

	"github.com/fiskeben/microdotblog"
)

var errAPI = errors.New("api failure")

type clientMock struct {
	url     string
	err     error
	calls   int
	replyTo int64
	message string
}

func (c *clientMock) Post(message string) (*microdotblog.Post, error) {
	c.calls++
	c.message = message
	if c.err != nil {
		return nil, c.err
	}
	return &microdotblog.Post{URL: c.url}, nil
}

func (c *clientMock) Reply(id int64, message string) (*microdotblog.Post, error) {
	c.replyTo = id
	return c.Post(message)
}

func TestPost(t *testing.T) {
	const want = "https://example.micro.blog/2026/12/10/post.html"
	mock := &clientMock{url: want}

	got, err := Post(mock, "This is the post", false)
	if err != nil {
		t.Fatalf("Post() error = %v", err)
	}
	if got != want {
		t.Errorf("Post() = %q, want %q", got, want)
	}
	if mock.message != "This is the post" {
		t.Errorf("posted message = %q", mock.message)
	}
}

func TestPost_Error(t *testing.T) {
	_, err := Post(&clientMock{err: errAPI}, "This is the post", false)
	if !errors.Is(err, errAPI) {
		t.Fatalf("Post() error = %v, want %v", err, errAPI)
	}
}

func TestReply(t *testing.T) {
	const want = "https://example.micro.blog/2026/12/10/reply.html"
	mock := &clientMock{url: want}

	got, err := Reply(mock, 42, "@someone hi", false)
	if err != nil {
		t.Fatalf("Reply() error = %v", err)
	}
	if got != want {
		t.Errorf("Reply() = %q, want %q", got, want)
	}
	if mock.replyTo != 42 {
		t.Errorf("replied to %d, want 42", mock.replyTo)
	}
}

func TestDryRun(t *testing.T) {
	mock := &clientMock{}

	post, err := Post(mock, "hello", true)
	if err != nil {
		t.Fatal(err)
	}
	reply, err := Reply(mock, 1, "hello", true)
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
