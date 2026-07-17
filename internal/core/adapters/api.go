package adapters

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"telegram-bot-quotes/internal/core/entities"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type QuoteAdapter struct {
	httpClient *http.Client
	baseURL    string
}

type TelegramAdapter struct {
	api *tgbotapi.BotAPI
}

func NewQuoteAdapter(baseURL string) *QuoteAdapter {
	return &QuoteAdapter{httpClient: &http.Client{}, baseURL: baseURL}
}

func NewTelegramAdapter(api *tgbotapi.BotAPI) *TelegramAdapter {
	return &TelegramAdapter{api: api}
}

func (q *QuoteAdapter) GetRandomQuote(ctx context.Context) (*entities.Quote, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, q.baseURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed create HTTP request: %w", err)
	}

	resp, err := q.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed get HTTP response: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed get HTTP response: %s", resp.Status)
	}

	var quote []entities.Quote

	if err := json.NewDecoder(resp.Body).Decode(&quote); err != nil {
		return nil, fmt.Errorf("failed unmarshal quote: %w", err)
	}

	if len(quote) == 0 {
		return nil, fmt.Errorf("failed get correct quote")
	}
	return &quote[0], nil
}

func (t *TelegramAdapter) Send(outMsg entities.OutgoingMessage) error {
	msg := tgbotapi.NewMessage(outMsg.ChatID, outMsg.Text)
	if _, err := t.api.Send(msg); err != nil {
		return fmt.Errorf("fail to send message: %w", err)
	}
	return nil
}
