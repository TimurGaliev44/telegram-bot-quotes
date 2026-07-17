package main

import (
	"context"
	"log/slog"
	"os"
	"telegram-bot-quotes/internal/core/adapters"
	"telegram-bot-quotes/internal/core/services"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()

	token := os.Getenv("TOKEN")
	baseURL := os.Getenv("BASE_URL")
	if token == "" {
		panic("TOKEN environment variable not set")
	}
	if baseURL == "" {
		panic("BASE_URL environment variable not set")
	}

	quoteAdapter := adapters.NewQuoteAdapter(baseURL)
	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		panic("Failed to create new bot: " + err.Error())
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	telegramAdapter := adapters.NewTelegramAdapter(bot)

	fetcher := services.NewFetchQuoteAPI(quoteAdapter, logger)

	bot.Debug = true
	updateConfig := tgbotapi.NewUpdate(0)
	updateConfig.Timeout = 30

	updates := bot.GetUpdatesChan(updateConfig)

	sendQuoteService := services.NewSendQuoteService(fetcher, telegramAdapter, logger)

	for update := range updates {
		if update.Message == nil {
			continue
		}
		switch update.Message.Command() {
		case "quote":
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			if err := sendQuoteService.SendRandomQuote(ctx, update.Message.Chat.ID); err != nil {
				_, err := bot.Send(tgbotapi.NewMessage(update.Message.Chat.ID, "Произошла непредвиденная ошибка, попробуйте позже"))
				if err != nil {
					logger.Error("failed to send error notification", "error", err)
				}
			}
			cancel()
		}
	}

}
