package httpadapter

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"iss-tracker-server/internal/core/domain"
)

type fakeUseCase struct {
	pos domain.Position
	err error
}

func (f *fakeUseCase) GetPosition(_ context.Context) (domain.Position, error) {
	return f.pos, f.err
}

func TestHandler_GetPosition_Success(t *testing.T) {
	handler := NewHandler(&fakeUseCase{pos: domain.Position{Latitude: 42}})

	req := httptest.NewRequest(http.MethodGet, "/api/iss/position", nil)
	rec := httptest.NewRecorder()

	handler.GetPosition(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	var got domain.Position
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("response is not valid JSON: %v", err)
	}
	if got.Latitude != 42 {
		t.Errorf("expected latitude 42, got %v", got.Latitude)
	}
}

func TestHandler_GetPosition_UpstreamFailure(t *testing.T) {
	handler := NewHandler(&fakeUseCase{err: errors.New("boom")})

	req := httptest.NewRequest(http.MethodGet, "/api/iss/position", nil)
	rec := httptest.NewRecorder()

	handler.GetPosition(rec, req)

	if rec.Code != http.StatusBadGateway {
		t.Fatalf("expected status 502, got %d", rec.Code)
	}
}

func TestHandler_HealthCheck(t *testing.T) {
	handler := NewHandler(&fakeUseCase{})

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()

	handler.HealthCheck(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
}
