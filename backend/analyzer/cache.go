package analyzer

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

type Cache struct {
	mu    sync.RWMutex
	mem   map[string]FileReport
	dir   string
	ready bool
}

func NewCache(dir string) *Cache {
	return &Cache{
		mem: make(map[string]FileReport),
		dir: dir,
	}
}

func (c *Cache) ensure() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.ready {
		return
	}
	_ = os.MkdirAll(c.dir, 0755)
	c.ready = true
}

func (c *Cache) Get(sha string) (FileReport, bool) {
	c.ensure()

	c.mu.RLock()
	if r, ok := c.mem[sha]; ok {
		c.mu.RUnlock()
		return r, true
	}
	c.mu.RUnlock()

	// disk
	p := filepath.Join(c.dir, sha+".json")
	b, err := os.ReadFile(p)
	if err != nil {
		return FileReport{}, false
	}
	var r FileReport
	if json.Unmarshal(b, &r) == nil {
		c.mu.Lock()
		c.mem[sha] = r
		c.mu.Unlock()
		return r, true
	}
	return FileReport{}, false
}

func (c *Cache) Set(sha string, r FileReport) {
	c.ensure()

	c.mu.Lock()
	c.mem[sha] = r
	c.mu.Unlock()

	p := filepath.Join(c.dir, sha+".json")
	if b, err := json.MarshalIndent(r, "", "  "); err == nil {
		_ = os.WriteFile(p, b, 0644)
	}
}
