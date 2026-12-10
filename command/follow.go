package command

import (
	"fmt"

	"github.com/spf13/cobra"
)

func (a *app) followingCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "following",
		Short: "List the users you follow",
		Long:  "Lists the users you follow as [username] [real name]",
		Args:  cobra.NoArgs,
		RunE:  a.listFollowing,
	}
}

// followersCommand is the old name of the following command. It always
// listed the users you follow, not your followers: micro.blog doesn't expose
// follower lists.
func (a *app) followersCommand() *cobra.Command {
	return &cobra.Command{
		Use:        "followers",
		Short:      "List the users you follow",
		Args:       cobra.NoArgs,
		Deprecated: `use "speck following" instead. This command lists the users you follow, not your followers.`,
		RunE:       a.listFollowing,
	}
}

func (a *app) listFollowing(cmd *cobra.Command, _ []string) error {
	client, err := a.api()
	if err != nil {
		return err
	}
	username, err := a.username()
	if err != nil {
		return err
	}

	users, err := client.Following(cmd.Context(), username)
	if err != nil {
		return fmt.Errorf("get the users you follow: %w", err)
	}

	out := cmd.OutOrStdout()
	for _, u := range users {
		_, _ = fmt.Fprintf(out, "%s %s\n", u.Username, u.Name)
	}
	return nil
}

func (a *app) followCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "follow <username>",
		Short: "Start following another user",
		Long:  "Start following the specified user",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := a.api()
			if err != nil {
				return err
			}
			if err := client.Follow(cmd.Context(), args[0]); err != nil {
				return fmt.Errorf("follow %s: %w", args[0], err)
			}
			return nil
		},
	}
}

func (a *app) unfollowCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "unfollow <username>",
		Short: "Stop following a user",
		Long:  "Stop following the specified user",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := a.api()
			if err != nil {
				return err
			}
			if err := client.Unfollow(cmd.Context(), args[0]); err != nil {
				return fmt.Errorf("unfollow %s: %w", args[0], err)
			}
			return nil
		},
	}
}
