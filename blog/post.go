// Package blog publishes posts and replies to micro.blog.
package blog

import (
	"context"
	"fmt"

	api "github.com/fiskeben/microdotblog"
)

// Poster defines how to post.
type Poster interface {
	Publish(ctx context.Context, content string, opts ...api.PublishOption) (string, error)
}

// Replyer defines how to reply to other messages.
type Replyer interface {
	Reply(ctx context.Context, id int64, text string) error
}

// Post publishes message to micro.blog and returns the URL of the new post,
// or an empty string if the server did not report one. The post goes to
// the blog with the UID dest, or to the account's default blog if dest is
// empty. In dry run mode nothing is published and a preview is returned
// instead.
func Post(ctx context.Context, client Poster, message, dest string, dryRun bool) (string, error) {
	if dryRun {
		return dryRunPreview(message, dest), nil
	}

	var opts []api.PublishOption
	if dest != "" {
		opts = append(opts, api.WithDestination(dest))
	}
	url, err := client.Publish(ctx, message, opts...)
	if err != nil {
		return "", fmt.Errorf("publish post: %w", err)
	}
	return url, nil
}

// Reply posts message as a reply to the post identified by id. In dry run
// mode nothing is published and a preview is returned; otherwise the
// returned string is empty because micro.blog does not report the URL of
// replies.
func Reply(ctx context.Context, client Replyer, id int64, message string, dryRun bool) (string, error) {
	if dryRun {
		return dryRunPreview(message, ""), nil
	}

	if err := client.Reply(ctx, id, message); err != nil {
		return "", fmt.Errorf("publish reply to %d: %w", id, err)
	}
	return "", nil
}

// dryRunPreview shows post as it would be published, to the blog dest if
// it is not empty.
func dryRunPreview(post, dest string) string {
	preview := "Dry run mode - your post will not be published.\n" +
		"Here's what your post would be like:\n\n" +
		post + "\n"
	if dest != "" {
		preview += "It would be posted to " + dest + ".\n"
	}
	return preview + "Run again without the --dry-run flag to publish your words."
}
