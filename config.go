package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Token   string
	GuildID string
	OwnerID string
	WOLMac       string
	WOLBroadcast string
	StatusAddr string
}

func loadConfig() (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Config{}, fmt.Errorf("reading .env: %w", err)
	}

	cfg := Config{
		Token:        os.Getenv("DISCORD_TOKEN"),
		GuildID:      os.Getenv("DISCORD_GUILD_ID"),
		OwnerID:      os.Getenv("DISCORD_OWNER_ID"),
		WOLMac:       os.Getenv("WOL_MAC"),
		WOLBroadcast: os.Getenv("WOL_BROADCAST"),
		StatusAddr: os.Getenv("STATUS_ADDR"),
	}
	if cfg.Token == "" || cfg.GuildID == "" || cfg.OwnerID == "" || cfg.WOLMac == "" || cfg.WOLBroadcast == "" {
		return Config{}, errors.New("DISCORD_TOKEN, DISCORD_GUILD_ID, DISCORD_OWNER_ID, WOL_MAC and WOL_BROADCAST must all be set")
	}
	return cfg, nil
}