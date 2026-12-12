// Package command implements the speck command line interface.
package command

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"runtime/debug"
	"strings"

	api "github.com/fiskeben/microdotblog"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// version is set at build time with
// -ldflags "-X github.com/fiskeben/speck/command.version=...".
var version string

// microblog is the part of the micro.blog API that speck uses.
// *microdotblog.Client implements it.
type microblog interface {
	Timeline(ctx context.Context) (*api.Feed, error)
	Following(ctx context.Context, username string) ([]api.User, error)
	Follow(ctx context.Context, username string) error
	Unfollow(ctx context.Context, username string) error
	Publish(ctx context.Context, content string, opts ...api.PublishOption) (string, error)
	Reply(ctx context.Context, id int64, text string) error
	Destinations(ctx context.Context) ([]api.Destination, error)
}

// app holds the state shared by all commands.
type app struct {
	config *viper.Viper
	dryRun bool

	// newClient creates the micro.blog API client. Replaced in tests.
	newClient func(token string) microblog
	client    microblog
}

func newAPIClient(token string) microblog {
	return api.New(token, api.WithUserAgent("speck/"+resolveVersion()))
}

// Execute runs the speck command line interface. Cancelling ctx aborts
// requests in flight.
func Execute(ctx context.Context) error {
	a := &app{newClient: newAPIClient}
	return explain(a.rootCommand().ExecuteContext(ctx))
}

// explain adds a hint to errors where the fix is not obvious from the
// API's response.
func explain(err error) error {
	switch {
	case errors.Is(err, api.ErrUnauthorized):
		return fmt.Errorf("%w (check the token in ~/.speck.yml or SPECK_TOKEN)", err)
	case isExpiredBlog(err):
		return fmt.Errorf("%w\nIf your account has more than one blog, this may be about another blog than the one you pay for. "+
			"Run \"speck blogs\" to list them, then post with --blog or choose one with \"speck setup --force\"", err)
	case errors.Is(err, context.Canceled):
		return errors.New("interrupted")
	default:
		return err
	}
}

// isExpiredBlog reports whether micro.blog refused a post because the
// hosting for the blog it was sent to has lapsed.
func isExpiredBlog(err error) bool {
	apiErr, ok := errors.AsType[*api.APIError](err)
	return ok && apiErr.StatusCode == http.StatusBadRequest && strings.Contains(apiErr.Body, "expired")
}

func (a *app) rootCommand() *cobra.Command {
	var limit int

	root := &cobra.Command{
		Use:     "speck",
		Short:   "A micro.blog command line client",
		Long:    "speck is a command line tool for managing a micro.blog account.\nRun it without a command to show your timeline.",
		Args:    cobra.NoArgs,
		Version: resolveVersion(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			return a.timeline(cmd, limit)
		},
		PersistentPreRunE: func(*cobra.Command, []string) error {
			return a.loadConfig()
		},
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	root.PersistentFlags().BoolVar(&a.dryRun, "dry-run", false, "show what would be posted without publishing anything")
	root.Flags().IntVarP(&limit, "limit", "l", 10, "limit the number of items to list")

	root.AddCommand(
		a.postCommand(),
		a.replyCommand(),
		a.followingCommand(),
		a.followersCommand(),
		a.followCommand(),
		a.unfollowCommand(),
		a.openCommand(),
		a.blogsCommand(),
		a.setupCommand(),
	)

	return root
}

// loadConfig reads .speck.yml from the home directory or the current working
// directory. Values can be overridden with SPECK_USERNAME, SPECK_TOKEN and
// SPECK_BLOG.
func (a *app) loadConfig() error {
	if a.config != nil {
		return nil
	}

	v := viper.New()
	v.SetConfigName(".speck")
	if home, err := os.UserHomeDir(); err == nil {
		v.AddConfigPath(home)
	}
	v.AddConfigPath(".")
	v.SetEnvPrefix("speck")
	v.AutomaticEnv()

	if err := v.ReadInConfig(); err != nil {
		if _, notFound := errors.AsType[viper.ConfigFileNotFoundError](err); !notFound {
			return fmt.Errorf("read config: %w", err)
		}
	}

	a.config = v
	return nil
}

func (a *app) username() (string, error) {
	username := a.config.GetString("username")
	if username == "" {
		return "", errors.New("no username configured: add it to ~/.speck.yml or set SPECK_USERNAME")
	}
	return username, nil
}

// api returns a client for the micro.blog API, creating it on first use.
func (a *app) api() (microblog, error) {
	if a.client != nil {
		return a.client, nil
	}
	token := a.config.GetString("token")
	if token == "" {
		return nil, errors.New("no token configured: create one at https://micro.blog/account/apps and add it to ~/.speck.yml or set SPECK_TOKEN")
	}
	a.client = a.newClient(token)
	return a.client, nil
}

func resolveVersion() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}
