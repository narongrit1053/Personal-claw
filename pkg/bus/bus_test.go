package bus

import (
	"log"
	"os"
	"testing"
)

// Test Event Bus ACL Rules
func TestEventBusACL(t *testing.T) {
	// Mute standard log output for clean tests
	log.SetOutput(os.Stderr)

	b := NewEventBus()

	masterCh := b.Subscribe("master")
	traderCh := b.Subscribe("trader")
	assistantCh := b.Subscribe("assistant")

	traderSubCh := b.Subscribe("trader.sub.1")
	traderSub2Ch := b.Subscribe("trader.sub.2")

	// Helper to check if a channel got a message
	received := func(ch <-chan Event) bool {
		select {
		case <-ch:
			return true
		default:
			return false
		}
	}

	// 1. Horizontal (Main to Main) -> ALLOW
	b.Publish("trader", Event{Sender: "master", Data: "ping"})
	if !received(traderCh) {
		t.Error("Master failed to message Trader")
	}

	// 2. Vertical (Parent to Child) -> ALLOW
	b.Publish("trader.sub.1", Event{Sender: "trader", Data: "ping"})
	if !received(traderSubCh) {
		t.Error("Trader failed to message its sub-agent")
	}

	// 3. Vertical (Child to Parent) -> ALLOW
	b.Publish("trader", Event{Sender: "trader.sub.1", Data: "ping"})
	if !received(traderCh) {
		t.Error("Sub-agent failed to message its parent")
	}

	// 4. Horizontal (Sibling Child to Sibling Child) -> ALLOW
	b.Publish("trader.sub.2", Event{Sender: "trader.sub.1", Data: "ping"})
	if !received(traderSub2Ch) {
		t.Error("Sibling sub-agent failed to message another sibling")
	}

	// 5. Vertical Violation (Child to different Main) -> DENY
	b.Publish("assistant", Event{Sender: "trader.sub.1", Data: "ping"})
	if received(assistantCh) {
		t.Error("Sub-agent bypassed ACL and messaged another Main Agent")
	}

	// 6. Vertical Violation (Main to different Parent's child) -> DENY
	b.Publish("trader.sub.1", Event{Sender: "master", Data: "ping"})
	if received(traderSubCh) {
		t.Error("Master agent bypassed ACL and messaged another agent's child")
	}
}
