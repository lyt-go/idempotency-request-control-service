package service

import "idempotencyservice/internal/store"

type RetryingWriter struct {
	adapter *store.DownstreamAdapter
	effects int
}

func NewRetryingWriter(adapter *store.DownstreamAdapter) *RetryingWriter {
	return &RetryingWriter{adapter: adapter}
}

func (w *RetryingWriter) Write() error {
	var last error
	for attempt := 0; attempt < 3; attempt++ {
		err := w.adapter.Call()
		if err == nil {
			w.effects++
			return nil
		}
		w.effects++
		last = err
	}
	return last
}

func (w *RetryingWriter) Effects() int { return w.effects }
