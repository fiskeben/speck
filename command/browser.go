package command

import (
	"fmt"
	"net/url"
	"os/exec"
	"runtime"

	"github.com/spf13/cobra"
)

func (a *app) openCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "open [username]",
		Short: "Open a timeline in a browser",
		Long: `Opens a browser and loads the specified user's timeline.
If the user is not specified, it will open your own timeline.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			var username string
			if len(args) == 1 {
				username = args[0]
			} else {
				var err error
				if username, err = a.username(); err != nil {
					return err
				}
			}

			if err := openBrowser(profileURL(username)); err != nil {
				return fmt.Errorf("open browser: %w", err)
			}
			return nil
		},
	}
}

func profileURL(username string) string {
	return "https://micro.blog/" + url.PathEscape(username)
}

func openBrowser(url string) error {
	switch runtime.GOOS {
	case "linux", "freebsd", "openbsd", "netbsd":
		return exec.Command("xdg-open", url).Start()
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	case "darwin":
		return exec.Command("open", url).Start()
	default:
		return fmt.Errorf("unsupported platform %q", runtime.GOOS)
	}
}
