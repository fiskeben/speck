package command

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	api "github.com/fiskeben/microdotblog"

	"github.com/fiskeben/speck/input"
)

// The real client must satisfy speck's interface.
var _ microblog = (*api.Client)(nil)

// fakeClient is an in-memory micro.blog.
type fakeClient struct {
	feed      *api.Feed
	following []api.User
	posted    []string
	followed  []string
	blogs     []api.Destination
	err       error
}

func (f *fakeClient) Destinations(context.Context) ([]api.Destination, error) {
	return f.blogs, f.err
}

func (f *fakeClient) Timeline(context.Context) (*api.Feed, error) { return f.feed, f.err }

func (f *fakeClient) Following(context.Context, string) ([]api.User, error) {
	return f.following, f.err
}

func (f *fakeClient) Follow(_ context.Context, username string) error {
	f.followed = append(f.followed, username)
	return f.err
}

func (f *fakeClient) Unfollow(context.Context, string) error { return f.err }

func (f *fakeClient) Publish(_ context.Context, content string, _ ...api.PublishOption) (string, error) {
	f.posted = append(f.posted, content)
	return "https://example.com/new", f.err
}

func (f *fakeClient) Reply(_ context.Context, _ int64, text string) error {
	f.posted = append(f.posted, text)
	return f.err
}

// setHome makes dir the home directory for the rest of the test.
// os.UserHomeDir reads USERPROFILE on Windows and HOME elsewhere.
func setHome(t *testing.T, dir string) {
	t.Helper()
	t.Setenv("HOME", dir)
	t.Setenv("USERPROFILE", dir)
}

// run executes speck with args in an isolated environment and returns its
// output.
func run(t *testing.T, client microblog, args ...string) (string, error) {
	t.Helper()
	return runIn(t, client, t.TempDir(), "", args...)
}

// runIn executes speck with home as the home and working directory and stdin
// as standard input, and returns its output.
func runIn(t *testing.T, client microblog, home, stdin string, args ...string) (string, error) {
	t.Helper()

	setHome(t, home)
	t.Chdir(home)

	a := &app{newClient: func(string) microblog { return client }}

	var out bytes.Buffer
	root := a.rootCommand()
	root.SetIn(strings.NewReader(stdin))
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs(args)
	err := explain(root.ExecuteContext(t.Context()))
	return out.String(), err
}

func TestClientGetsConfiguredToken(t *testing.T) {
	t.Setenv("SPECK_TOKEN", "from-env")

	var gotToken string
	a := &app{newClient: func(token string) microblog {
		gotToken = token
		return &fakeClient{feed: feedWith(1)}
	}}
	dir := t.TempDir()
	setHome(t, dir)
	t.Chdir(dir)
	root := a.rootCommand()
	root.SetOut(&bytes.Buffer{})
	root.SetArgs(nil)
	if err := root.ExecuteContext(t.Context()); err != nil {
		t.Fatal(err)
	}
	if gotToken != "from-env" {
		t.Errorf("client created with token %q, want from-env", gotToken)
	}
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
	setHome(t, dir)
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

func TestFollowing(t *testing.T) {
	t.Setenv("SPECK_TOKEN", "secret")
	t.Setenv("SPECK_USERNAME", "me")

	client := &fakeClient{following: []api.User{{Username: "alice", Name: "Alice A"}, {Username: "bob", Name: "Bob B"}}}
	out, err := run(t, client, "following")
	if err != nil {
		t.Fatal(err)
	}
	if want := "alice Alice A\nbob Bob B\n"; out != want {
		t.Errorf("output = %q, want %q", out, want)
	}
}

func TestFollowersIsDeprecated(t *testing.T) {
	t.Setenv("SPECK_TOKEN", "secret")
	t.Setenv("SPECK_USERNAME", "me")

	client := &fakeClient{following: []api.User{{Username: "alice", Name: "Alice A"}}}
	out, err := run(t, client, "followers")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "deprecated") || !strings.Contains(out, "alice Alice A") {
		t.Errorf("output = %q, want deprecation notice and the list", out)
	}
}

