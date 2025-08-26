package sse

import (
	"sync"
	"time"

	"github.com/google/uuid"
)

type SSEEvent struct {
	Progress   int         `json:"progress,omitempty"`
	Summary    string      `json:"summary,omitempty"`
	KeyPoints  interface{} `json:"key_points,omitempty"`
	Timestamps interface{} `json:"timestamps,omitempty"`
}

// SSEHub manages active summary progress subscribers
type SSEHub struct {
	mu      sync.RWMutex
	clients map[uuid.UUID][]chan SSEEvent
}

func NewSSEHub() *SSEHub {
	return &SSEHub{
		clients: make(map[uuid.UUID][]chan SSEEvent),
	}
}

// Subscribe returns a channel that receives progress updates for a summary
func (h *SSEHub) Subscribe(summaryID uuid.UUID) chan SSEEvent {
	ch := make(chan SSEEvent, 10)
	h.mu.Lock()
	h.clients[summaryID] = append(h.clients[summaryID], ch)
	h.mu.Unlock()
	return ch
}

// Unsubscribe removes a subscriber channel
func (h *SSEHub) Unsubscribe(summaryID uuid.UUID, ch chan SSEEvent) {
	h.mu.Lock()
	defer h.mu.Unlock()
	chans := h.clients[summaryID]
	for i, c := range chans {
		if c == ch {
			h.clients[summaryID] = append(chans[:i], chans[i+1:]...)
			close(c)
			break
		}
	}
}

// Send broadcasts a progress value to all subscribers
func (h *SSEHub) Send(summaryID uuid.UUID, event SSEEvent) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, ch := range h.clients[summaryID] {
		select {
		case ch <- event:
		default:
			// drop if channel is full
		}
	}
}

// Optional: simulate auto cleanup of old channels
func (h *SSEHub) CleanupOld(summaryID uuid.UUID, timeout time.Duration) {
	time.AfterFunc(timeout, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		delete(h.clients, summaryID)
	})
}
