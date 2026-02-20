package trader

import (
	"log"
	"strings" // Added for string manipulation

	"gravityclaw/pkg/bus"
	"gravityclaw/pkg/scraper"
	"gravityclaw/pkg/subagent" // Added for sub-agent functionality
	"gravityclaw/pkg/telegram"
)

// TraderAgent monitors markets and executes trades.
type TraderAgent struct {
	Bot       telegram.Bot
	Bus       *bus.EventBus
	Inbox     <-chan bus.Event
	Scraper   *scraper.Scraper
	SubAgents map[string]*subagent.SubAgent // Added to manage sub-agents
}

func NewTraderAgent(token string, b *bus.EventBus, s *scraper.Scraper) (*TraderAgent, error) {
	bot, err := telegram.NewBot(token)
	if err != nil {
		return nil, err
	}
	return &TraderAgent{
		Bot:       bot,
		Bus:       b,
		Inbox:     b.Subscribe("trader"),
		Scraper:   s,
		SubAgents: make(map[string]*subagent.SubAgent), // Initialize the map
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
	msgText := update.Message.Text
	chatID := update.Message.Chat.ID

	if len(msgText) > 8 && msgText[:8] == "/scrape " {
		url := msgText[8:]
		a.Bot.SendMessage(chatID, "[Trader] Scraping "+url+"...")

		text, err := a.Scraper.FetchText(url)
		if err != nil {
			a.Bot.SendMessage(chatID, "[Trader] Scrape failed: "+err.Error())
			return
		}
		a.Bot.SendMessage(chatID, "[Trader] Scrape result: "+text)
		return
	}

	// New /spawn command handling
	if len(msgText) > 7 && msgText[:7] == "/spawn " {
		ticker := msgText[7:]
		subID := "trader.sub." + ticker
		a.Bot.SendMessage(chatID, "[Trader] Spawning temporary sub-agent: "+subID)

		sub := subagent.NewSubAgent(subID, "trader", a.Bus)
		a.SubAgents[subID] = sub

		sub.Start(func(s *subagent.SubAgent) {
			s.Bus.Publish(s.ParentID, bus.Event{
				Type:   bus.EventResponse,
				Sender: s.ID,
				Data:   "Monitoring " + ticker + " (stubbed ping)",
			})
		})
		return
	}

	a.Bot.SendMessage(chatID, "[Trader] I am currently monitoring XAUUSD and BTC. Use /scrape <url> or /spawn <ticker>.")
}

func (a *TraderAgent) handleBusEvent(event bus.Event) {
	// Acknowledge sub-agent reporting back
	if strings.Contains(event.Sender, ".sub.") {
		log.Printf("Trader successfully received update from its child %s.", event.Sender)
		return // Event handled
	}

	// E.g., The master agent asked the trader a question over the bus.
	log.Printf("Trader ignoring internal event for now: %s", event.Data)
}
```
