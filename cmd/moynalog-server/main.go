// Command moynalog-server is a small standalone HTTP wrapper around the
// moynalog client. It exposes a single endpoint to create receipts (доход)
// in "Мой налог" without embedding the client in a larger Go program.
//
// Configuration is read from environment variables:
//
//	MOYNALOG_USERNAME   - login (required)
//	MOYNALOG_PASSWORD   - password (required)
//	MOYNALOG_URL        - API base URL (default: moynalog.DefaultBaseURL)
//	MOYNALOG_PROXY_URL  - optional HTTP/HTTPS/SOCKS5 proxy URL
//	LISTEN_ADDR         - address to listen on (default: ":8080")
package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/tesum/moynalog"
)

type createIncomeRequest struct {
	Amount  float64 `json:"amount"`
	Comment string  `json:"comment"`
}

type errorResponse struct {
	Error string `json:"error"`
}

// version is set at build time via -ldflags "-X main.version=...".
var version = "dev"

func main() {
	log.Printf("moynalog-server version %s", version)

	username := os.Getenv("MOYNALOG_USERNAME")
	password := os.Getenv("MOYNALOG_PASSWORD")
	if username == "" || password == "" {
		log.Fatal("MOYNALOG_USERNAME and MOYNALOG_PASSWORD are required")
	}

	baseURL := os.Getenv("MOYNALOG_URL")
	proxyURL := os.Getenv("MOYNALOG_PROXY_URL")

	listenAddr := os.Getenv("LISTEN_ADDR")
	if listenAddr == "" {
		listenAddr = ":8080"
	}

	client, err := moynalog.NewClient(baseURL, username, password, proxyURL)
	if err != nil {
		log.Fatalf("failed to create moynalog client: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", handleHealthz)
	mux.HandleFunc("/income", handleCreateIncome(client))

	server := &http.Server{
		Addr:         listenAddr,
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serveErr := make(chan error, 1)
	go func() {
		log.Printf("moynalog-server listening on %s", listenAddr)
		serveErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serveErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	case <-ctx.Done():
		log.Print("shutting down...")
		stop()

		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Fatalf("graceful shutdown failed: %v", err)
		}
		log.Print("shutdown complete")
	}
}

func handleHealthz(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok", "version": version})
}

func handleCreateIncome(client *moynalog.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}

		var req createIncomeRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid JSON body")
			return
		}
		if req.Amount <= 0 {
			writeError(w, http.StatusBadRequest, "amount must be positive")
			return
		}
		if req.Comment == "" {
			writeError(w, http.StatusBadRequest, "comment is required")
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		defer cancel()

		income, err := client.CreateIncome(ctx, req.Amount, req.Comment)
		if err != nil {
			status := http.StatusBadGateway
			switch {
			case errors.Is(err, moynalog.ErrAuth):
				status = http.StatusUnauthorized
			case errors.Is(err, moynalog.ErrClient):
				status = http.StatusBadRequest
			}
			writeError(w, status, err.Error())
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(income)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(errorResponse{Error: message})
}
