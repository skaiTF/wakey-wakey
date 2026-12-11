package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/bwmarrin/discordgo"
)

func main() {
	if err := run(); err != nil {
		slog.Error("fatal", "err", err)
		os.Exit(1) 
	}
}

func run() error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}

	s, err := discordgo.New("Bot " + cfg.Token)
	if err != nil {
		return fmt.Errorf("creating session: %w", err)
	}

	s.Identify.Intents = discordgo.IntentsGuilds

	bot := NewBot(cfg)

	s.AddHandler(func(s *discordgo.Session, r *discordgo.Ready) {
		slog.Info("connected", "as", r.User.String(), "guilds", len(r.Guilds))
	})
	s.AddHandler(bot.onInteraction)

	if err := s.Open(); err != nil {
		return fmt.Errorf("opening gateway connection: %w", err)
	}
	defer s.Close() 

	if _, err := s.ApplicationCommandBulkOverwrite(s.State.User.ID, cfg.GuildID, commands); err != nil {
		return fmt.Errorf("registering commands: %w", err)
	}
	slog.Info("commands registered", "count", len(commands))

	// block until Ctrl+C (SIGINT) or `systemctl stop` (SIGTERM)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()

	slog.Info("shutting down")
	return nil
}