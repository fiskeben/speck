// Command speck is a command line client for micro.blog.
package main

import (
	"fmt"
	"os"

	"github.com/fiskeben/speck/command"
)

func main() {
	if err := command.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "speck:", err)
		os.Exit(1)
	}
}
