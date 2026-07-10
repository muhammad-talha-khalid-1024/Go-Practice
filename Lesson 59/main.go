// Effective Goroutine Management with Context

package main

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

type result struct {
	url    string
	exists bool
}

func checkIfExists(ctx context.Context, urls <-chan string) <-chan result {
	responsec := make(chan result)

	go func() {
		defer close(responsec)

		for url := range urls {
			select {
			case <-ctx.Done():
				err := ctx.Err()
				fmt.Println(err)
				return
			default:
				res, err := http.Get(url)
				if err != nil {
					responsec <- result{url: url, exists: false}
				} else if res.StatusCode == http.StatusOK {
					responsec <- result{url: url, exists: true}
				} else {
					responsec <- result{url: url, exists: false}
				}
			}
		}
	}()

	return responsec
}

func runCheckIfExistsFunc(ctx context.Context) {
	ctxWithTimeout, cancel := context.WithTimeout(ctx, 200*time.Millisecond)
	defer cancel()

	urls := make(chan string, 4)

	urls <- "https://google.com/"
	urls <- "https://amazon.com/"
	urls <- "https://invalid-url.invalid"
	urls <- "https://facebook.com/"
	close(urls)

	c := checkIfExists(ctxWithTimeout, urls)

	now := time.Now()
	for results := range c {
		fmt.Printf("url: %s, exists: %v\n", results.url, results.exists)
	}

	fmt.Println(time.Since(now))
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	runCheckIfExistsFunc(ctx)
}
