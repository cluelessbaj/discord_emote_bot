package main

import (
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/joho/godotenv"
)

// Config holds all bot configuration properties.
type Config struct {
	Token            string   `json:"token"`
	EmoteDirectories []string `json:"emote_directories"`
	APIKeys          []APIKey `json:"api_keys"`
	CSEID            string   `json:"cse_id"`
}

type APIKey struct {
	Key  string `json:"key"`
	Name string `json:"name"`
}

type EmoteInfo struct {
	Filename     string
	Path         string
	Source       string
	OriginalName string
}

// LoadConfig initializes the configuration from environment variables.
func LoadConfig() {
	if err := godotenv.Load(); err != nil {
		log.Println("Note: No .env file found; utilizing system environment variables.")
	}

	token := os.Getenv("DISCORD_TOKEN")
	if token == "" {
		log.Fatal("Fatal: DISCORD_TOKEN is missing from the environment.")
	}

	primaryKey := os.Getenv("GOOGLE_API_KEY_PRIMARY")
	backupKey := os.Getenv("GOOGLE_API_KEY_BACKUP")
	cseID := os.Getenv("GOOGLE_CSE_ID")

	var apiKeys []APIKey
	if primaryKey != "" {
		apiKeys = append(apiKeys, APIKey{Key: primaryKey, Name: "Primary"})
	}
	if backupKey != "" {
		apiKeys = append(apiKeys, APIKey{Key: backupKey, Name: "Backup 1"})
	}

	// --- DYNAMIC EMOTE DIRECTORIES ---
	var emoteDirs []string
	envDirs := os.Getenv("EMOTE_DIRS")
	
	if envDirs == "" {
		// Sensible default for users cloning from GitHub
		log.Println("Note: EMOTE_DIRS not found in .env. Defaulting to ./emotes")
		emoteDirs = []string{"./emotes"}
	} else {
		// Split by comma and clean up any accidental spaces
		rawDirs := strings.Split(envDirs, ",")
		for _, dir := range rawDirs {
			cleanedDir := strings.TrimSpace(dir)
			if cleanedDir != "" {
				emoteDirs = append(emoteDirs, cleanedDir)
			}
		}
	}

	config = Config{
		Token:            token,
		EmoteDirectories: emoteDirs,
		APIKeys:          apiKeys,
		CSEID:            cseID,
	}
}

func registerSlashCommands(s *discordgo.Session) {
	commands := []*discordgo.ApplicationCommand{
		{
			Name:        "emote",
			Description: "Send an emote with autocomplete",
			Options: []*discordgo.ApplicationCommandOption{
				{Type: discordgo.ApplicationCommandOptionString, Name: "name", Description: "Name of the emote", Required: true, Autocomplete: true},
			},
		},
		{
			Name:        "search-emote",
			Description: "Search for emotes by name",
			Options: []*discordgo.ApplicationCommandOption{
				{Type: discordgo.ApplicationCommandOptionString, Name: "query", Description: "Search for emotes", Required: true, Autocomplete: true},
			},
		},
		{
			Name:        "redgifs",
			Description: "Search for a GIF on RedGifs",
			Options: []*discordgo.ApplicationCommandOption{
				{Type: discordgo.ApplicationCommandOptionString, Name: "query", Description: "Search term", Required: true},
			},
		},
		{
			Name: "Reply with Emote",
			Type: discordgo.MessageApplicationCommand,
		},
	}

	registeredCommands, err := s.ApplicationCommandBulkOverwrite(s.State.User.ID, "", commands)
	if err != nil {
		log.Fatalf("Failed to bulk overwrite commands: %v", err)
	}
	for _, cmd := range registeredCommands {
		log.Printf("Registered command: %s", cmd.Name)
	}
}

func createHTTPClient() *http.Client {
	return &http.Client{Timeout: 15 * time.Second}
}
