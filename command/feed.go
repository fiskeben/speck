package command

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"
)

const defaultWidth = 80

func (a *app) timeline(cmd *cobra.Command, limit int) error {
	client, err := a.api()
	if err != nil {
		return err
	}

	feed, err := client.Timeline(cmd.Context())
	if err != nil {
		return fmt.Errorf("get timeline: %w", err)
	}

	items := feed.Items
	if limit >= 0 && limit < len(items) {
		items = items[:limit]
	}

	out := cmd.OutOrStdout()
	line := strings.Repeat("-", terminalWidth())

	for i, item := range items {
		content, err := htmlToText(item.ContentHTML)
		if err != nil {
			return fmt.Errorf("parse post %d: %w", item.ID, err)
		}
		if i > 0 {
			_, _ = fmt.Fprintf(out, "\n%s\n", line)
		}
		_, _ = fmt.Fprintf(out, "%s (%s) wrote:\n%s\nPosted at: %s\nURL: %s\nID: %d\n",
			item.Author.Name,
			item.Author.MicroblogProperties.Username,
			content,
			item.DatePublished,
			item.URL,
			item.ID)
	}
	return nil
}

func terminalWidth() int {
	width, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil || width <= 0 {
		return defaultWidth
	}
	return width
}

// isTerminal reports whether r is an interactive terminal. Readers that are
// not files, such as buffers in tests, count as piped input.
func isTerminal(r io.Reader) bool {
	f, ok := r.(*os.File)
	return ok && term.IsTerminal(int(f.Fd()))
}
