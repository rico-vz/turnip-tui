package turnipexchange

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const DefaultEndpoint = "https://api.turnip.exchange/islands/"

type islandsRequest struct {
	Islander string `json:"islander"`
	Category string `json:"category"`
}

type Client struct {
	httpClient *http.Client
	endpoint   string
}

func NewClient(timeout time.Duration, endpoint string) *Client {
	return &Client{
		httpClient: &http.Client{Timeout: timeout},
		endpoint:   endpoint,
	}
}

func (c *Client) FetchIslands(ctx context.Context) ([]Island, error) {
	payload := islandsRequest{
		Islander: "neither",
		Category: "turnips",
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("new request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")

	res, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("execute request: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(io.LimitReader(res.Body, 512))
		return nil, fmt.Errorf("unexpected status %d: %s", res.StatusCode, string(raw))
	}

	var decoded IslandsResponse
	if err := json.NewDecoder(res.Body).Decode(&decoded); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	if !decoded.Success {
		return nil, fmt.Errorf("api returned success=false: %s", decoded.Message)
	}
	return decoded.Islands, nil
}
