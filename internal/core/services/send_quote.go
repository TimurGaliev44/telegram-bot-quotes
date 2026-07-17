package services

import (
	"context"
	"fmt"
	"log/slog"
	"telegram-bot-quotes/internal/core/entities"
)

type MessageSender interface {
	Send(msg entities.OutgoingMessage) error
}

type SendQuoteService struct {
	fetcher QuoteAPI
	sender  MessageSender
	logger  *slog.Logger
}

func NewSendQuoteService(fetcher QuoteAPI, sender MessageSender, logger *slog.Logger) *SendQuoteService {
	return &SendQuoteService{fetcher: fetcher, sender: sender, logger: logger}
}

func (s *SendQuoteService) SendRandomQuote(ctx context.Context, chatID int64) error {
	quote, err := s.fetcher.GetRandomQuote(ctx)
	if err != nil {
		s.logger.Error("failed to get random quote", "error", err)
		return err
	}
	if err := s.sender.Send(entities.OutgoingMessage{ChatID: chatID, Text: fmt.Sprintf("%s\n%s", quote.Text, quote.Author)}); err != nil {
		s.logger.Error("failed to send random quote", "error", err)
		return err
	}
	return nil
}
