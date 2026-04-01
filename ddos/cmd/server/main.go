package main

import (
	"context"
	"embed"
	"encoding/json"
	"io/fs"
	"log"
	"net/http"
	"sync/atomic"
	"time"
)

const (
	vulnerablePort = "18080"
	protectedPort  = "18081"
	dashboardPort  = "18090"
	protectedLimit = 4
	workDuration   = 200 * time.Millisecond
	handlerTimeout = 2 * time.Second
)

var (
	//go:embed web
	webFiles        embed.FS
	protectedSem    = make(chan struct{}, protectedLimit)
	protectedActive int32
)

type apiResponse struct {
	Server           string `json:"server"`
	Message          string `json:"message"`
	DurationMs       int64  `json:"duration_ms,omitempty"`
	Protected        bool   `json:"protected"`
	ActiveRequests   int32  `json:"active_requests,omitempty"`
	ConcurrencyLimit int    `json:"concurrency_limit,omitempty"`
	TimeoutEnabled   bool   `json:"timeout_enabled"`
	Timestamp        string `json:"timestamp"`
}

func main() {
	go func() {
		log.Printf("vulnerable server listening on http://localhost:%s", vulnerablePort)
		if err := startVulnerable(); err != nil {
			log.Fatal(err)
		}
	}()

	go func() {
		log.Printf("protected server listening on http://localhost:%s", protectedPort)
		if err := startProtected(); err != nil {
			log.Fatal(err)
		}
	}()

	log.Printf("dashboard listening on http://localhost:%s", dashboardPort)
	if err := startDashboard(); err != nil {
		log.Fatal(err)
	}
}

func startVulnerable() error {
	mux := http.NewServeMux()
	mux.HandleFunc("/", withCORS(vulnerableHandler))
	mux.HandleFunc("/health", withCORS(healthHandler("vulnerable", false)))

	return http.ListenAndServe(":"+vulnerablePort, mux)
}

func startProtected() error {
	mux := http.NewServeMux()
	mux.HandleFunc("/", withCORS(protectedHandler))
	mux.HandleFunc("/health", withCORS(healthHandler("protected", true)))

	server := &http.Server{
		Addr:              ":" + protectedPort,
		Handler:           mux,
		ReadTimeout:       3 * time.Second,
		ReadHeaderTimeout: 2 * time.Second,
		WriteTimeout:      3 * time.Second,
		IdleTimeout:       10 * time.Second,
	}

	return server.ListenAndServe()
}

func startDashboard() error {
	sub, err := fs.Sub(webFiles, "web")
	if err != nil {
		return err
	}

	fileServer := http.FileServer(http.FS(sub))
	mux := http.NewServeMux()
	mux.Handle("/", fileServer)

	return http.ListenAndServe(":"+dashboardPort, mux)
}

func healthHandler(name string, protected bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if handleOptions(w, r) {
			return
		}
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		writeJSON(w, http.StatusOK, apiResponse{
			Server:         name,
			Message:        "server is running",
			Protected:      protected,
			TimeoutEnabled: protected,
			Timestamp:      time.Now().Format(time.RFC3339),
		})
	}
}

func vulnerableHandler(w http.ResponseWriter, r *http.Request) {
	if handleOptions(w, r) {
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	start := time.Now()
	time.Sleep(workDuration)

	writeJSON(w, http.StatusOK, apiResponse{
		Server:         "vulnerable",
		Message:        "OK",
		DurationMs:     time.Since(start).Milliseconds(),
		Protected:      false,
		TimeoutEnabled: false,
		Timestamp:      time.Now().Format(time.RFC3339),
	})
}

func protectedHandler(w http.ResponseWriter, r *http.Request) {
	if handleOptions(w, r) {
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	select {
	case protectedSem <- struct{}{}:
		defer func() { <-protectedSem }()
	default:
		writeJSON(w, http.StatusServiceUnavailable, apiResponse{
			Server:           "protected",
			Message:          "server busy: concurrency limit reached",
			Protected:        true,
			ConcurrencyLimit: protectedLimit,
			TimeoutEnabled:   true,
			Timestamp:        time.Now().Format(time.RFC3339),
		})
		return
	}

	active := atomic.AddInt32(&protectedActive, 1)
	defer atomic.AddInt32(&protectedActive, -1)

	start := time.Now()
	ctx, cancel := context.WithTimeout(r.Context(), handlerTimeout)
	defer cancel()

	select {
	case <-time.After(workDuration):
		writeJSON(w, http.StatusOK, apiResponse{
			Server:           "protected",
			Message:          "OK",
			DurationMs:       time.Since(start).Milliseconds(),
			Protected:        true,
			ActiveRequests:   active,
			ConcurrencyLimit: protectedLimit,
			TimeoutEnabled:   true,
			Timestamp:        time.Now().Format(time.RFC3339),
		})
	case <-ctx.Done():
		writeJSON(w, http.StatusRequestTimeout, apiResponse{
			Server:           "protected",
			Message:          "timeout",
			Protected:        true,
			ActiveRequests:   active,
			ConcurrencyLimit: protectedLimit,
			TimeoutEnabled:   true,
			Timestamp:        time.Now().Format(time.RFC3339),
		})
	}
}

func withCORS(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		next(w, r)
	}
}

func handleOptions(w http.ResponseWriter, r *http.Request) bool {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return true
	}
	return false
}

func writeJSON(w http.ResponseWriter, status int, payload apiResponse) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
