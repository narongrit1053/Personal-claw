package trader

import (
	"log"

	"gravityclaw/pkg/bus"
	"gravityclaw/pkg/scraper"
	"gravityclaw/pkg/telegram"
)

// TraderAgent monitors markets and executes trades.
type TraderAgent struct {
	Bot     telegram.Bot
	Bus     *bus.EventBus
	Inbox   <-chan bus.Event
	Scraper *scraper.Scraper
}

func NewTraderAgent(token string, b *bus.EventBus, s *scraper.Scraper) (*TraderAgent, error) {
	bot, err := telegram.NewBot(token)
	if err != nil {
		return nil, err
	}
	return &TraderAgent{
		Bot:     bot,
		Bus:     b,
		Inbox:   b.Subscribe("trader"),
		Scraper: s,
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

	a.Bot.SendMessage(chatID, "[Trader] I am currently monitoring XAUUSD and BTC. Use /scrape <url> to fetch data.")
}

func (a *TraderAgent) handleBusEvent(event bus.Event) {
	// E.g., The master agent asked the trader a question over the bus.
	log.Printf("Trader ignoring internal event for now: %s", event.Data)
}
