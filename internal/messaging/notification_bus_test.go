package messaging_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/jkerp/erp/backend/internal/messaging"
)

func TestTelegramNotifier_SendAlert(t *testing.T) {
	var received map[string]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/botTEST_TOKEN/sendMessage" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		_ = json.NewDecoder(r.Body).Decode(&received)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	notifier := &messaging.TelegramNotifier{
		BotToken: "TEST_TOKEN",
		ChatID:   "-100999888",
		BaseURL:  srv.URL,
	}
	if err := notifier.SendAlert(context.Background(), "<b>Payroll 2026-11</b> berhasil diekspor ke Mekari Jurnal."); err != nil {
		t.Fatalf("SendAlert failed: %v", err)
	}
	if received["chat_id"] != "-100999888" || received["parse_mode"] != "HTML" {
		t.Fatalf("unexpected telegram payload: %+v", received)
	}
}
