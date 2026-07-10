// Error Handling in Goroutines

package main

import (
	"fmt"
	"net/http"
)

type result struct {
	resp *http.Response
	err  error
}

func checkIfExists(done <-chan struct{}, urls ...string) <-chan result {
	results := make(chan result)

	go func() {
		for _, url := range urls {
			select {
			case <-done:
				return
			default:
				res, err := http.Get(url)
				results <- result{resp: res, err: err}
			}
		}
		close(results)
	}()

	return results
}

func runCheckIfExists() {
	done := make(chan struct{})

	results := checkIfExists(done, "https://google.com/", "http://localhost:8080")

	for r := range results {
		if r.resp != nil {
			fmt.Println(r.resp.Status)
		}
		if r.err != nil {
			fmt.Println(r.err)
		}
	}
}

func checkIfExists2(done <-chan struct{}, urls ...string) (<-chan *http.Response, <-chan error) {
	responsec := make(chan *http.Response)
	errorc := make(chan error)

	go func() {
		for _, url := range urls {
			select {
			case <-done:
				return
			default:
				res, err := http.Get(url)
				if err != nil {
					errorc <- err
					continue
				}
				responsec <- res
			}
		}
		close(responsec)
		close(errorc)
	}()

	return responsec, errorc
}

func runCheckIfExists2() {
	done := make(chan struct{})

	res, err := checkIfExists2(done, "https://google.com", "http://localhost:8080")

	for range 2 {
		select {
		case responsec := <-res:
			fmt.Println("Status", responsec.Status)
		case errorc := <-err:
			fmt.Println("Error", errorc)
		}
	}
	close(done)
}

func main() {
	// runCheckIfExists()
	runCheckIfExists2()
}
