package service

import "idempotencyservice/internal/store"

type PayloadPipeline struct {
	cache   *store.BlobCache
	buffer  []byte
	pending [][]byte
}

func NewPayloadPipeline(cache *store.BlobCache) *PayloadPipeline {
	return &PayloadPipeline{cache: cache}
}

func (p *PayloadPipeline) Submit(key, value string) []byte {
	p.buffer = append(p.buffer[:0], value...)
	payload := p.buffer
	p.cache.Put(key, payload)
	p.pending = append(p.pending, payload)
	return payload
}

func (p *PayloadPipeline) FirstPending() []byte     { return p.pending[0] }
func (p *PayloadPipeline) Cached(key string) []byte { return p.cache.Get(key) }
