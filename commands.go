package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/bwmarrin/discordgo"
)


func handleSlashCommand(s *discordgo.Session, i *discordgo.InteractionCreate) {
	switch i.ApplicationCommandData().Name {
	case "emote":
		handleSlashEmote(s, i)
	case "search-emote":
		handleSearchEmote(s, i)
	case "redgifs":
		handleSlashRedGifs(s, i)
	}
}

func handleMessageCommand(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if i.ApplicationCommandData().Name == "Reply with Emote" {
		handleReplyWithEmote(s, i)
	}
}

func handleModalSubmit(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if strings.HasPrefix(i.ModalSubmitData().CustomID, "reply_modal_") {
		handleReplyModalSubmit(s, i)
	}
}

// --- Autocomplete Handler ---

func handleEmoteAutocomplete(s *discordgo.Session, i *discordgo.InteractionCreate) {
	var query string
	for _, option := range i.ApplicationCommandData().Options {
		if option.Focused {
			query = strings.ToLower(option.StringValue())
			break
		}
	}
	choices := GetEmoteSuggestions(query)
	s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionApplicationCommandAutocompleteResult,
		Data: &discordgo.InteractionResponseData{Choices: choices},
	})
}

// --- Specific Interaction Handlers ---

func handleSlashRedGifs(s *discordgo.Session, i *discordgo.InteractionCreate) {
	options := i.ApplicationCommandData().Options
	if len(options) == 0 {
		s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{Content: "❌ Error: Please provide a query.", Flags: discordgo.MessageFlagsEphemeral},
		})
		return
	}
	query := strings.TrimSpace(options[0].StringValue())

	err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
	})
	if err != nil {
		log.Printf("Failed to defer redgifs response: %v", err)
		return
	}

	link, err := SearchRedGifs(query)
	if err != nil {
		errMsg := err.Error()
		if len(errMsg) > 1800 {
			errMsg = errMsg[:1800] + "... (truncated)"
		}
		s.FollowupMessageCreate(i.Interaction, true, &discordgo.WebhookParams{
			Content: fmt.Sprintf("❌ API Error: %s", errMsg),
		})
		return
	}

	if link == "" {
		s.FollowupMessageCreate(i.Interaction, true, &discordgo.WebhookParams{
			Content: fmt.Sprintf("😔 No results found for **%s**", query),
		})
		return
	}

	s.FollowupMessageCreate(i.Interaction, true, &discordgo.WebhookParams{
		Content: fmt.Sprintf("🔎 **%s**\n%s", query, link),
	})
}

func handleSlashEmote(s *discordgo.Session, i *discordgo.InteractionCreate) {
	options := i.ApplicationCommandData().Options
	if len(options) == 0 {
		return
	}
	emoteKey := strings.TrimSpace(options[0].StringValue())
	
	if emoteKey == "not_found" {
		s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{Content: "❌ Emote not found.", Flags: discordgo.MessageFlagsEphemeral},
		})
		return
	}

	s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{Flags: discordgo.MessageFlagsEphemeral},
	})

	err := SendEmoteAsUserViaWebhook(s, i.Interaction, emoteKey)
	if err != nil {
		log.Printf("Failed to send emote: %v", err)
		s.FollowupMessageCreate(i.Interaction, true, &discordgo.WebhookParams{
			Content: "Sorry, an error occurred.",
			Flags:   discordgo.MessageFlagsEphemeral,
		})
		return
	}
	
	err = s.InteractionResponseDelete(i.Interaction)
	if err != nil {
		log.Printf("Failed to delete interaction response: %v", err)
	}
}

func handleSearchEmote(s *discordgo.Session, i *discordgo.InteractionCreate) {
	options := i.ApplicationCommandData().Options
	if len(options) == 0 {
		return
	}
	
	query := strings.ToLower(strings.TrimSpace(options[0].StringValue()))
	var response string

	var foundEmote *EmoteInfo
	for key, emote := range loadedEmotes {
		if key == query || strings.ToLower(emote.OriginalName) == query {
			foundEmote = &emote
			break
		}
	}

	if foundEmote != nil {
		response = fmt.Sprintf("🔍 Found exact match from autocomplete:\n**%s** (Source: %s)", foundEmote.OriginalName, foundEmote.Source)
	} else {
		matches := SearchEmotes(query)
		if len(matches) == 0 {
			response = fmt.Sprintf("❌ No emotes found matching: **%s**", query)
		} else {
			if len(matches) > 50 {
				matches = matches[:50]
				response = fmt.Sprintf("🔍 Found matches for **%s**:\n%s\n...and %d more.", query, strings.Join(matches, "\n"), len(matches)-50)
			} else {
				response = fmt.Sprintf("🔍 Found matches for **%s**:\n%s", query, strings.Join(matches, "\n"))
			}
		}
	}

	s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{Content: response},
	})
}

