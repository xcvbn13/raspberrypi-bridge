package server

import (
	"sync"

	"github.com/hashicorp/yamux"
)

// Hub tracks the live yamux session for each connected device.
type Hub struct {
	mu sync.Mutex
	m  map[string]*yamux.Session
}

func NewHub() *Hub { return &Hub{m: map[string]*yamux.Session{}} }

func (h *Hub) Put(id string, s *yamux.Session) {
	h.mu.Lock()
	old := h.m[id]
	h.m[id] = s
	h.mu.Unlock()
	if old != nil && old != s {
		old.Close()
	}
}

func (h *Hub) Get(id string) (*yamux.Session, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	s, ok := h.m[id]
	return s, ok
}

func (h *Hub) Remove(id string, s *yamux.Session) {
	h.mu.Lock()
	if h.m[id] == s {
		delete(h.m, id)
	}
	h.mu.Unlock()
}
