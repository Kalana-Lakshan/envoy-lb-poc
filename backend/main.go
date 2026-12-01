// backend: a tiny HTTP service used to simulate one upstream behind Envoy.
// Run several copies with different NAME values to get several "backends".
//
// Run it alone (PowerShell, from the project root):
//
//	$env:NAME="backend-1"; $env:PORT="8081"; go run ./backend
//	curl.exe localhost:8081/
//
// LEARN (Phase 1): package main + func main, variables (:=), functions,
// error handling, structs + JSON tags, net/http handlers, closures,
// environment variables, and atomic counters.
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"sync/atomic"
	"time"
)

// reply is what every request to "/" gets back as JSON.
type reply struct {
	Backend  string `json:"backend"`
	Hostname string `json:"hostname"`
	Path     string `json:"path"`
	UserID   string `json:"user_id,omitempty"`
	Served   int64  `json:"served_count"`
	Time     string `json:"time"`
}

// getenv returns the env var or a default value.
func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	name := getenv("NAME", "backend-x")
	port := getenv("PORT", "8080")
	delayMs, err := strconv.Atoi(getenv("DELAY_MS", "0"))
	if err != nil {
		log.Fatalf("DELAY_MS must be a number: %v", err)
	}
	host, _ := os.Hostname()

	// LEARN: Go's HTTP server runs every request in its own goroutine, so many
	// handlers can run at the same time. A plain int++ would be a data race;
	// atomic types are safe to update concurrently.
	var served atomic.Int64 // safe to update from many goroutines
	var healthy atomic.Bool
	healthy.Store(true)

	// LEARN: a ServeMux maps URL patterns to handler functions.
	// "GET /health" (method + path) needs Go 1.22+; "/" matches everything else.
	mux := http.NewServeMux()

	// Envoy's active health checker will call this.
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		if !healthy.Load() {
			http.Error(w, "unhealthy", http.StatusServiceUnavailable)
			return
		}
		w.Write([]byte("ok"))
	})

	// Demo switches: make this backend fail / recover without stopping it.
	mux.HandleFunc("POST /admin/fail", func(w http.ResponseWriter, r *http.Request) {
		healthy.Store(false)
		log.Printf("[%s] now FAILING (health=503, requests=503)", name)
	})
	mux.HandleFunc("POST /admin/recover", func(w http.ResponseWriter, r *http.Request) {
		healthy.Store(true)
		log.Printf("[%s] RECOVERED", name)
	})

	// Every other path: the "business" endpoint.
	// LEARN: this func is a closure - it "captures" name, delayMs, served and
	// healthy from main(), so every request can use them.
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Backend", name) // Envoy can log this with %RESP(X-BACKEND)%
		if !healthy.Load() {
			http.Error(w, "backend failing", http.StatusServiceUnavailable)
			return
		}
		if delayMs > 0 {
			time.Sleep(time.Duration(delayMs) * time.Millisecond)
		}
		n := served.Add(1)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(reply{
			Backend:  name,
			Hostname: host,
			Path:     r.URL.Path,
			UserID:   r.Header.Get("X-User-Id"),
			Served:   n,
			Time:     time.Now().Format(time.RFC3339Nano),
		})
		log.Printf("[%s] #%d %s %s user=%q from=%s",
			name, n, r.Method, r.URL.Path, r.Header.Get("X-User-Id"), r.RemoteAddr)
	})

	log.Printf("[%s] listening on :%s (delay=%dms)", name, port, delayMs)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
