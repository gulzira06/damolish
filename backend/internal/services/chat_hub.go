package services

import (
	"encoding/json"
	"sync"

	"damolish/internal/models"
)

// ChatEvent is pushed over SSE whenever a message arrives or a recommendation is updated.
type ChatEvent struct {
	Type    string          `json:"type"`
	Message *models.Message `json:"message,omitempty"`
	Room    *models.ChatRoom `json:"room,omitempty"`
}

// ChatHub manages real-time Server-Sent Events subscribers per chat room.
type ChatHub struct {
	mu          sync.RWMutex
	subscribers map[int64]map[chan []byte]struct{}
}

func NewChatHub() *ChatHub {
	return &ChatHub{
		subscribers: make(map[int64]map[chan []byte]struct{}),
	}
}

func (h *ChatHub) Subscribe(roomID int64) chan []byte {
	ch := make(chan []byte, 16)
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.subscribers[roomID] == nil {
		h.subscribers[roomID] = make(map[chan []byte]struct{})
	}
	h.subscribers[roomID][ch] = struct{}{}
	return ch
}

func (h *ChatHub) Unsubscribe(roomID int64, ch chan []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if subs, ok := h.subscribers[roomID]; ok {
		delete(subs, ch)
		if len(subs) == 0 {
			delete(h.subscribers, roomID)
		}
	}
	close(ch)
}

func (h *ChatHub) Broadcast(roomID int64, event ChatEvent) {
	payload, err := json.Marshal(event)
	if err != nil {
		return
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	for ch := range h.subscribers[roomID] {
		select {
		case ch <- payload:
		default:
			// Drop if a slow subscriber's buffer is full to avoid blocking others.
		}
	}
}
