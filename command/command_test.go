package command

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	api "github.com/fiskeben/microdotblog"
)

// fakeClient implements the parts of api.APIClient used by speck. Calling
// any other method panics via the nil embedded interface.
type fakeClient struct {
	api.APIClient

	feed      *api.Feed
	followers []api.User
	posted    []string
	followed  []string
}

func (f *fakeClient) GetPosts() (*api.Feed, error) { return f.feed, nil }

func (f *fakeClient) Followers(string) ([]api.User, error) { return f.followers, nil }

func (f *fakeClient) Follow(username string) error {
	f.followed = append(f.followed, username)
	return nil
}

func (f *fakeClient) Post(message string) (*api.Post, error) {
	f.posted = append(f.posted, message)
	return &api.Post{URL: "https://example.com/new"}, nil
}

// run executes speck with args in an isolated environment and returns stdout.
func run(t *testing.T, client *fakeClient, args ...string) (string, error) {
	t.Helper()

	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Chdir(dir)

	var gotToken string
	a := &app{newClient: func(token string) api.APIClient {
		gotToken = token
		return client
	}}

	var out bytes.Buffer
	root := a.rootCommand()
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs(args)
	err := root.Execute()

	if a.client != nil && gotToken != os.Getenv("SPECK_TOKEN") {
		t.Errorf("client created with token %q", gotToken)
	}
	return out.String(), err
}

func feedWith(n int) *api.Feed {
	feed := &api.Feed{}
	for i := range n {
		p := api.Post{ID: int64(i + 1), ContentHTML: "<p>post " + string(rune('a'+i)) + "</p>"}
		p.Author.Name = "Someone"
		feed.Items = append(feed.Items, p)
	}
	return feed
}

func TestTimeline(t *testing.T) {
	t.Setenv("SPECK_TOKEN", "secret")

	tests := []struct {
		name  string
		items int
		args  []string
		want  int
	}{
		{"default limit", 15, nil, 10},
		{"custom limit", 15, []string{"--limit", "3"}, 3},
		{"limit larger than feed", 2, []string{"-l", "50"}, 2},
		{"empty feed", 0, nil, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := run(t, &fakeClient{feed: feedWith(tt.items)}, tt.args...)
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.Count(out, " wrote:"); got != tt.want {
				t.Errorf("printed %d posts, want %d\n%s", got, tt.want, out)
			}
		})
	}
}

func TestMissingToken(t *testing.T) {
	t.Setenv("SPECK_TOKEN", "")

	_, err := run(t, &fakeClient{})
	if err == nil || !strings.Contains(err.Error(), "no token configured") {
		t.Fatalf("error = %v, want missing token error", err)
	}
}

func TestConfigFile(t *testing.T) {
	t.Setenv("SPECK_TOKEN", "")
	t.Setenv("SPECK_USERNAME", "")

	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Chdir(dir)
	if err := os.WriteFile(filepath.Join(dir, ".speck.yml"), []byte("---\nusername: me\ntoken: from-file\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	a := &app{}
	if err := a.loadConfig(); err != nil {
		t.Fatal(err)
	}
	if got := a.config.GetString("token"); got != "from-file" {
		t.Errorf("token = %q, want from-file", got)
	}
	if got, _ := a.username(); got != "me" {
		t.Errorf("username = %q, want me", got)
	}
}

func TestFollowers(t *testing.T) {
	t.Setenv("SPECK_TOKEN", "secret")
	t.Setenv("SPECK_USERNAME", "me")

	client := &fakeClient{followers: []api.User{{Username: "alice", Name: "Alice A"}, {Username: "bob", Name: "Bob B"}}}
	out, err := run(t, client, "followers")
	if err != nil {
		t.Fatal(err)
	}
	if want := "alice Alice A\nbob Bob B\n"; out != want {
		t.Errorf("output = %q, want %q", out, want)
	}
}

func TestFollowRequiresUsername(t *testing.T) {
	t.Setenv("SPECK_TOKEN", "secret")

	if _, err := run(t, &fakeClient{}, "follow"); err == nil {
		t.Fatal("expected an error when no username is given")
	}
}

func TestPostFromFile(t *testing.T) {
	t.Setenv("SPECK_TOKEN", "secret")

	src := filepath.Join(t.TempDir(), "post.md")
	if err := os.WriteFile(src, []byte("Hello micro.blog"), 0o600); err != nil {
		t.Fatal(err)
	}
	saved := filepath.Join(t.TempDir(), "copy.md")

	client := &fakeClient{}
	out, err := run(t, client, "post", "--from-file", src, "--save-as", saved)
	if err != nil {
		t.Fatal(err)
	}

	if len(client.posted) != 1 || client.posted[0] != "Hello micro.blog" {
		t.Errorf("posted = %q", client.posted)
	}
	if strings.TrimSpace(out) != "https://example.com/new" {
		t.Errorf("output = %q", out)
	}
	if data, err := os.ReadFile(saved); err != nil || string(data) != "Hello micro.blog" { //nolint:gosec // G304: path under t.TempDir()
		t.Errorf("saved copy = %q, %v", data, err)
	}
}

func TestPostDryRun(t *testing.T) {
	t.Setenv("SPECK_TOKEN", "secret")

	src := filepath.Join(t.TempDir(), "post.md")
	if err := os.WriteFile(src, []byte("Not yet"), 0o600); err != nil {
		t.Fatal(err)
	}

	client := &fakeClient{}
	out, err := run(t, client, "post", "--dry-run", "-f", src)
	if err != nil {
		t.Fatal(err)
	}
	if len(client.posted) != 0 {
		t.Errorf("posted %q in dry run mode", client.posted)
	}
	if !strings.Contains(out, "Not yet") {
		t.Errorf("dry run output missing post: %q", out)
	}
}

func TestReplyInvalidID(t *testing.T) {
	t.Setenv("SPECK_TOKEN", "secret")

	_, err := run(t, &fakeClient{}, "reply", "abc")
	if err == nil || !strings.Contains(err.Error(), "does not seem to be a number") {
		t.Fatalf("error = %v", err)
	}
}

func TestHTMLToText(t *testing.T) {
	got, err := htmlToText(`<p>Hello <a href="https://example.com">world</a></p><p>Second</p>`)
	if err != nil {
		t.Fatal(err)
	}
	if want := "Hello world\nSecond\n"; got != want {
		t.Errorf("htmlToText() = %q, want %q", got, want)
	}
}

func TestProfileURL(t *testing.T) {
	if got, want := profileURL("some user"), "https://micro.blog/some%20user"; got != want {
		t.Errorf("profileURL() = %q, want %q", got, want)
	}
}
