# speck - a micro.blog CLI

`speck` is a command line tool for managing a micro.blog account.

## Getting started

### Install with `homebrew`

You can install `speck` with
[Homebrew](https://brew.sh)
in two easy steps
(given that you have Homebrew installed):

1. Add my tap: `brew tap fiskeben/homebrew-tap`
1. Install `speck`: `brew install speck`

Don't forget to read the paragraph about configuration below.

### Install with `go install`

With Go 1.26 or newer installed:

```sh
go install github.com/fiskeben/speck@latest
```

Prebuilt binaries for Linux, macOS and Windows are attached to each
[GitHub release](https://github.com/fiskeben/speck/releases).

### Building from source

* `make build` builds the binary and puts it in this folder.
* `make install` installs `speck` into your Go bin folder.
* `make test` runs the tests, `make lint` runs
  [golangci-lint](https://golangci-lint.run) and
  `make vulncheck` runs [govulncheck](https://go.dev/doc/security/vuln/).

Releases are built by [GoReleaser](https://goreleaser.com)
when a `v*` tag is pushed.

### Configuring `speck`

You need a token from micro.blog to use the tool.
[Create a new token here](https://micro.blog/account/apps)
and put it in a file called `.speck.yml`,
along with your username, like this:

```yaml
---
username: your-micro-blog-username
token: your-token
```

Save the file to either your home directory or current working directory.

You can also set (or override) the values with the environment variables
`SPECK_USERNAME` and `SPECK_TOKEN`.

### Shell completion

`speck completion <bash|zsh|fish|powershell>` prints a completion script
for your shell. See `speck completion --help` for how to install it.

## Usage and features

Currently `speck` is fairly limited.
It can retrieve your timeline, create posts and replies,
list your followers, (un)follow users and open timelines in a browser.

### Timeline

Run `speck` without any parameters to get your timeline
(`--limit`/`-l` sets how many posts to show, default 10).
Pipe the output to `less` to better read it.

### Posting

Run `speck post` to create a new post.
This will open your `$EDITOR` (or `vi` if it's not set)
and you can write your post there. When you save and exit the editor
the post will be created on your micro blog.

If what you wrote is longer than 280 characters,
your editor will reopen and you need to make it shorter.
The editor is taken from `$VISUAL` or `$EDITOR` (arguments such as
`code --wait` are supported).

It's also possible to post something you already have on file,
like so: `speck post --from-file <path/to/file>`.
Use `--save-as <path>` to keep a local copy and `--dry-run` to preview
without publishing.

### Replying

`speck reply <post ID>` works like `speck post`. Post IDs are shown in the timeline.

## TODO and upcoming features

These are some of the features I want to add soon:

* [x] Pass a file to `speck post` so that you can write posts independently from posting.
* [x] A `--dry-run` flag.
* [ ] Post display:
  * [x] Parsing/stripping HTML
  * [ ] Limiting output width to avoid super long lines of text
  * [ ] URL to photos.
* [x] Adding help text to the editor (like `git commit`)
* [x] Save the post locally as well as posting it to micro.blog.
* [ ] Multiple accounts.
* [ ] Setup command that writes the `.speck.yml` config.
* [ ] Implement more of the features from the API such as ~(un)following~, reading users' timelines etc.
* [x] Open user's micro.blog profile/timeline in a browser.
* [ ] Don't be an "app" with lots of friendly, formatted output. Output should be possible to pipe to another program.
* [ ] Use `stdin` as source for post text.
* [x] Some sort of CI/CD and ~Homebrew cask for easy installation~.

If you have any requests for new features or just want to give some feedback
create an issue or reach out at [hi@ricco.me](mailto:hi@ricco.me).
You can also [follow me on micro.blog](https://micro.blog/ricco).
