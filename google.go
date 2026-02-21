package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/bwmarrin/discordgo"
)

type GoogleSearchResponse struct {
	Items []struct {
		Link        string `json:"link"`
		DisplayLink string `json:"displayLink"`
		Image       struct {
			ContextLink string `json:"contextLink"`
		} `json:"image"`
	} `json:"items"`
}

// BlockedDomains for Google search.
var blockedDomains = map[string]bool{
	"instagram.com": true, "www.instagram.com": true, "cdninstagram.com": true,
	"tiktok.com": true, "www.tiktok.com": true, "tiktokcdn.com": true,
	"twitter.com": true, "x.com": true, "pbs.twimg.com": true,
	"facebook.com": true, "fbcdn.net": true,
}

func GoogleImageSearch(keyword string, apiKey APIKey) (*GoogleSearchResponse, error) {
	searchURL := "https://www.googleapis.com/customsearch/v1"
	params := url.Values{}
	params.Add("key", apiKey.Key)
	params.Add("cx", config.CSEID)
	params.Add("q", keyword)
	params.Add("num", "10")
	params.Add("searchType", "image")
	params.Add("safe", "off")

	req, _ := http.NewRequest("GET", searchURL+"?"+params.Encode(), nil)
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result GoogleSearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return &result, nil
}

func DownloadImageData(imageURL string) ([]byte, error) {
	resp, err := httpClient.Get(imageURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("download failed: status %d", resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

func IsBlockedDomain(imageURL string) bool {
	parsed, err := url.Parse(imageURL)
	if err != nil {
		return true
	}
	hostname := strings.ToLower(parsed.Hostname())
	for blocked := range blockedDomains {
		if strings.Contains(hostname, blocked) {
			return true
		}
	}
	return false
}

func DoFentSearch(s *discordgo.Session, channelID, keyword string) {
	var result *GoogleSearchResponse
	var usedAPIKey APIKey
	var err error

	for _, apiKey := range config.APIKeys {
		result, err = GoogleImageSearch(keyword, apiKey)
		if err == nil && result != nil && len(result.Items) > 0 {
			usedAPIKey = apiKey
			break
		}
	}

	if result == nil || len(result.Items) == 0 {
		s.ChannelMessageSend(channelID, fmt.Sprintf("No results found for '%s'", keyword))
		return
	}

	for _, item := range result.Items {
		if memoryStore.IsInMemory(keyword, item.Link) {
			continue
		}
		if IsBlockedDomain(item.Link) {
			continue // Simple skip for now
		}

		embed := &discordgo.MessageEmbed{
			Title: fmt.Sprintf("Image for: %s", keyword),
			Color: 0x0099FF,
			Image: &discordgo.MessageEmbedImage{URL: item.Link},
			Footer: &discordgo.MessageEmbedFooter{Text: fmt.Sprintf("Source: %s | Key: %s", item.DisplayLink, usedAPIKey.Name)},
		}
		if _, err := s.ChannelMessageSendEmbed(channelID, embed); err == nil {
			memoryStore.Add(keyword, item.Link, item.Image.ContextLink)
			return
		}
	}
	s.ChannelMessageSend(channelID, fmt.Sprintf("All images for '%s' failed to load or were duplicates.", keyword))
}
