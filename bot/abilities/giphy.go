package gogoGadget

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

const giphySearchEndpoint = "https://api.giphy.com/v1/gifs/search"

// giphySearchResponse models the subset of the Giphy search API response we care about.
type giphySearchResponse struct {
	Data []struct {
		URL    string `json:"url"`
		Images struct {
			Original struct {
				URL string `json:"url"`
			} `json:"original"`
		} `json:"images"`
	} `json:"data"`
}

// SearchFirstGif searches Giphy for the given query and returns the URL of the
// first GIF found. It prefers the direct .gif (images.original) URL so Discord
// can embed/play it inline, falling back to the Giphy page URL.
func SearchFirstGif(apiKey, query string) (string, error) {
	if apiKey == "" {
		return "", fmt.Errorf("giphy: missing API key")
	}
	if query == "" {
		return "", fmt.Errorf("giphy: empty search query")
	}

	endpoint, err := url.Parse(giphySearchEndpoint)
	if err != nil {
		return "", fmt.Errorf("giphy: invalid endpoint: %w", err)
	}

	q := endpoint.Query()
	q.Set("api_key", apiKey)
	q.Set("q", query)
	q.Set("limit", "1")
	endpoint.RawQuery = q.Encode()

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(endpoint.String())
	if err != nil {
		return "", fmt.Errorf("giphy: request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("giphy: unexpected status %d", resp.StatusCode)
	}

	var parsed giphySearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return "", fmt.Errorf("giphy: decode response: %w", err)
	}

	if len(parsed.Data) == 0 {
		return "", fmt.Errorf("giphy: no gifs found for %q", query)
	}

	gif := parsed.Data[0]
	if gif.Images.Original.URL != "" {
		return gif.Images.Original.URL, nil
	}
	if gif.URL != "" {
		return gif.URL, nil
	}
	return "", fmt.Errorf("giphy: result had no usable url for %q", query)
}
