package store

import "sync"

type BlobCache struct {
	mu     sync.RWMutex
	values map[string][]byte
}

func NewBlobCache() *BlobCache { return &BlobCache{values: map[string][]byte{}} }

func (c *BlobCache) Put(key string, value []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.values[key] = value
}

func (c *BlobCache) Get(key string) []byte {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.values[key]
}
