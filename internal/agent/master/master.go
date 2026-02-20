package master

import (
	"log"
	"strings"

	"gravityclaw/pkg/bus"
	"gravityclaw/pkg/telegram"
)

// MasterAgent represents the orchestrator.
type MasterAgent struct {
	Bot   telegram.Bot
	Bus   *bus.EventBus
	Inbox <-chan bus.Event
}

// NewMasterAgent initializes a new MasterAgent.
func NewMasterAgent(token string, b *bus.EventBus) (*MasterAgent, error) {
	bot, err := telegram.NewBot(token)
	if err != nil {
		return nil, err
	}
	return &MasterAgent{
		Bot:   bot,
		Bus:   b,
		Inbox: b.Subscribe("master"),
	}, nil
}

// Start begins the MasterAgent's main event loop.
func (a *MasterAgent) Start() {
	log.Println("Master Agent starting...")

	updates := a.Bot.GetUpdatesChannel()

	for {
		select {
		case update := <-updates:
			if update.Message != nil {
				text := update.Message.Text
				log.Printf("[%s] %s", update.Message.From.UserName, text)
				a.handleMessage(update)
			}
		case event := <-a.Inbox:
			// Process messages coming BACK from sub-agents
			log.Printf("[Master Bus] Event from %s: %s", event.Sender, event.Data)
		}
	}
}

func (a *MasterAgent) handleMessage(update telegram.Update) {
	msgText := strings.TrimSpace(update.Message.Text)
	chatID := update.Message.Chat.ID

	if strings.HasPrefix(msgText, "/start") {
		a.Bot.SendMessage(chatID, "Gravity Claw Master Agent Online.\nAvailable: /ping, /trader [cmd], /assistant [cmd]")
		return
	}

	if strings.HasPrefix(msgText, "/ping") {
		a.Bot.SendMessage(chatID, "Pong. System healthy.")
		return
	}

	if strings.HasPrefix(msgText, "/trader") {
		cmd := strings.TrimPrefix(msgText, "/trader")
		a.Bus.Publish("trader", bus.Event{
			Type:   bus.EventRequestTrader,
			Sender: "master",
			Data:   strings.TrimSpace(cmd),
		})
		a.Bot.SendMessage(chatID, "Delegated to Trader Agent.")
		return
	}

	if strings.HasPrefix(msgText, "/assistant") {
		cmd := strings.TrimPrefix(msgText, "/assistant")
		a.Bus.Publish("assistant", bus.Event{
			Type:   bus.EventRequestAssistant,
			Sender: "master",
			Data:   strings.TrimSpace(cmd),
		})
		a.Bot.SendMessage(chatID, "Delegated to Assistant Agent.")
		return
	}

	a.Bot.SendMessage(chatID, "Master Agent received your request. Use /trader or /assistant to delegate.")
}
