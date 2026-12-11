package main

import (
	"log/slog"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/skaiTF/wakey-wakey/internal/status"
	"github.com/skaiTF/wakey-wakey/internal/wol"
)

var adminOnly int64 = discordgo.PermissionAdministrator

var commands = []*discordgo.ApplicationCommand{
	{Name: "ping", Description: "Check the bot is alive", DefaultMemberPermissions: &adminOnly},
	{Name: "wake", Description: "Wake the Proxmox host", DefaultMemberPermissions: &adminOnly},
	{Name: "status", Description: "Check whether the Proxmox host is up", DefaultMemberPermissions: &adminOnly},
}

type handlerFunc func(s *discordgo.Session, i *discordgo.InteractionCreate)

type Bot struct {
	cfg      Config
	handlers map[string]handlerFunc
}

func NewBot(cfg Config) *Bot {
	b := &Bot{cfg: cfg} 
	b.handlers = map[string]handlerFunc{
		"ping":   b.handlePing, 
		"wake":   b.handleWake,
		"status": b.handleStatus,
	}
	return b
}

func (b *Bot) onInteraction(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if i.Type != discordgo.InteractionApplicationCommand {
		return
	}

	if userID(i) != b.cfg.OwnerID {
		reply(s, i, "You're not allowed to use this bot.")
		return
	}

	name := i.ApplicationCommandData().Name
	h, ok := b.handlers[name] 
	if !ok {
		reply(s, i, "Unknown command.")
		return
	}
	slog.Info("command", "name", name)
	h(s, i)
}

func userID(i *discordgo.InteractionCreate) string {
	if i.Member != nil && i.Member.User != nil {
		return i.Member.User.ID
	}
	if i.User != nil {
		return i.User.ID
	}
	return ""
}

func reply(s *discordgo.Session, i *discordgo.InteractionCreate, msg string) {
	err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: msg,
			Flags:   discordgo.MessageFlagsEphemeral,
		},
	})
	if err != nil {
		slog.Error("responding to interaction", "err", err)
	}
}

func deferReply(s *discordgo.Session, i *discordgo.InteractionCreate) error {
	return s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{Flags: discordgo.MessageFlagsEphemeral},
	})
}

func editReply(s *discordgo.Session, i *discordgo.InteractionCreate, msg string) {
	if _, err := s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{Content: &msg}); err != nil {
		slog.Error("editing interaction reply", "err", err)
	}
}


func (b *Bot) handlePing(s *discordgo.Session, i *discordgo.InteractionCreate) {
	reply(s, i, "pong 🏓")
}

func (b *Bot) handleWake(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if err := wol.Send(b.cfg.WOLMac, b.cfg.WOLBroadcast); err != nil {
		slog.Error("wake failed", "err", err)
		reply(s, i, "❌ Couldn't send the magic packet: "+err.Error())
		return
	}
	slog.Info("magic packet sent", "mac", b.cfg.WOLMac)
	reply(s, i, "📡 Magic packet sent. Proxmox takes about a minute to boot; check with /status.")
}

func (b *Bot) handleStatus(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if err := deferReply(s, i); err != nil {
		slog.Error("deferring status reply", "err", err)
		return
	}
	if err := status.CheckStatus(b.cfg.StatusAddr, 2*time.Second); err != nil {
		slog.Error("status failed", "err", err)
		editReply(s, i, "🔴 Proxmox is down: "+err.Error())
		return
	}
	editReply(s, i, "🟢 Proxmox is up")
}