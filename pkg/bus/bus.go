package bus

import (
	"log"
	"strings"
)

// EventType defines the kind of message being sent across the bus.
type EventType string

const (
	EventRequestTrader    EventType = "REQUEST_TRADER"
	EventRequestAssistant EventType = "REQUEST_ASSISTANT"
	EventResponse         EventType = "RESPONSE"
)

// Event is a generic message payload passed between agents.
type Event struct {
	Type   EventType
	Sender string
	Data   string
}

// EventBus handles routing messages between agents in the same process.
type EventBus struct {
	channels map[string]chan Event
}

// NewEventBus creates an initialized EventBus.
func NewEventBus() *EventBus {
	return &EventBus{
		channels: make(map[string]chan Event),
	}
}

// Subscribe returns a read-only channel for a specific agent listener.
func (b *EventBus) Subscribe(agentName string) <-chan Event {
	ch := make(chan Event, 50)
	b.channels[agentName] = ch
	return ch
}

// Publish sends an event to a specific agent's channel, enforcing topology ACL.
func (b *EventBus) Publish(targetAgent string, event Event) {
	// Access Control Logic (ACL)
	senderIsSub := strings.Contains(event.Sender, ".sub.")
	targetIsSub := strings.Contains(targetAgent, ".sub.")

	senderParent := event.Sender
	if senderIsSub {
		parts := strings.Split(event.Sender, ".sub.")
		senderParent = parts[0]
	}

	targetParent := targetAgent
	if targetIsSub {
		parts := strings.Split(targetAgent, ".sub.")
		targetParent = parts[0]
	}

	// Rule 1: Sub-Agent Vertical Access (can only talk to its own parent)
	if senderIsSub && !targetIsSub {
		if senderParent != targetAgent {
			log.Printf("ACL BLOCKED: Sub-agent '%s' cannot message non-parent main agent '%s'", event.Sender, targetAgent)
			return
		}
	}

	// Rule 2: Sub-Agent Horizontal Access (can only talk to siblings under the same parent)
	if senderIsSub && targetIsSub {
		if senderParent != targetParent {
			log.Printf("ACL BLOCKED: Sub-agent '%s' cannot message non-sibling sub-agent '%s'", event.Sender, targetAgent)
			return
		}
	}

	// Rule 3: Main Agent Vertical Access (can only talk to its OWN sub-agents)
	if !senderIsSub && targetIsSub {
		if event.Sender != targetParent {
			log.Printf("ACL BLOCKED: Main agent '%s' cannot message child belonging to another parent '%s'", event.Sender, targetAgent)
			return
		}
	}

	if ch, exists := b.channels[targetAgent]; exists {
		// Non-blocking send
		select {
		case ch <- event:
		default:
			log.Printf("Warning: Bus channel full for %s, event dropped.", targetAgent)
		}
	} else {
		log.Printf("Warning: Attempted to publish to unknown agent %s", targetAgent)
	}
}