func handleReplyWithEmote(s *discordgo.Session, i *discordgo.InteractionCreate) {
	targetMessageID := i.ApplicationCommandData().TargetID
	
	s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseModal,
		Data: &discordgo.InteractionResponseData{
			CustomID: "reply_modal_" + targetMessageID,
			Title:    "Reply with Emote",
			Components: []discordgo.MessageComponent{
				discordgo.ActionsRow{Components: []discordgo.MessageComponent{
					discordgo.TextInput{
						CustomID:    "emote_name_input",
						Label:       "Emote Name", 
						Style:       discordgo.TextInputShort,
						Placeholder: "Start typing an emote name...", 
						Required:    true,
					},
				}},
			},
		},
	})
}

func handleReplyModalSubmit(s *discordgo.Session, i *discordgo.InteractionCreate) {
	data := i.ModalSubmitData()
	targetMessageID := strings.TrimPrefix(data.CustomID, "reply_modal_")
	emoteQuery := strings.TrimSpace(data.Components[0].(*discordgo.ActionsRow).Components[0].(*discordgo.TextInput).Value)
	
	matchingKeys := FindBestMatches(emoteQuery, 1)

	if len(matchingKeys) == 0 {
		s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: fmt.Sprintf("❌ Could not find an emote matching '%s'.", emoteQuery),
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
		return
	}
	emoteKey := matchingKeys[0]

	s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{Flags: discordgo.MessageFlagsEphemeral},
	})

	err := SendEmoteAsUserViaWebhook(s, i.Interaction, emoteKey, targetMessageID)
	if err != nil {
		s.FollowupMessageCreate(i.Interaction, true, &discordgo.WebhookParams{
			Content: "Sorry, an error occurred while replying.",
			Flags:   discordgo.MessageFlagsEphemeral,
		})
		return
	}
	
	err = s.InteractionResponseDelete(i.Interaction)
	if err != nil {
		log.Printf("Failed to delete interaction response: %v", err)
	}
}

// --- Legacy Prefix Command Handler ---

func HandleLegacyCommand(s *discordgo.Session, m *discordgo.MessageCreate) {
	content := m.Content
	
	if strings.HasPrefix(content, "!image") {
		parts := strings.Fields(m.Content)
		if len(parts) < 2 {
			s.ChannelMessageSend(m.ChannelID, "Usage: !fent <keyword>")
			return
		}
		keyword := strings.Join(parts[1:], " ")
		s.ChannelMessageSend(m.ChannelID, fmt.Sprintf("🔍 Searching for **%s**...", keyword))
		go DoFentSearch(s, m.ChannelID, keyword)

	} else if strings.HasPrefix(content, "!reload") {
		ReloadEmotes()
		count, _ := GetEmoteStats()
		s.ChannelMessageSend(m.ChannelID, fmt.Sprintf("🔄 Reloaded %d emotes.", count))

	} else if strings.HasPrefix(content, "!goon") {
		parts := strings.Fields(m.Content)
		if len(parts) < 2 {
			s.ChannelMessageSend(m.ChannelID, "Usage: !goon <keyword>")
			return
		}
		keyword := strings.Join(parts[1:], " ")

		link, err := SearchRedGifs(keyword)
		if err != nil {
			s.ChannelMessageSend(m.ChannelID, fmt.Sprintf("❌ API Error: %v", err))
			return
		}
		if link == "" {
			s.ChannelMessageSend(m.ChannelID, fmt.Sprintf("😔 No results found for **%s**", keyword))
			return
		}
		
		s.ChannelMessageSend(m.ChannelID, fmt.Sprintf("🔎 **%s**\n%s", keyword, link))
	}
}
