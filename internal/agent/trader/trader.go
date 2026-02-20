package trader

import (
	"log"

	"gravityclaw/pkg/bus"
	"gravityclaw/pkg/telegram"
)

// TraderAgent monitors markets and executes trades.
type TraderAgent struct {
	Bot   telegram.Bot
	Bus   *bus.EventBus
	Inbox <-chan bus.Event
}

func NewTraderAgent(token string, b *bus.EventBus) (*TraderAgent, error) {
	bot, err := telegram.NewBot(token)
	if err != nil {
		return nil, err
	}
	return &TraderAgent{
		Bot:   bot,
		Bus:   b,
		Inbox: b.Subscribe("trader"),
	}, nil
}

func (a *TraderAgent) Start() {
	log.Println("Trader Agent starting...")
	updates := a.Bot.GetUpdatesChannel()

	for {
		select {
		case update := <-updates:
			if update.Message != nil {
				log.Printf("[Trader TG] %s: %s", update.Message.From.UserName, update.Message.Text)
				a.handleTelegramMessage(update)
			}
		case event := <-a.Inbox:
			log.Printf("[Trader Bus] Received event from %s: %s", event.Sender, event.Data)
			a.handleBusEvent(event)
		}
	}
}

func (a *TraderAgent) handleTelegramMessage(update telegram.Update) {
	a.Bot.SendMessage(update.Message.Chat.ID, "[Trader] I am currently monitoring XAUUSD and BTC.")
}

func (a *TraderAgent) handleBusEvent(event bus.Event) {
	// E.g., The master agent asked the trader a question over the bus.
	log.Printf("Trader ignoring internal event for now: %s", event.Data)
}
