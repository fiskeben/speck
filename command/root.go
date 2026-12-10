// Package command implements the speck command line interface.
package command

import (
	"errors"
	"fmt"
	"os"
	"runtime/debug"

	api "github.com/fiskeben/microdotblog"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// version is set at build time with
// -ldflags "-X github.com/fiskeben/speck/command.version=...".
var version string

// app holds the state shared by all commands.
type app struct {
	config *viper.Viper
	dryRun bool

	// newClient creates the micro.blog API client. Replaced in tests.
	newClient func(token string) api.APIClient
	client    api.APIClient
}

// Execute runs the speck command line interface.
func Execute() error {
	a := &app{newClient: api.NewAPIClient}
	return a.rootCommand().Execute()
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
		a.followersCommand(),
		a.followCommand(),
		a.unfollowCommand(),
		a.openCommand(),
	)

	return root
}

// loadConfig reads .speck.yml from the home directory or the current working
// directory. Values can be overridden with SPECK_USERNAME and SPECK_TOKEN.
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
func (a *app) api() (api.APIClient, error) {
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
