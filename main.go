// Command speck is a command line client for micro.blog.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	"github.com/fiskeben/speck/command"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	err := command.Execute(ctx)
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, "speck:", err)
		os.Exit(1)
	}
}