func TestUnauthorizedHint(t *testing.T) {
	t.Setenv("SPECK_TOKEN", "wrong")

	_, err := run(t, &fakeClient{err: api.ErrUnauthorized})
	if !errors.Is(err, api.ErrUnauthorized) || !strings.Contains(err.Error(), "SPECK_TOKEN") {
		t.Fatalf("error = %v, want unauthorized with a hint", err)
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

func TestReply(t *testing.T) {
	t.Setenv("SPECK_TOKEN", "secret")

	src := filepath.Join(t.TempDir(), "reply.md")
	if err := os.WriteFile(src, []byte("@alice hi"), 0o600); err != nil {
		t.Fatal(err)
	}

	client := &fakeClient{}
	out, err := run(t, client, "reply", "42", "-f", src)
	if err != nil {
		t.Fatal(err)
	}
	if len(client.posted) != 1 || client.posted[0] != "@alice hi" {
		t.Errorf("posted = %q", client.posted)
	}
	if strings.TrimSpace(out) != "Reply published." {
		t.Errorf("output = %q", out)
	}
}

// TestRealClient runs speck with the real microdotblog client against a
// local server to check the requests it sends.
func TestRealClient(t *testing.T) {
	t.Setenv("SPECK_TOKEN", "secret")
	t.Setenv("SPECK_USERNAME", "me")

	var got []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = append(got, r.Method+" "+r.URL.Path)
		if auth := r.Header.Get("Authorization"); auth != "Bearer secret" {
			t.Errorf("Authorization = %q", auth)
		}
		if ua := r.Header.Get("User-Agent"); !strings.HasPrefix(ua, "speck/") {
			t.Errorf("User-Agent = %q", ua)
		}
		switch r.URL.Path {
		case "/posts/all":
			_, _ = w.Write([]byte(`{"items":[{"id":"7","content_html":"<p>hi</p>","author":{"name":"Alice","_microblog":{"username":"alice"}}}]}`))
		case "/users/following/me":
			_, _ = w.Write([]byte(`[{"username":"bob","name":"Bob B"}]`))
		case "/micropub":
			w.Header().Set("Location", "https://me.micro.blog/1.html")
			w.WriteHeader(http.StatusAccepted)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)

	newClient := func(token string) microblog {
		return api.New(token, api.WithBaseURL(srv.URL), api.WithUserAgent("speck/"+resolveVersion()))
	}
	runReal := func(args ...string) string {
		t.Helper()
		dir := t.TempDir()
		setHome(t, dir)
		t.Chdir(dir)
		a := &app{newClient: newClient}
		var out bytes.Buffer
		root := a.rootCommand()
		root.SetOut(&out)
		root.SetArgs(args)
		if err := root.ExecuteContext(t.Context()); err != nil {
			t.Fatalf("speck %v: %v", args, err)
		}
		return out.String()
	}

	if out := runReal(); !strings.Contains(out, "Alice (alice) wrote:\nhi") {
		t.Errorf("timeline output = %q", out)
	}
	if out := runReal("following"); out != "bob Bob B\n" {
		t.Errorf("following output = %q", out)
	}
	src := filepath.Join(t.TempDir(), "post.md")
	if err := os.WriteFile(src, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	if out := runReal("post", "-f", src); strings.TrimSpace(out) != "https://me.micro.blog/1.html" {
		t.Errorf("post output = %q", out)
	}

	want := []string{"GET /posts/all", "GET /users/following/me", "POST /micropub"}
	if strings.Join(got, ", ") != strings.Join(want, ", ") {
		t.Errorf("requests = %q, want %q", got, want)
	}
}

func TestPostFromStdin(t *testing.T) {
	t.Setenv("SPECK_TOKEN", "secret")

	for _, args := range [][]string{{"post"}, {"post", "-f", "-"}} {
		client := &fakeClient{}
		if _, err := runIn(t, client, t.TempDir(), "Hello from a pipe\n", args...); err != nil {
			t.Fatalf("speck %v: %v", args, err)
		}
		if len(client.posted) != 1 || client.posted[0] != "Hello from a pipe" {
			t.Errorf("speck %v posted %q", args, client.posted)
		}
	}
}

func TestPostEmptyStdin(t *testing.T) {
	t.Setenv("SPECK_TOKEN", "secret")

	client := &fakeClient{}
	_, err := runIn(t, client, t.TempDir(), "  \n", "post")
	if !errors.Is(err, input.ErrEmptyStdin) {
		t.Fatalf("error = %v, want %v", err, input.ErrEmptyStdin)
	}
	if len(client.posted) != 0 {
		t.Errorf("posted %q", client.posted)
	}
}

func TestReplyFromStdin(t *testing.T) {
	t.Setenv("SPECK_TOKEN", "secret")

	client := &fakeClient{}
	if _, err := runIn(t, client, t.TempDir(), "@alice piped reply", "reply", "42"); err != nil {
		t.Fatal(err)
	}
	if len(client.posted) != 1 || client.posted[0] != "@alice piped reply" {
		t.Errorf("posted %q", client.posted)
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

func TestBlogs(t *testing.T) {
	t.Setenv("SPECK_TOKEN", "secret")

	client := &fakeClient{blogs: []api.Destination{
		{UID: "https://me.micro.blog/", Name: "me.example.com", Default: true},
		{UID: "https://me-photos.micro.blog/", Name: "me-photos.micro.blog"},
	}}
	out, err := run(t, client, "blogs")
	if err != nil {
		t.Fatal(err)
	}
	want := "https://me.micro.blog/ me.example.com (default)\nhttps://me-photos.micro.blog/ me-photos.micro.blog\n"
	if out != want {
		t.Errorf("output = %q, want %q", out, want)
	}
}

// TestPostToBlog checks which mp-destination the real client sends.
func TestPostToBlog(t *testing.T) {
	t.Setenv("SPECK_TOKEN", "secret")

	tests := []struct {
		name   string
		config string // SPECK_BLOG
		args   []string
		want   string // "" means no mp-destination
	}{
		{"account default", "", nil, ""},
		{"from config", "https://config.micro.blog/", nil, "https://config.micro.blog/"},
		{"from flag", "", []string{"--blog", "https://flag.micro.blog/"}, "https://flag.micro.blog/"},
		{"flag overrides config", "https://config.micro.blog/", []string{"--blog", "https://flag.micro.blog/"}, "https://flag.micro.blog/"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("SPECK_BLOG", tt.config)

			var form url.Values
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Error(err)
				}
				form = r.PostForm
				w.WriteHeader(http.StatusAccepted)
			}))
			t.Cleanup(srv.Close)

			client := api.New("secret", api.WithBaseURL(srv.URL))
			args := append([]string{"post"}, tt.args...)
			if _, err := runIn(t, client, t.TempDir(), "hello", args...); err != nil {
				t.Fatal(err)
			}
			got, sent := form["mp-destination"]
			if tt.want == "" && sent {
				t.Errorf("sent mp-destination %q, want none", got)
			}
			if tt.want != "" && form.Get("mp-destination") != tt.want {
				t.Errorf("mp-destination = %q, want %q", form.Get("mp-destination"), tt.want)
			}
		})
	}
}

func TestExpiredBlogHint(t *testing.T) {
	t.Setenv("SPECK_TOKEN", "secret")

	expired := &api.APIError{
		StatusCode: http.StatusBadRequest,
		Body:       `{"error":"invalid_request","error_description":"Your hosted blog has expired. Please visit Micro.blog on the web to update your subscription."}`,
	}
	_, err := runIn(t, &fakeClient{err: expired}, t.TempDir(), "hello", "post")
	if !errors.As(err, new(*api.APIError)) || !strings.Contains(err.Error(), "speck blogs") {
		t.Fatalf("error = %v, want the API error with a hint about speck blogs", err)
	}

	other := &api.APIError{StatusCode: http.StatusBadRequest, Body: "content is missing"}
	_, err = runIn(t, &fakeClient{err: other}, t.TempDir(), "hello", "post")
	if err == nil || strings.Contains(err.Error(), "speck blogs") {
		t.Fatalf("error = %v, want no hint for other bad requests", err)
	}
}
