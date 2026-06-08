package handler

import (
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
)

type SSEBroker struct {
	mu      sync.RWMutex
	clients map[chan string]bool
	events  chan string
}

func NewSSEBroker() *SSEBroker {
	return &SSEBroker{
		clients: make(map[chan string]bool),
		events:  make(chan string, 256),
	}
}

// Start runs a background goroutine that reads from the internal events channel
// and fans out to all connected SSE clients.
func (b *SSEBroker) Start() {
	go func() {
		for event := range b.events {
			b.mu.RLock()
			for ch := range b.clients {
				select {
				case ch <- event:
				default:
					// client too slow, skip
				}
			}
			b.mu.RUnlock()
		}
	}()
}

func (b *SSEBroker) Subscribe() chan string {
	b.mu.Lock()
	defer b.mu.Unlock()

	ch := make(chan string, 64)
	b.clients[ch] = true
	log.Printf("[sse] client subscribed, total: %d", len(b.clients))
	return ch
}

func (b *SSEBroker) Unsubscribe(ch chan string) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if _, ok := b.clients[ch]; ok {
		delete(b.clients, ch)
		close(ch)
		log.Printf("[sse] client unsubscribed, total: %d", len(b.clients))
	}
}

func (b *SSEBroker) Broadcast(event string) {
	select {
	case b.events <- event:
	default:
		log.Printf("[sse] event channel full, dropping event")
	}
}

// BroadcastJobUpdate sends a structured SSE event for job execution changes.
func (b *SSEBroker) BroadcastJobUpdate(jobID, executionID, status string, rowsSynced *int) {
	rs := "null"
	if rowsSynced != nil {
		rs = fmt.Sprintf("%d", *rowsSynced)
	}
	event := fmt.Sprintf("event: job_update\ndata: {\"job_id\":\"%s\",\"execution_id\":\"%s\",\"status\":\"%s\",\"rows_synced\":%s}\n\n",
		jobID, executionID, status, rs)
	b.Broadcast(event)
}

// SSEHandler handles the GET /api/events endpoint.
type SSEHandler struct {
	broker *SSEBroker
}

func NewSSEHandler(broker *SSEBroker) *SSEHandler {
	return &SSEHandler{broker: broker}
}

func (h *SSEHandler) Stream(c *fiber.Ctx) error {
	// Set SSE headers
	c.Set("Content-Type", "text/event-stream")
	c.Set("Cache-Control", "no-cache")
	c.Set("Connection", "keep-alive")
	c.Set("X-Accel-Buffering", "no") // disable nginx buffering

	// Subscribe
	ch := h.broker.Subscribe()
	defer h.broker.Unsubscribe(ch)

	// Send initial connection event
	_, err := c.Write([]byte("event: connected\ndata: {}\n\n"))
	if err != nil {
		return nil
	}

	keepAlive := time.NewTicker(30 * time.Second)
	defer keepAlive.Stop()

	ctx := c.Context().Done()

	for {
		select {
		case <-ctx:
			return nil
		case msg := <-ch:
			_, err := c.Write([]byte(msg))
			if err != nil {
				return nil
			}
		case <-keepAlive.C:
			_, err := c.Write([]byte(": keepalive ping\n\n"))
			if err != nil {
				return nil
			}
		}
	}
}
