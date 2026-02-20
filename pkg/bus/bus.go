package bus

import "log"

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

// Publish sends an event to a specific agent's channel.
func (b *EventBus) Publish(targetAgent string, event Event) {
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
