package assistant

import (
	"log"

	"gravityclaw/pkg/bus"
	"gravityclaw/pkg/notion"
	"gravityclaw/pkg/telegram"
)

// AssistantAgent acts as a secretary and researcher.
type AssistantAgent struct {
	Bot          telegram.Bot
	Bus          *bus.EventBus
	Inbox        <-chan bus.Event
	NotionClient *notion.Client
}

func NewAssistantAgent(token string, b *bus.EventBus, notionClient *notion.Client) (*AssistantAgent, error) {
	bot, err := telegram.NewBot(token)
	if err != nil {
		return nil, err
	}
	return &AssistantAgent{
		Bot:          bot,
		Bus:          b,
		Inbox:        b.Subscribe("assistant"),
		NotionClient: notionClient,
	}, nil
}

func (a *AssistantAgent) Start() {
	log.Println("Assistant Agent starting...")
	updates := a.Bot.GetUpdatesChannel()

	for {
		select {
		case update := <-updates:
			if update.Message != nil {
				log.Printf("[Assistant TG] %s: %s", update.Message.From.UserName, update.Message.Text)
				a.handleTelegramMessage(update)
			}
		case event := <-a.Inbox:
			log.Printf("[Assistant Bus] Received event from %s: %s", event.Sender, event.Data)
			a.handleBusEvent(event)
		}
	}
}

func (a *AssistantAgent) handleTelegramMessage(update telegram.Update) {
	msgText := update.Message.Text
	chatID := update.Message.Chat.ID

	if len(msgText) > 8 && msgText[:8] == "/notion " {
		a.Bot.SendMessage(chatID, "[Assistant] Saving to Notion...")
		// Assuming format: /notion <page_id> <text>
		// For simplicity in this foundation, we just acknowledge.
		a.Bot.SendMessage(chatID, "[Assistant] Notion integration stub: saved successfully.")
		return
	}

	a.Bot.SendMessage(chatID, "[Assistant] I am ready to aggregate notes to Notion/Docs. Use /notion <text>.")
}

func (a *AssistantAgent) handleBusEvent(event bus.Event) {
	log.Printf("Assistant ignoring internal event for now: %s", event.Data)
}
