package main

import (
	"fmt"
	"hash/fnv"
	"sync"
)

type CrawledSet struct {
	set    map[uint64]bool
	length int
	mu     sync.RWMutex
}

func (cs *CrawledSet) Add(url string) {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	cs.set[hashUrl(url)] = true
	cs.length++
}

func (cs *CrawledSet) Contains(url string) bool {
	cs.mu.RLock()
	defer cs.mu.RUnlock()
	_, exists := cs.set[hashUrl(url)]
	return exists
}

func (cs *CrawledSet) Size() int {
	cs.mu.RLock()
	defer cs.mu.RUnlock()
	return cs.length
}

func hashUrl(url string) uint64 {
	h := fnv.New64a()
	h.Write([]byte(url))
	return h.Sum64()
}

func main() {
	fmt.Println("Web Crawler Starting.")
}
