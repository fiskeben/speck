package command

import (
	"fmt"
	"os"
	"strconv"

	"github.com/fiskeben/speck/blog"
	"github.com/fiskeben/speck/input"
	"github.com/spf13/cobra"
)

// composeOptions are the flags shared by commands that write a post.
type composeOptions struct {
	saveAs   string
	fromFile string
}

func (o *composeOptions) addFlags(cmd *cobra.Command) {
	cmd.Flags().StringVarP(&o.saveAs, "save-as", "s", "", "path to file to save the post to")
	cmd.Flags().StringVarP(&o.fromFile, "from-file", "f", "", "path to file to read from instead of opening an editor")
}

// compose reads the post from a file or an editor and optionally saves a
// local copy.
func (o *composeOptions) compose() (string, error) {
	text, err := input.NewReader(o.fromFile).Read()
	if err != nil {
		return "", err
	}

	if o.saveAs != "" {
		if err := os.WriteFile(o.saveAs, []byte(text), 0o600); err != nil {
			return "", fmt.Errorf("save post: %w", err)
		}
	}
	return text, nil
}

func (a *app) postCommand() *cobra.Command {
	var opts composeOptions

	cmd := &cobra.Command{
		Use:   "post",
		Short: "Create a new post",
		Long:  "Write a new post or supply one as a file and post it to Micro.blog",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := a.api()
			if err != nil {
				return err
			}

			text, err := opts.compose()
			if err != nil {
				return err
			}

			result, err := blog.Post(cmd.Context(), client, text, a.dryRun)
			if err != nil {
				return err
			}
			if result == "" {
				result = "Post published."
			}
			_, _ = fmt.Fprintln(cmd.OutOrStdout(), result)
			return nil
		},
	}
	opts.addFlags(cmd)
	return cmd
}

func (a *app) replyCommand() *cobra.Command {
	var opts composeOptions

	cmd := &cobra.Command{
		Use:   "reply <post ID>",
		Short: "Reply to a post",
		Long:  "Post a reply to a given post by supplying the ID of the post to reply to.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			replyTo, err := strconv.ParseInt(args[0], 10, 64)
			if err != nil {
				return fmt.Errorf("the ID %q does not seem to be a number", args[0])
			}

			client, err := a.api()
			if err != nil {
				return err
			}

			text, err := opts.compose()
			if err != nil {
				return err
			}

			result, err := blog.Reply(cmd.Context(), client, replyTo, text, a.dryRun)
			if err != nil {
				return err
			}
			if result == "" {
				result = "Reply published."
			}
			_, _ = fmt.Fprintln(cmd.OutOrStdout(), result)
			return nil
		},
	}
	opts.addFlags(cmd)
	return cmd
}
