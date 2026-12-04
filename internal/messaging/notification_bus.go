package messaging

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

type DomainEvent struct {
	EventID    string                 `json:"event_id"`
	RoutingKey string                 `json:"routing_key"` // e.g. erp.recruitment.applied, erp.payroll.exported
	OccurredAt time.Time              `json:"occurred_at"`
	Payload    map[string]interface{} `json:"payload"`
}

// EventBus abstracts message publishing so RabbitMQ (or Kafka) can be plugged in
// without coupling business modules to a specific broker transport.
type EventBus interface {
	Publish(ctx context.Context, ev DomainEvent) error
}

type TelegramNotifier struct {
	BotToken   string
	ChatID     string
	BaseURL    string
	HTTPClient *http.Client
}

func NewTelegramNotifierFromEnv() *TelegramNotifier {
	return &TelegramNotifier{
		BotToken: strings.TrimSpace(os.Getenv("TELEGRAM_BOT_TOKEN")),
		ChatID:   strings.TrimSpace(os.Getenv("TELEGRAM_CHAT_ID")),
		BaseURL:  "https://api.telegram.org",
		HTTPClient: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

func (t *TelegramNotifier) Enabled() bool {
	return t.BotToken != "" && t.ChatID != ""
}

func (t *TelegramNotifier) SendAlert(ctx context.Context, message string) error {
	if !t.Enabled() {
		return nil
	}
	endpoint := fmt.Sprintf("%s/bot%s/sendMessage", strings.TrimRight(t.BaseURL, "/"), t.BotToken)
	body, _ := json.Marshal(map[string]string{
		"chat_id":    t.ChatID,
		"text":       message,
		"parse_mode": "HTML",
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	client := t.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("telegram api returned status %d", resp.StatusCode)
	}
	return nil
}
