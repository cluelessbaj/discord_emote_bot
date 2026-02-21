package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/bwmarrin/discordgo"
)

// Global variables
var (
	config         Config
	memoryStore    = NewMemoryStore()
	loadedEmotes   = make(map[string]EmoteInfo)
	httpClient     = createHTTPClient()
	webhookManager *WebhookManager
	// emoteTrie removed
)

func main() {
	// Initialize managers
	webhookManager = NewWebhookManager()
	// emoteTrie initialization removed

	// Load configuration from config.go
	LoadConfig()

	// Create Discord session
	dg, err := discordgo.New("Bot " + config.Token)
	if err != nil {
		log.Fatal("Error creating Discord session:", err)
	}

	// Register handlers
	dg.AddHandler(ready)
	dg.AddHandler(interactionCreate)
	dg.AddHandler(messageCreate) // For legacy ! commands and auto-emote

	// Set intents
	dg.Identify.Intents = discordgo.IntentsGuilds | discordgo.IntentsGuildMessages | discordgo.IntentMessageContent

	// Open connection
	err = dg.Open()
	if err != nil {
		log.Fatal("Error opening connection:", err)
	}
	defer dg.Close()

	// Load emotes and register application commands
	LoadEmotes()
	registerSlashCommands(dg)

	fmt.Println("🤖 Bot is now running! Press CTRL-C to exit.")

	// Wait for an interrupt signal to gracefully shut down.
	sc := make(chan os.Signal, 1)
	signal.Notify(sc, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	<-sc

	fmt.Println("Shutting down bot...")
}

func ready(s *discordgo.Session, r *discordgo.Ready) {
	log.Printf("✅ Logged in as %s", r.User.String())
	err := s.UpdateGameStatus(0, "Type /emote or right-click a message!")
	if err != nil {
		log.Printf("Error setting status: %v", err)
	}
}

// interactionCreate is the main router for all modern interactions.
func interactionCreate(s *discordgo.Session, i *discordgo.InteractionCreate) {
	switch i.Type {
	case discordgo.InteractionApplicationCommand:
		data := i.ApplicationCommandData()
		switch data.Name {
		case "emote", "search-emote":
			handleSlashCommand(s, i)
		case "Reply with Emote":
			handleMessageCommand(s, i)
		}
	case discordgo.InteractionApplicationCommandAutocomplete:
		handleEmoteAutocomplete(s, i)
	case discordgo.InteractionModalSubmit:
		handleModalSubmit(s, i)
	}
}

// messageCreate handles legacy prefix commands and auto-emote detection
func messageCreate(s *discordgo.Session, m *discordgo.MessageCreate) {
	if m.Author.ID == s.State.User.ID {
		return
	}

	// First check for legacy commands
	if strings.HasPrefix(m.Content, "!") {
		HandleLegacyCommand(s, m)
		return
	}

	// Auto-emote detection: if message is exactly an emote name
	messageContent := strings.TrimSpace(m.Content)
	if messageContent != "" {

		if emote, found := FindEmoteByExactName(messageContent); found {
			log.Printf("Auto-detected emote: %s from user %s", messageContent, m.Author.Username)
			

			err := SendEmoteAsUserViaWebhookForMessage(s, m, emote)
			if err != nil {
				log.Printf("Failed to send auto-emote: %v", err)

				file, err := os.Open(emote.Path)
				if err == nil {
					defer file.Close()
					s.ChannelMessageSendComplex(m.ChannelID, &discordgo.MessageSend{
						Content: fmt.Sprintf("**%s**:", m.Author.Username),
						Files:   []*discordgo.File{{Name: emote.Filename, Reader: file}},
					})
				}
			}
			return
		}
	}
}
