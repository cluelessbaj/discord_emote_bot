package main

import (
	"log"
	"sync"

	"github.com/bwmarrin/discordgo"
)

// WebhookManager stores and manages webhooks per channel.
type WebhookManager struct {
	webhooks map[string]*discordgo.Webhook
	mutex    sync.RWMutex
}

// NewWebhookManager creates a new WebhookManager.
func NewWebhookManager() *WebhookManager {
	return &WebhookManager{
		webhooks: make(map[string]*discordgo.Webhook),
	}
}

// GetOrCreateWebhook retrieves an existing webhook or creates a new one.
func (m *WebhookManager) GetOrCreateWebhook(s *discordgo.Session, channelID string) (*discordgo.Webhook, error) {
	// Check our in-memory cache first for speed.
	m.mutex.RLock()
	webhook, exists := m.webhooks[channelID]
	m.mutex.RUnlock()
	if exists {
		return webhook, nil
	}

	m.mutex.Lock()
	defer m.mutex.Unlock()


	if webhook, exists = m.webhooks[channelID]; exists {
		return webhook, nil
	}

	// Fetch all webhooks in the channel to find one we already own from a previous session.
	channelWebhooks, err := s.ChannelWebhooks(channelID)
	if err != nil {
		log.Printf("Error fetching channel webhooks for %s: %v", channelID, err)
		return nil, err
	}

	for _, wh := range channelWebhooks {

		if wh.User != nil && wh.User.ID == s.State.User.ID {
			log.Printf("Found and reused existing webhook for channel %s", channelID)
			m.webhooks[channelID] = wh // Add to cache for future requests.
			return wh, nil
		}
	}

	// If no existing webhook is found, create a new one.
	log.Printf("No existing webhook found for channel %s. Creating a new one.", channelID)
	newWebhook, err := s.WebhookCreate(channelID, "Bot Emote Sender", "")
	if err != nil {
		log.Printf("Error creating new webhook for channel %s: %v", channelID, err)
		return nil, err
	}

	m.webhooks[channelID] = newWebhook // Add the new webhook to the cache.
	return newWebhook, nil
}
