package store

import (
	"errors"
)

var ErrRequestRejected = errors.New("request rejected during dispatch")

type RequestStream struct{}

func (RequestStream) Stream(values []string) (<-chan string, <-chan error) {
	results := make(chan string)
	errorsCh := make(chan error)
	go func() {
		for _, value := range values {
			if value == "reject" {
				errorsCh <- ErrRequestRejected
				return
			}
			results <- value
		}
		close(results)
	}()
	return results, errorsCh
}
