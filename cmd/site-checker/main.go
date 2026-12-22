package main

import (
	"context"
	"site-checker/internal/checker"
	"site-checker/internal/cli"
)

func main() {
	ctx := context.Background()

	urls := []string{
		"https://www.google.com",
		"https://www.facebook.com",
		"https://www.instagram.com",
		"https://www.reddit.com",
		"https://www.twitter.com",
		"https://www.youtube.com",
		"https://chatgpt.com",
		"https://app.mail.ru",
		"https://mail.google.com",
		"https://howinterestingproxywebsite.site",
	}

	c := checker.NewChecker()
	results := c.CheckAll(ctx, urls)

	cli.PrintResults(results)
}
