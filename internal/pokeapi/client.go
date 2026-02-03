package pokeapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

const baseURL = "https://pokeapi.co/api/v2/location-area"

type Client struct {
	httpClient *http.Client
}

func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *Client) ListLocation(pageURL *string) (LocationAreaListResponse, error) {

	url := baseURL + "?limit=20"
	if pageURL != nil {
		url = *pageURL
	}

	resp, err := c.httpClient.Get(url)
	if err != nil {
		return LocationAreaListResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return LocationAreaListResponse{}, fmt.Errorf("Unexpected status code: %d", resp.StatusCode)
	}

	var result LocationAreaListResponse

	err = json.NewDecoder(resp.Body).Decode(&result)
	if err != nil {
		return LocationAreaListResponse{}, err
	}

	return result, nil
}
