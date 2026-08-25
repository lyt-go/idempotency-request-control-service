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
		// 无论正常结束还是遇到拒绝，都要关闭结果流，
		// 否则只消费 results 的调用方会一直阻塞到超时。
		defer close(results)
		for _, value := range values {
			if value == "reject" {
				errorsCh <- ErrRequestRejected
				return
			}
			results <- value
		}
	}()
	return results, errorsCh
}
