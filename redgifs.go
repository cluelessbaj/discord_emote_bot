package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"net/url"
	"strings"
)

type RGAuthResponse struct {
	Token string `json:"token"`
}

type RGGif struct {
	ID string `json:"id"`
}

type RGSearchResponse struct {
	Gifs []RGGif `json:"gifs"`
}

var rgToken string

func getRedGifsToken() (string, error) {
	req, err := http.NewRequest("GET", "https://api.redgifs.com/v2/auth/temporary", nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64)")

	resp, err := httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var auth RGAuthResponse
	if err := json.NewDecoder(resp.Body).Decode(&auth); err != nil {
		return "", err
	}
	return auth.Token, nil
}

// Helper function to handle the API calls
func fetchGifs(searchURL string) ([]RGGif, error) {
	req, _ := http.NewRequest("GET", searchURL, nil)
	req.Header.Set("Authorization", "Bearer "+rgToken)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64)")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == 401 {
		return nil, fmt.Errorf("unauthorized")
	}

	var searchResp RGSearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&searchResp); err != nil {
		return nil, err
	}
	return searchResp.Gifs, nil
}

// SearchRedGifs uses a dual-pass logic to get highly relevant, randomized results
func SearchRedGifs(query string) (string, error) {
	if rgToken == "" {
		token, err := getRedGifsToken()
		if err != nil {
			return "", fmt.Errorf("auth error: %v", err)
		}
		rgToken = token
	}

	queryLower := strings.ToLower(strings.TrimSpace(query))
	

	tagsParam := strings.ReplaceAll(queryLower, " ", ",")


	searchURL := fmt.Sprintf("https://api.redgifs.com/v2/gifs/search?search_text=%s&tags=%s&count=80&order=top", 
		url.QueryEscape(queryLower), url.QueryEscape(tagsParam))
	
	gifs, err := fetchGifs(searchURL)
	

	if err != nil && err.Error() == "unauthorized" {
		rgToken = ""
		return SearchRedGifs(query) 
	}

	// ATTEMPT 2: Fallback to basic text search if the strict tag returns 0 results
	if len(gifs) == 0 {
		searchURL = fmt.Sprintf("https://api.redgifs.com/v2/gifs/search?search_text=%s&count=80&order=top", 
			url.QueryEscape(queryLower))
		gifs, _ = fetchGifs(searchURL)
	}

	if len(gifs) == 0 {
		return "", nil // Properly handles 0 results
	}

	var validLinks []string
	var unseenLinks []string
	memoryKey := "goon_" + queryLower

	// Extract the IDs and check memory
	for _, gif := range gifs {
		if gif.ID == "" {
			continue
		}
		link := "https://redgifs.com/watch/" + gif.ID
		validLinks = append(validLinks, link)


		if !memoryStore.IsInMemory(memoryKey, link) {
			unseenLinks = append(unseenLinks, link)
		}
	}

	if len(validLinks) == 0 {
		return "", nil
	}

	var chosenLink string
	if len(unseenLinks) > 0 {

		chosenLink = unseenLinks[rand.Intn(len(unseenLinks))]
	} else {

		chosenLink = validLinks[rand.Intn(len(validLinks))]
	}

	// Add the chosen link to memory so we don't repeat it immediately
	memoryStore.Add(memoryKey, chosenLink, chosenLink)

	return chosenLink, nil
}
