// Package wheretheiss adapts the wheretheiss.at public API to the
// out.PositionProvider port.
package wheretheiss

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"iss-tracker-server/internal/core/domain"
)

const defaultBaseURL = "https://api.wheretheiss.at/v1/satellites/25544"

type apiResponse struct {
	Latitude   float64 `json:"latitude"`
	Longitude  float64 `json:"longitude"`
	Altitude   float64 `json:"altitude"`
	Velocity   float64 `json:"velocity"`
	Visibility string  `json:"visibility"`
	Timestamp  int64   `json:"timestamp"`
}

// Client implements out.PositionProvider by calling the wheretheiss.at API.
type Client struct {
	baseURL    string
	httpClient *http.Client
}

// NewClient builds a Client. An empty baseURL defaults to the real
// wheretheiss.at endpoint; a nil httpClient defaults to http.DefaultClient.
// Both are overridable so tests can stub the transport instead of hitting
// the network.
func NewClient(baseURL string, httpClient *http.Client) *Client {
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	return &Client{baseURL: baseURL, httpClient: httpClient}
}

func (c *Client) GetPosition(ctx context.Context) (domain.Position, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL, nil)
	if err != nil {
		return domain.Position{}, fmt.Errorf("wheretheiss: build request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return domain.Position{}, fmt.Errorf("wheretheiss: request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return domain.Position{}, fmt.Errorf("wheretheiss: unexpected status %d", resp.StatusCode)
	}

	var body apiResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return domain.Position{}, fmt.Errorf("wheretheiss: decode response: %w", err)
	}

	return domain.Position{
		Latitude:    body.Latitude,
		Longitude:   body.Longitude,
		AltitudeKM:  body.Altitude,
		VelocityKPH: body.Velocity,
		Visibility:  body.Visibility,
		Timestamp:   time.Unix(body.Timestamp, 0).UTC(),
	}, nil
}
