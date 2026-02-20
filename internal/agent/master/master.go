package master

import (
	"log"
	"strings"

	"gravityclaw/pkg/telegram"
)

// MasterAgent represents the orchestrator and general-purpose commander.
type MasterAgent struct {
	Bot telegram.Bot
}

// NewMasterAgent initializes a new MasterAgent with a dedicated Telegram bot.
func NewMasterAgent(token string) (*MasterAgent, error) {
	bot, err := telegram.NewBot(token)
	if err != nil {
		return nil, err
	}
	return &MasterAgent{Bot: bot}, nil
}

// Start begins the MasterAgent's main event loop.
func (a *MasterAgent) Start() {
	log.Println("Master Agent starting...")

	updates := a.Bot.GetUpdatesChannel()

	for update := range updates {
		if update.Message == nil {
			continue
		}

		text := update.Message.Text
		log.Printf("[%s] %s", update.Message.From.UserName, text)

		a.handleMessage(update)
	}
}

func (a *MasterAgent) handleMessage(update telegram.Update) {
	msgText := strings.TrimSpace(update.Message.Text)

	if strings.HasPrefix(msgText, "/start") {
		a.Bot.SendMessage(update.Message.Chat.ID, "Gravity Claw Master Agent Online.\nAwaiting commands.")
		return
	}

	if strings.HasPrefix(msgText, "/ping") {
		a.Bot.SendMessage(update.Message.Chat.ID, "Pong. System healthy.")
		return
	}

	// Basic routing concept (to be expanded)
	a.Bot.SendMessage(update.Message.Chat.ID, "Master Agent received your request. (Routing not yet implemented)")
}
