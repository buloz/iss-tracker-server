package wheretheiss

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

// roundTripFunc lets a plain function act as an http.RoundTripper, so tests
// can stub the transport without touching the network.
type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func stubHTTPClient(statusCode int, body string) *http.Client {
	return &http.Client{
		Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: statusCode,
				Body:       io.NopCloser(strings.NewReader(body)),
				Header:     make(http.Header),
			}, nil
		}),
	}
}

func TestClient_GetPosition_Success(t *testing.T) {
	body := `{"latitude":12.3,"longitude":45.6,"altitude":408.5,"velocity":27600.1,"visibility":"daylight","timestamp":1700000000}`
	client := NewClient("http://stub", stubHTTPClient(http.StatusOK, body))

	pos, err := client.GetPosition(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if pos.Latitude != 12.3 || pos.Longitude != 45.6 {
		t.Errorf("unexpected lat/long: %+v", pos)
	}
	if pos.Visibility != "daylight" {
		t.Errorf("unexpected visibility: %q", pos.Visibility)
	}
}

func TestClient_GetPosition_UpstreamErrorStatus(t *testing.T) {
	client := NewClient("http://stub", stubHTTPClient(http.StatusInternalServerError, ""))

	if _, err := client.GetPosition(context.Background()); err == nil {
		t.Fatal("expected an error for a non-200 upstream response, got nil")
	}
}

func TestClient_GetPosition_InvalidJSON(t *testing.T) {
	client := NewClient("http://stub", stubHTTPClient(http.StatusOK, "not json"))

	if _, err := client.GetPosition(context.Background()); err == nil {
		t.Fatal("expected a decode error, got nil")
	}
}
