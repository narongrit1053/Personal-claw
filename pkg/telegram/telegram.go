package telegram

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Bot represents a minimal Telegram Bot interface to keep RAM low.
type Bot interface {
	SendMessage(chatID int64, text string) error
	GetUpdatesChannel() <-chan Update
}

type botImpl struct {
	token  string
	client *http.Client
}

type Update struct {
	UpdateID int      `json:"update_id"`
	Message  *Message `json:"message"`
}

type Message struct {
	MessageID int    `json:"message_id"`
	From      *User  `json:"from"`
	Chat      *Chat  `json:"chat"`
	Text      string `json:"text"`
}

type User struct {
	ID       int64  `json:"id"`
	UserName string `json:"username"`
}

type Chat struct {
	ID int64 `json:"id"`
}

// NewBot initializes a new primitive Telegram Bot client.
func NewBot(token string) (Bot, error) {
	if token == "" {
		return nil, fmt.Errorf("bot token is empty")
	}
	return &botImpl{
		token: token,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}, nil
}

// SendMessage sends a basic text message.
func (b *botImpl) SendMessage(chatID int64, text string) error {
	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage?chat_id=%d&text=%s", b.token, chatID, text)
	resp, err := b.client.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to send message, status: %d", resp.StatusCode)
	}
	return nil
}

// GetUpdatesChannel creates a polling loop and returns a channel of updates.
func (b *botImpl) GetUpdatesChannel() <-chan Update {
	updates := make(chan Update, 100)
	go b.poll(updates)
	return updates
}

func (b *botImpl) poll(ch chan<- Update) {
	offset := 0
	for {
		url := fmt.Sprintf("https://api.telegram.org/bot%s/getUpdates?offset=%d&timeout=30", b.token, offset)
		resp, err := b.client.Get(url)
		if err != nil {
			time.Sleep(2 * time.Second)
			continue
		}

		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		var result struct {
			Ok     bool     `json:"ok"`
			Result []Update `json:"result"`
		}

		if err := json.Unmarshal(body, &result); err == nil && result.Ok {
			for _, u := range result.Result {
				if u.UpdateID >= offset {
					offset = u.UpdateID + 1
					ch <- u
				}
			}
		}
		time.Sleep(1 * time.Second)
	}
}
