package checker

import (
	"context"
	"net/http"
	"sync"
	"time"
)

type Checker struct {
	client *http.Client
}

func NewChecker() *Checker {
	return &Checker{
		client: &http.Client{},
	}
}

func (c *Checker) Check(ctx context.Context, url string) Result {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return Result{
			URL: url,
			Err: err,
		}
	}
	resp, err := c.client.Do(req)

	if err != nil {
		return Result{
			URL: url,
			Err: err,
		}
	}

	defer resp.Body.Close()

	return Result{
		URL:        url,
		StatusCode: resp.StatusCode,
	}
}

func (c *Checker) CheckAll(ctx context.Context, urls []string) []Result {
	results := make([]Result, len(urls))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 3)

	for i, url := range urls {
		wg.Add(1)

		go func(i int, u string) {
			defer wg.Done()

			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				return
			}

			results[i] = c.Check(ctx, u)

		}(i, url)
	}
	wg.Wait()
	return results
}
