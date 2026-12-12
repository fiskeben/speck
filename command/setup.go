package command

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	api "github.com/fiskeben/microdotblog"
	"github.com/spf13/cobra"
	"go.yaml.in/yaml/v3"
	"golang.org/x/term"
)

func (a *app) setupCommand() *cobra.Command {
	var force bool

	cmd := &cobra.Command{
		Use:   "setup",
		Short: "Save your micro.blog username and token",
		Long: `Asks for your micro.blog username and app token, checks that the token
works and saves both to ~/.speck.yml.

If your account has more than one blog, it also asks which one to post to.
Press Enter to keep posting to the account's default blog.

Create a token at https://micro.blog/account/apps.
When standard input is not a terminal, the username, token and blog number
are read as lines, e.g. printf 'me\nTOKEN\n' | speck setup`,
		Args: cobra.NoArgs,
		// Don't load the existing config: setup must work even if it is broken.
		PersistentPreRunE: func(*cobra.Command, []string) error { return nil },
		RunE: func(cmd *cobra.Command, _ []string) error {
			path, err := configPath()
			if err != nil {
				return err
			}
			if _, err := os.Stat(path); err == nil && !force {
				return fmt.Errorf("%s already exists: use --force to overwrite it", path)
			}

			in := cmd.InOrStdin()
			prompt := cmd.ErrOrStderr()
			lines := bufio.NewReader(in)

			_, _ = fmt.Fprintln(prompt, "Create an app token at https://micro.blog/account/apps if you don't have one.")
			username, err := ask(prompt, lines, "Username: ")
			if err != nil {
				return err
			}
			token, err := askSecret(prompt, in, lines, "Token: ")
			if err != nil {
				return err
			}
			if username == "" || token == "" {
				return errors.New("both username and token are required")
			}

			_, _ = fmt.Fprint(prompt, "Checking the token with micro.blog... ")
			blogs, err := a.newClient(token).Destinations(cmd.Context())
			if err != nil {
				_, _ = fmt.Fprintln(prompt, "failed")
				if errors.Is(err, api.ErrUnauthorized) {
					// Not wrapped: the generic hint about ~/.speck.yml doesn't apply here.
					return errors.New("micro.blog rejected the token: copy it again from https://micro.blog/account/apps")
				}
				return fmt.Errorf("check token: %w", err)
			}
			_, _ = fmt.Fprintln(prompt, "ok")

			blog, err := chooseBlog(prompt, lines, blogs)
			if err != nil {
				return err
			}

			if err := writeConfig(path, username, token, blog); err != nil {
				return err
			}
			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Saved to %s\n", path)
			return nil
		},
	}
	cmd.Flags().BoolVar(&force, "force", false, "overwrite an existing config file")
	return cmd
}

// configPath returns the config file in the home directory: an existing
// ~/.speck.yaml or ~/.speck.yml, or ~/.speck.yml if there is none.
func configPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("find home directory: %w", err)
	}
	for _, name := range []string{".speck.yaml", ".speck.yml"} {
		path := filepath.Join(home, name)
		if _, err := os.Stat(path); err == nil {
			return path, nil
		}
	}
	return filepath.Join(home, ".speck.yml"), nil
}

// chooseBlog asks which blog to post to when the account has more than one.
// It returns the chosen blog's UID, or "" to keep posting to the account's
// default blog. An empty answer or the end of the input keeps the default.
func chooseBlog(prompt io.Writer, lines *bufio.Reader, blogs []api.Destination) (string, error) {
	if len(blogs) < 2 {
		return "", nil
	}
	_, _ = fmt.Fprintln(prompt, "Your account has several blogs:")
	for i, b := range blogs {
		line := fmt.Sprintf("  %d. %s", i+1, b.Name)
		if b.Title != "" {
			line += " (" + b.Title + ")"
		}
		if b.Default {
			line += " [default]"
		}
		_, _ = fmt.Fprintln(prompt, line)
	}
	for {
		answer, err := ask(prompt, lines, "Blog to post to (Enter for the default): ")
		if err != nil {
			return "", err
		}
		if answer == "" {
			return "", nil
		}
		if n, err := strconv.Atoi(answer); err == nil && n >= 1 && n <= len(blogs) {
			return blogs[n-1].UID, nil
		}
		_, _ = fmt.Fprintf(prompt, "Enter a number from 1 to %d.\n", len(blogs))
	}
}

func writeConfig(path, username, token, blog string) error {
	config := map[string]string{"username": username, "token": token}
	if blog != "" {
		config["blog"] = blog
	}
	data, err := yaml.Marshal(config)
	if err != nil {
		return fmt.Errorf("encode config: %w", err)
	}
	// The file holds a secret, so keep it private even when overwriting a
	// file that was readable by others.
	if err := os.WriteFile(path, append([]byte("---\n"), data...), 0o600); err != nil {
		return fmt.Errorf("save config: %w", err)
	}
	if err := os.Chmod(path, 0o600); err != nil {
		return fmt.Errorf("save config: %w", err)
	}
	return nil
}

func ask(prompt io.Writer, lines *bufio.Reader, label string) (string, error) {
	_, _ = fmt.Fprint(prompt, label)
	line, err := lines.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", fmt.Errorf("read %s: %w", strings.TrimSuffix(strings.ToLower(label), ": "), err)
	}
	return strings.TrimSpace(line), nil
}

// askSecret reads a line without echoing it when in is a terminal.
func askSecret(prompt io.Writer, in io.Reader, lines *bufio.Reader, label string) (string, error) {
	f, ok := in.(*os.File)
	if !ok || !term.IsTerminal(int(f.Fd())) {
		return ask(prompt, lines, label)
	}
	_, _ = fmt.Fprint(prompt, label)
	secret, err := term.ReadPassword(int(f.Fd()))
	_, _ = fmt.Fprintln(prompt)
	if err != nil {
		return "", fmt.Errorf("read token: %w", err)
	}
	return strings.TrimSpace(string(secret)), nil
}
