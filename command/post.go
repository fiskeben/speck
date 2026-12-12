package command

import (
	"fmt"
	"io"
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
	cmd.Flags().StringVarP(&o.fromFile, "from-file", "f", "", `path to file to read from instead of opening an editor ("-" for standard input)`)
}

// compose reads the post and optionally saves a local copy. The source is
// --from-file if given, otherwise piped standard input, otherwise an editor.
func (o *composeOptions) compose(stdin io.Reader) (string, error) {
	source := o.fromFile
	if source == "" && !isTerminal(stdin) {
		source = input.Stdin
	}

	text, err := input.NewReader(source, stdin).Read()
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
	var (
		opts     composeOptions
		blogFlag string
	)

	cmd := &cobra.Command{
		Use:   "post",
		Short: "Create a new post",
		Long: `Write a new post and publish it to micro.blog.

The post is read from --from-file if given, otherwise from standard input
if something is piped in, otherwise from your editor.

The post goes to the blog given with --blog, otherwise to the blog set in
~/.speck.yml, otherwise to your account's default blog. Run "speck blogs"
to see the IDs of your blogs.`,
		Example: `  speck post
  speck post --from-file draft.md
  echo "Hello from the command line" | speck post
  speck post --blog https://other.micro.blog/`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := a.api()
			if err != nil {
				return err
			}

			text, err := opts.compose(cmd.InOrStdin())
			if err != nil {
				return err
			}

			dest := blogFlag
			if dest == "" {
				dest = a.config.GetString("blog")
			}
			result, err := blog.Post(cmd.Context(), client, text, dest, a.dryRun)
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
	cmd.Flags().StringVar(&blogFlag, "blog", "", `ID of the blog to post to, as listed by "speck blogs"`)
	return cmd
}

func (a *app) replyCommand() *cobra.Command {
	var opts composeOptions

	cmd := &cobra.Command{
		Use:   "reply <post ID>",
		Short: "Reply to a post",
		Long: `Post a reply to a given post by supplying the ID of the post to reply to.

Like "speck post", the reply is read from --from-file, piped standard input
or your editor.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			replyTo, err := strconv.ParseInt(args[0], 10, 64)
			if err != nil {
				return fmt.Errorf("the ID %q does not seem to be a number", args[0])
			}

			client, err := a.api()
			if err != nil {
				return err
			}

			text, err := opts.compose(cmd.InOrStdin())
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
