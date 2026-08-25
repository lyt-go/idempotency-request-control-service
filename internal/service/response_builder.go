package service

import (
	"fmt"

	"idempotencyservice/internal/store"
)

type ResponseBuilder struct{ cache *store.ResponseCache }

func NewResponseBuilder(cache *store.ResponseCache) *ResponseBuilder {
	return &ResponseBuilder{cache: cache}
}

func (b *ResponseBuilder) Build(key string, fail bool) (value string, err error) {
	draft := &store.ResponseDraft{Header: "ready"}
	_ = b.cache.Put(key, draft)
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("build failed: %v", recovered)
		}
	}()
	if fail {
		panic("encoder stopped")
	}
	body := "payload-" + key
	draft.Body = &body
	return body, nil
}

func (b *ResponseBuilder) Read(key string) (string, error) {
	draft, err := b.cache.Get(key)
	if err != nil {
		return "", err
	}
	return *draft.Body, nil
}
