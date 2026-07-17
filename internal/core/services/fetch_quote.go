package services

import (
	"context"
	"log/slog"
	"telegram-bot-quotes/internal/core/entities"
)

type QuoteAPI interface {
	GetRandomQuote(ctx context.Context) (*entities.Quote, error)
}

type FetchQuoteAPI struct {
	api    QuoteAPI
	logger *slog.Logger
}

func NewFetchQuoteAPI(api QuoteAPI, logger *slog.Logger) *FetchQuoteAPI {
	return &FetchQuoteAPI{api: api, logger: logger}
}

func (s *FetchQuoteAPI) GetRandomQuote(ctx context.Context) (*entities.Quote, error) {
	quote, err := s.api.GetRandomQuote(ctx)
	if err != nil {
		s.logger.Error("failed to get random quote", "error", err)
		return nil, err
	}
	if quote == nil {
		s.logger.Error("failed to get random quote", "error", err)
		return nil, err
	}
	return quote, nil
}
