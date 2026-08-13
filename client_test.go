package moynalog

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newTestServer(t *testing.T, tokenSequence []string, incomeStatus int) (*httptest.Server, *int) {
	t.Helper()

	authCalls := 0
	mux := http.NewServeMux()
	mux.HandleFunc("/auth/lkfl", func(w http.ResponseWriter, r *http.Request) {
		token := tokenSequence[authCalls]
		if authCalls < len(tokenSequence)-1 {
			authCalls++
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(AuthResponse{Token: token})
	})
	mux.HandleFunc("/income", func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if auth == "Bearer expired" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.WriteHeader(incomeStatus)
		if incomeStatus == http.StatusOK || incomeStatus == http.StatusCreated {
			_ = json.NewEncoder(w).Encode(CreateIncomeResponse{ID: "123", Status: "OK"})
		}
	})

	return httptest.NewServer(mux), &authCalls
}

func TestNewClient_AuthenticatesOnCreate(t *testing.T) {
	srv, _ := newTestServer(t, []string{"valid"}, http.StatusOK)
	defer srv.Close()

	c, err := NewClient(srv.URL, "user", "pass", "")
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}
	if c.token.Load().(string) != "valid" {
		t.Fatalf("expected token to be stored, got %q", c.token.Load())
	}
}

func TestCreateIncome_Success(t *testing.T) {
	srv, _ := newTestServer(t, []string{"valid"}, http.StatusCreated)
	defer srv.Close()

	c, err := NewClient(srv.URL, "user", "pass", "")
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}

	resp, err := c.CreateIncome(context.Background(), 100.50, "test service")
	if err != nil {
		t.Fatalf("CreateIncome failed: %v", err)
	}
	if resp.ID != "123" {
		t.Fatalf("expected ID 123, got %q", resp.ID)
	}
}

func TestCreateIncome_ReauthOnExpiredToken(t *testing.T) {
	srv, _ := newTestServer(t, []string{"expired", "valid"}, http.StatusCreated)
	defer srv.Close()

	c, err := NewClient(srv.URL, "user", "pass", "")
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}

	resp, err := c.CreateIncome(context.Background(), 50, "reauth test")
	if err != nil {
		t.Fatalf("CreateIncome failed after reauth: %v", err)
	}
	if resp.ID != "123" {
		t.Fatalf("expected ID 123, got %q", resp.ID)
	}
}

func TestNewClient_InvalidProxyURL(t *testing.T) {
	_, err := NewClient("http://example.com", "user", "pass", "://bad-proxy")
	if err == nil {
		t.Fatal("expected error for invalid proxy URL")
	}
}

func TestNewClient_DefaultBaseURL(t *testing.T) {
	srv, _ := newTestServer(t, []string{"valid"}, http.StatusOK)
	defer srv.Close()

	c, err := NewClient(srv.URL, "user", "pass", "")
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}
	if c.baseURL != srv.URL {
		t.Fatalf("expected baseURL %q, got %q", srv.URL, c.baseURL)
	}
}
