package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	. "github.com/isaathajunior/pokedex/internal/pokecache"
)

const baseURL = "https://pokeapi.co/api/v2/location-area"

type Client struct {
	httpClient *http.Client
	cache      *Cache
}

func NewClient(timeout, cacheInterval time.Duration) *Client {
	return &Client{
		cache: NewCache(cacheInterval),
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

func (c *Client) ListLocation(pageURL *string) (LocationAreaListResponse, error) {

	url := baseURL + "?limit=20"
	if pageURL != nil {
		url = *pageURL
	}

	// Check cache first
	if data, ok := c.cache.Get(url); ok {
		locationResp := LocationAreaListResponse{}
		if err := json.Unmarshal(data, &locationResp); err != nil {
			return LocationAreaListResponse{}, err
		}
		return locationResp, nil
	}

	resp, err := c.httpClient.Get(url)
	if err != nil {
		return LocationAreaListResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return LocationAreaListResponse{}, fmt.Errorf("Unexpected status code: %d", resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return LocationAreaListResponse{}, err
	}

	var result LocationAreaListResponse
	if err := json.Unmarshal(data, &result); err != nil {
		return LocationAreaListResponse{}, err
	}

	// Store in cache
	c.cache.Add(url, data)

	return result, nil
}
