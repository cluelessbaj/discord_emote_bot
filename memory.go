package main

import (
	"strings"
	"sync"
)

type MemoryEntry struct {
	ImageURL string `json:"img"`
	PageURL  string `json:"page"`
}

type MemoryStore struct {
	sync.RWMutex
	entries map[string][]MemoryEntry
}

const MAX_MEMORY_SIZE = 10

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{entries: make(map[string][]MemoryEntry)}
}

func (m *MemoryStore) Add(keyword, imageURL, pageURL string) {
	m.Lock()
	defer m.Unlock()
	keyword = strings.ToLower(strings.TrimSpace(keyword))
	if m.entries[keyword] == nil {
		m.entries[keyword] = make([]MemoryEntry, 0)
	}
	m.entries[keyword] = append([]MemoryEntry{{ImageURL: imageURL, PageURL: pageURL}}, m.entries[keyword]...)
	if len(m.entries[keyword]) > MAX_MEMORY_SIZE {
		m.entries[keyword] = m.entries[keyword][:MAX_MEMORY_SIZE]
	}
}

func (m *MemoryStore) IsInMemory(keyword, imageURL string) bool {
	m.RLock()
	defer m.RUnlock()
	entries, exists := m.entries[strings.ToLower(strings.TrimSpace(keyword))]
	if !exists {
		return false
	}
	for _, entry := range entries {
		if entry.ImageURL == imageURL {
			return true
		}
	}
	return false
}
