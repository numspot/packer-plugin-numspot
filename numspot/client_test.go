package numspot

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestNewNumspotClient(t *testing.T) {
	tokenResp := tokenResponse{
		AccessToken: "test-token",
		TokenType:   "Bearer",
		ExpiresIn:   3600,
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == TokenPath {
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(tokenResp); err != nil {
				t.Fatalf("failed to encode token response: %v", err)
			}
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	clientID := uuid.New()
	spaceID := uuid.New()

	client, err := NewNumspotClient(context.Background(),
		WithHost(server.URL),
		WithClientID(clientID.String()),
		WithClientSecret("test-secret"),
		WithSpaceID(spaceID.String()),
	)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if client == nil {
		t.Fatal("expected client, got nil")
	}

	if client.Client == nil {
		t.Fatal("expected ClientWithResponses, got nil")
	}

	if client.AccessTokenExpiration.Before(time.Now()) {
		t.Error("expected AccessTokenExpiration to be in the future")
	}
}

func TestTokenRefresh(t *testing.T) {
	callCount := 0
	tokenResp := tokenResponse{
		AccessToken: "test-token",
		TokenType:   "Bearer",
		ExpiresIn:   600,
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == TokenPath {
			callCount++
			w.Header().Set("Content-Type", "application/json")
			tokenResp.AccessToken = "test-token-" + string(rune('0'+callCount))
			if err := json.NewEncoder(w).Encode(tokenResp); err != nil {
				t.Fatalf("failed to encode token response: %v", err)
			}
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	clientID := uuid.New()
	spaceID := uuid.New()

	client, err := NewNumspotClient(context.Background(),
		WithHost(server.URL),
		WithClientID(clientID.String()),
		WithClientSecret("test-secret"),
		WithSpaceID(spaceID.String()),
	)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if callCount != 1 {
		t.Errorf("expected 1 token call, got %d", callCount)
	}

	client.tokenMutex.Lock()
	client.AccessTokenExpiration = time.Now().Add(-1 * time.Second)
	client.tokenMutex.Unlock()

	_, err = client.GetClient(context.Background())
	if err != nil {
		t.Fatalf("expected no error on GetClient, got: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 token calls (refresh), got %d", callCount)
	}
}

func TestInvalidClientID(t *testing.T) {
	_, err := NewNumspotClient(context.Background(),
		WithHost("https://test.local"),
		WithClientID("invalid-uuid"),
		WithClientSecret("test-secret"),
		WithSpaceID(uuid.New().String()),
	)

	if err == nil {
		t.Error("expected error for invalid client_id, got nil")
	}
}

func TestInvalidSpaceID(t *testing.T) {
	_, err := NewNumspotClient(context.Background(),
		WithHost("https://test.local"),
		WithClientID(uuid.New().String()),
		WithClientSecret("test-secret"),
		WithSpaceID("invalid-uuid"),
	)

	if err == nil {
		t.Error("expected error for invalid space_id, got nil")
	}
}

func TestAuthenticationFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == TokenPath {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	clientID := uuid.New()
	spaceID := uuid.New()

	_, err := NewNumspotClient(context.Background(),
		WithHost(server.URL),
		WithClientID(clientID.String()),
		WithClientSecret("wrong-secret"),
		WithSpaceID(spaceID.String()),
	)

	if err == nil {
		t.Error("expected error for authentication failure, got nil")
	}
}
