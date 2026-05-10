package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"

	"referral-bot/internal/bot"
	"referral-bot/internal/config"
	"referral-bot/internal/repository/postgres"
	"referral-bot/internal/service"
)

func main() {
	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := postgres.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	repo := postgres.New(pool)

	svc := service.New(repo, cfg.AdminTelegramIDs)

	if err := svc.SyncAdminRoles(ctx); err != nil {
		log.Fatal(err)
	}

	tgBot, err := bot.New(cfg.BotToken, svc)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("bot started")

	if err := tgBot.Run(ctx); err != nil {
		log.Println(err)
	}
}
