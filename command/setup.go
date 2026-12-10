package command

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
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

Create a token at https://micro.blog/account/apps.
When standard input is not a terminal, the username and token are read as
two lines, e.g. printf 'me\nTOKEN\n' | speck setup`,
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
			if _, err := a.newClient(token).Timeline(cmd.Context()); err != nil {
				_, _ = fmt.Fprintln(prompt, "failed")
				if errors.Is(err, api.ErrUnauthorized) {
					// Not wrapped: the generic hint about ~/.speck.yml doesn't apply here.
					return errors.New("micro.blog rejected the token: copy it again from https://micro.blog/account/apps")
				}
				return fmt.Errorf("check token: %w", err)
			}
			_, _ = fmt.Fprintln(prompt, "ok")

			if err := writeConfig(path, username, token); err != nil {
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

func writeConfig(path, username, token string) error {
	data, err := yaml.Marshal(map[string]string{"username": username, "token": token})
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
