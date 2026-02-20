package subagent

import (
	"log"
	"time"

	"gravityclaw/pkg/bus"
)

// SubAgent represents a lightweight worker spawned by a core Main Agent.
type SubAgent struct {
	ID       string
	ParentID string
	Bus      *bus.EventBus
	Inbox    <-chan bus.Event
	Quit     chan struct{}
}

// NewSubAgent creates and registers a dynamic child agent.
func NewSubAgent(id, parentID string, b *bus.EventBus) *SubAgent {
	return &SubAgent{
		ID:       id,
		ParentID: parentID,
		Bus:      b,
		Inbox:    b.Subscribe(id),
		Quit:     make(chan struct{}),
	}
}

// Start begins the sub-agent's isolated work loop.
func (s *SubAgent) Start(workFunc func(s *SubAgent)) {
	log.Printf("[%s] Sub-Agent spun up by %s", s.ID, s.ParentID)

	// Sub-agents run fully asynchronously without blocking the parent
	go func() {
		// Example background polling ticker
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-s.Quit:
				log.Printf("[%s] Sub-Agent shutting down...", s.ID)
				return
			case event := <-s.Inbox:
				log.Printf("[%s] Event received from %s: %s", s.ID, event.Sender, event.Data)
			case <-ticker.C:
				workFunc(s)
			}
		}
	}()
}

// Stop terminates the sub-agent goroutine.
func (s *SubAgent) Stop() {
	close(s.Quit)
}
