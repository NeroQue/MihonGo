package work

import (
	"container/list"
	"sync"
)

type entry struct {
	key  string
	data []byte
}

type Cache struct {
	mu    sync.Mutex
	max   int
	bytes int
	ll    *list.List
	index map[string]*list.Element
}

func NewCache(maxBytes int) *Cache {
	if maxBytes < 1 {
		maxBytes = 1
	}
	return &Cache{max: maxBytes, ll: list.New(), index: make(map[string]*list.Element)}
}

func (c *Cache) Get(key string) []byte {
	c.mu.Lock()
	defer c.mu.Unlock()
	el, ok := c.index[key]
	if !ok {
		return nil
	}
	c.ll.MoveToFront(el)
	return el.Value.(*entry).data
}

func (c *Cache) Put(key string, data []byte) {
	if len(data) > c.max {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if el, ok := c.index[key]; ok {
		old := el.Value.(*entry)
		c.bytes -= len(old.data)
		old.data = data
		c.bytes += len(data)
		c.ll.MoveToFront(el)
		return
	}
	el := c.ll.PushFront(&entry{key: key, data: data})
	c.index[key] = el
	c.bytes += len(data)
	for c.bytes > c.max {
		last := c.ll.Back()
		if last == nil {
			break
		}
		old := last.Value.(*entry)
		c.ll.Remove(last)
		delete(c.index, old.key)
		c.bytes -= len(old.data)
	}
}

func (c *Cache) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.ll.Len()
}

func (c *Cache) Bytes() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.bytes
}
