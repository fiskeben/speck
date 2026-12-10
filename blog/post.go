// Package blog publishes posts and replies to micro.blog.
package blog

import (
	"fmt"

	"github.com/fiskeben/microdotblog"
)

// Poster defines how to post.
type Poster interface {
	Post(message string) (*microdotblog.Post, error)
}

// Replyer defines how to reply to other messages.
type Replyer interface {
	Reply(id int64, message string) (*microdotblog.Post, error)
}

// Post publishes message to micro.blog and returns the URL of the new post.
// In dry run mode nothing is published and a preview is returned instead.
func Post(client Poster, message string, dryRun bool) (string, error) {
	if dryRun {
		return dryRunPreview(message), nil
	}

	post, err := client.Post(message)
	if err != nil {
		return "", fmt.Errorf("publish post: %w", err)
	}
	return post.URL, nil
}

// Reply posts message as a reply to the post identified by id and returns
// the URL of the reply. In dry run mode nothing is published and a preview is
// returned instead.
func Reply(client Replyer, id int64, message string, dryRun bool) (string, error) {
	if dryRun {
		return dryRunPreview(message), nil
	}

	post, err := client.Reply(id, message)
	if err != nil {
		return "", fmt.Errorf("publish reply to %d: %w", id, err)
	}
	return post.URL, nil
}

func dryRunPreview(post string) string {
	return "Dry run mode - your post will not be published.\n" +
		"Here's what your post would be like:\n\n" +
		post + "\n" +
		"Run again without the --dry-run flag to publish your words."
}
