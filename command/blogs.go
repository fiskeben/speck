package command

import (
	"fmt"

	"github.com/spf13/cobra"
)

func (a *app) blogsCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "blogs",
		Short: "List the blogs you can post to",
		Long: `List the blogs your account can post to, one per line: the blog's ID
followed by its domain name.

Posts go to the blog marked (default) unless you choose another one with
"speck post --blog <ID>" or by setting blog: <ID> in ~/.speck.yml.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := a.api()
			if err != nil {
				return err
			}
			blogs, err := client.Destinations(cmd.Context())
			if err != nil {
				return fmt.Errorf("list blogs: %w", err)
			}
			for _, b := range blogs {
				line := b.UID + " " + b.Name
				if b.Default {
					line += " (default)"
				}
				_, _ = fmt.Fprintln(cmd.OutOrStdout(), line)
			}
			return nil
		},
	}
}
