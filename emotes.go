package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/bwmarrin/discordgo"
)

// Store keys in a slice for fast iteration during search
var emoteKeys []string

// LoadEmotes scans directories and populates the emote map.
func LoadEmotes() {
	loadedEmotes = make(map[string]EmoteInfo)
	emoteKeys = []string{} 

	for _, dir := range config.EmoteDirectories {
		sourceName := filepath.Base(dir)
		files, err := os.ReadDir(dir)
		if err != nil {
			log.Printf("Error reading emote directory %s: %v", dir, err)
			continue
		}
		for _, file := range files {
			if !file.IsDir() {
				fileName := file.Name()
				ext := filepath.Ext(fileName)
				originalName := strings.TrimSuffix(fileName, ext)

				// Create a unique key
				uniqueKey := fmt.Sprintf("%s-%s", strings.ToLower(originalName), sourceName)

				loadedEmotes[uniqueKey] = EmoteInfo{
					Filename:     fileName,
					Path:         filepath.Join(dir, fileName),
					Source:       sourceName,
					OriginalName: originalName,
				}


				emoteKeys = append(emoteKeys, uniqueKey)
			}
		}
	}
	log.Printf("Loaded %d emotes.", len(loadedEmotes))
}

// ReloadEmotes re-scans all emote directories.
func ReloadEmotes() {
	log.Println("Reloading emotes...")
	LoadEmotes()
}

// GetEmoteStats returns total emote counts.
func GetEmoteStats() (int, map[string]int) {
	sourceCount := make(map[string]int)
	for _, emote := range loadedEmotes {
		sourceCount[emote.Source]++
	}
	return len(loadedEmotes), sourceCount
}

//  Search Logic

type SearchResult struct {
	Key   string
	Score int
	Name  string
}

// FindBestMatches finds emotes containing the query and ranks them.
// Ranking: Exact Match > Starts With > Contains
func FindBestMatches(query string, limit int) []string {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return []string{}
	}

	var results []SearchResult

	for _, key := range emoteKeys {
		emote := loadedEmotes[key]
		nameLower := strings.ToLower(emote.OriginalName)


		if !strings.Contains(nameLower, query) {
			continue
		}


		score := 100

		if nameLower == query {

			score = 0
		} else if strings.HasPrefix(nameLower, query) {

			score = 10 + len(nameLower)
		} else {

			score = 50 + len(nameLower)
		}

		results = append(results, SearchResult{
			Key:   key,
			Score: score,
			Name:  emote.OriginalName,
		})
	}

	//  Sort by Score (ascending)
	sort.Slice(results, func(i, j int) bool {
		if results[i].Score == results[j].Score {
			return results[i].Name < results[j].Name 
		}
		return results[i].Score < results[j].Score
	})

	//  Extract top keys
	finalKeys := []string{}
	count := 0
	for _, res := range results {
		finalKeys = append(finalKeys, res.Key)
		count++
		if limit > 0 && count >= limit {
			break
		}
	}

	return finalKeys
}

// SearchEmotes is used by the /search-emote command
func SearchEmotes(query string) []string {
	keys := FindBestMatches(query, 50)
	var matches []string
	for _, key := range keys {
		if emote, ok := loadedEmotes[key]; ok {
			matches = append(matches, fmt.Sprintf("%s (%s)", emote.OriginalName, emote.Source))
		}
	}
	return matches
}

// GetEmoteSuggestions is used by Discord Autocomplete
func GetEmoteSuggestions(query string) []*discordgo.ApplicationCommandOptionChoice {
	keys := FindBestMatches(query, 25)
	choices := []*discordgo.ApplicationCommandOptionChoice{}

	for _, key := range keys {
		if emote, ok := loadedEmotes[key]; ok {
			choices = append(choices, &discordgo.ApplicationCommandOptionChoice{
				Name:  fmt.Sprintf("%s (%s)", emote.OriginalName, emote.Source),
				Value: key,
			})
		}
	}

	if len(choices) == 0 && query != "" {
		choices = append(choices, &discordgo.ApplicationCommandOptionChoice{
			Name:  fmt.Sprintf("No emotes found matching '%s'", query),
			Value: "not_found",
		})
	}
	return choices
}

// --- Webhook & Sending Logic (Unchanged) ---

func SendEmoteAsUserViaWebhook(s *discordgo.Session, i *discordgo.Interaction, uniqueKey string, replyToMessageID ...string) error {
	emote, exists := loadedEmotes[uniqueKey]
	if !exists {
		return fmt.Errorf("emote with key '%s' not found", uniqueKey)
	}

	file, err := os.Open(emote.Path)
	if err != nil {
		return err
	}
	defer file.Close()

	var user *discordgo.User
	if i.Member != nil {
		user = i.Member.User
	} else {
		user = i.User
	}


	if len(replyToMessageID) > 0 && replyToMessageID[0] != "" {
		targetMessageID := replyToMessageID[0]


		err := s.InteractionResponseDelete(i)
		if err != nil {
			log.Printf("Failed to delete interaction response: %v", err)
		}


		file.Seek(0, 0)

		log.Printf("Sending reply: channel=%s, target_msg=%s", i.ChannelID, targetMessageID)

		_, err = s.ChannelMessageSendComplex(i.ChannelID, &discordgo.MessageSend{
			Files: []*discordgo.File{{Name: emote.Filename, Reader: file}},
			Reference: &discordgo.MessageReference{
				MessageID: targetMessageID,
				ChannelID: i.ChannelID,
				GuildID:   i.GuildID,
			},
			AllowedMentions: &discordgo.MessageAllowedMentions{
				RepliedUser: false,
			},
		})

		if err != nil {
			log.Printf("Failed to send reply message: %v", err)
			return err
		}

		log.Printf("Successfully sent reply to message %s", targetMessageID)
		return nil
	}


	webhook, err := webhookManager.GetOrCreateWebhook(s, i.ChannelID)
	if err != nil {
		return err
	}

	params := &discordgo.WebhookParams{
		Username:  user.Username,
		AvatarURL: user.AvatarURL(""),
		Files:     []*discordgo.File{{Name: emote.Filename, Reader: file}},
	}

	_, err = s.WebhookExecute(webhook.ID, webhook.Token, true, params)
	return err
}

// FindEmoteByExactName finds an emote by exact case-sensitive name with directory priority
func FindEmoteByExactName(emoteName string) (EmoteInfo, bool) {

	for _, emote := range loadedEmotes {
		if emote.Source == "fors" && emote.OriginalName == emoteName {
			return emote, true
		}
	}


	for _, emote := range loadedEmotes {
		if emote.OriginalName == emoteName {
			return emote, true
		}
	}

	return EmoteInfo{}, false
}

// SendEmoteAsUserViaWebhookForMessage sends emote for regular message (not interaction)
func SendEmoteAsUserViaWebhookForMessage(s *discordgo.Session, m *discordgo.MessageCreate, emote EmoteInfo) error {
	file, err := os.Open(emote.Path)
	if err != nil {
		return err
	}
	defer file.Close()

	webhook, err := webhookManager.GetOrCreateWebhook(s, m.ChannelID)
	if err != nil {
		return err
	}

	params := &discordgo.WebhookParams{
		Username:  m.Author.Username,
		AvatarURL: m.Author.AvatarURL(""),
		Files:     []*discordgo.File{{Name: emote.Filename, Reader: file}},
	}

	_, err = s.WebhookExecute(webhook.ID, webhook.Token, true, params)
	return err
}
