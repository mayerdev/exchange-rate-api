package erapi

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Client struct {
	apiKey string
}

func NewClient(apiKey string) *Client {
	return &Client{apiKey: apiKey}
}

type ratesResponse struct {
	Result          string             `json:"result"`
	ErrorType       string             `json:"error-type"`
	ConversionRates map[string]float64 `json:"conversion_rates"`
}

func (c *Client) FetchRates() (map[string]float64, error) {
	url := fmt.Sprintf("https://v6.exchangerate-api.com/v6/%s/latest/USD", c.apiKey)

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("upstream unavailable: %w", err)
	}
	defer resp.Body.Close()

	var body ratesResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if body.Result != "success" {
		return nil, fmt.Errorf("api error: %s", body.ErrorType)
	}

	return body.ConversionRates, nil
}
