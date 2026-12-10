package command

import (
	"fmt"

	"github.com/spf13/cobra"
)

func (a *app) followersCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "followers",
		Short: "Get a list of your followers",
		Long:  "Lists your followers as [username] [real name]",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := a.api()
			if err != nil {
				return err
			}
			username, err := a.username()
			if err != nil {
				return err
			}

			followers, err := client.Followers(username)
			if err != nil {
				return fmt.Errorf("get followers: %w", err)
			}

			out := cmd.OutOrStdout()
			for _, f := range followers {
				_, _ = fmt.Fprintf(out, "%s %s\n", f.Username, f.Name)
			}
			return nil
		},
	}
}

func (a *app) followCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "follow <username>",
		Short: "Start following another user",
		Long:  "Start following the specified user",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			client, err := a.api()
			if err != nil {
				return err
			}
			if err := client.Follow(args[0]); err != nil {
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
		RunE: func(_ *cobra.Command, args []string) error {
			client, err := a.api()
			if err != nil {
				return err
			}
			if err := client.Unfollow(args[0]); err != nil {
				return fmt.Errorf("unfollow %s: %w", args[0], err)
			}
			return nil
		},
	}
}
