// backend: a tiny HTTP service used to simulate one upstream behind Envoy.
// Run several copies with different NAME values to get several "backends".
//
// Run it alone (PowerShell, from the project root):
//
//	$env:NAME="backend-1"; $env:PORT="8091"; go run ./backend
//	curl.exe localhost:8091/
//
// (8091, not 8081: the Docker backends already use 8081-8083 on Windows.)
//
// LEARN (Phase 1): package main + func main, variables (:=), functions,
// error handling, structs + JSON tags, net/http handlers, closures,
// environment variables, and atomic counters.

// Every Go file starts with "package <name>". "package main" is special:
// it means "this is a program you can run", not a library. Go starts
// running a "package main" program at its func main().
package main

// import lists the packages (libraries) this file uses.
// All of these come with Go itself (the "standard library"): nothing to download.
import (
	"encoding/json" // turn Go structs into JSON text (and back)
	"log"           // print log lines with a timestamp; log.Fatal prints + exits
	"net/http"      // HTTP server (and client) - the heart of this program
	"os"            // talk to the operating system: env vars, hostname
	"strconv"       // convert strings <-> numbers ("300" -> 300)
	"sync/atomic"   // counters/flags that are safe to change from many goroutines
	"time"          // sleeping, durations, timestamps
)

// reply is what every request to "/" gets back as JSON.
// A struct is a named group of fields (like a class with data but no methods).
// The text in backticks is a "struct tag": it tells encoding/json what name
// to use for the field in the JSON output. Field names start with a capital
// letter because only exported (capitalised) fields are visible to encoding/json.
type reply struct {
	Backend  string `json:"backend"`           // which backend answered, e.g. "backend-2"
	Hostname string `json:"hostname"`          // container ID in Docker, PC name when run natively
	Path     string `json:"path"`              // the URL path that was requested, e.g. "/orders/1"
	UserID   string `json:"user_id,omitempty"` // X-User-Id header; "omitempty" = leave out of JSON if empty
	Served   int64  `json:"served_count"`      // how many "/" requests this backend has served so far
	Time     string `json:"time"`              // when the reply was made
}

// getenv returns the env var or a default value.
// key = the variable's name ("PORT"), def = the fallback ("8080").
// ("default" is a reserved word in Go, so the parameter is called def.)
func getenv(key, def string) string {
	// "if <short statement>; <condition>": v only exists inside this if.
	// os.Getenv returns "" when the variable is not set.
	if v := os.Getenv(key); v != "" {
		return v // the variable is set: use it
	}
	return def // not set (or empty): use the default
}

// main is where the program starts.
func main() {
	// --- 1. Read the settings. Docker Compose sets these per container. ---
	// ":=" declares a new variable and infers its type (string here).
	name := getenv("NAME", "backend-x") // the name we report in X-Backend and the JSON
	port := getenv("PORT", "8080")      // the port we listen on
	// strconv.Atoi = "ASCII to integer". Go functions often return TWO values:
	// the result and an error. err is nil when everything went fine.
	delayMs, err := strconv.Atoi(getenv("DELAY_MS", "0"))
	if err != nil {
		// e.g. DELAY_MS=abc. log.Fatalf prints the message and exits with code 1.
		log.Fatalf("DELAY_MS must be a number: %v", err)
	}
	// "_" throws away the second return value (the error) - we don't care if this fails.
	host, _ := os.Hostname()

	// --- 2. Shared state, used by every request. ---
	// LEARN: Go's HTTP server runs every request in its own goroutine, so many
	// handlers can run at the same time. A plain int++ would be a data race;
	// atomic types are safe to update concurrently.
	var served atomic.Int64 // safe to update from many goroutines
	var healthy atomic.Bool // the on/off switch used by /admin/fail and /admin/recover
	healthy.Store(true)     // start healthy

	// --- 3. The router. ---
	// LEARN: a ServeMux maps URL patterns to handler functions.
	// "GET /health" (method + path) needs Go 1.22+; "/" matches everything else.
	mux := http.NewServeMux()

	// Envoy's active health checker will call this.
	// A handler always gets two things:
	//   w = the ResponseWriter, where we write our reply
	//   r = the Request, with method, path, headers...
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		if !healthy.Load() { // Load() reads the atomic bool
			// http.Error writes a status code + a short text body. 503 = Service Unavailable.
			http.Error(w, "unhealthy", http.StatusServiceUnavailable)
			return // stop here
		}
		w.Write([]byte("ok")) // status 200 is the default when we write a body
	})

	// Demo switches: make this backend fail / recover without stopping it.
	// Only POST is accepted (Go 1.22 pattern), so a plain browser GET won't trigger it.
	mux.HandleFunc("POST /admin/fail", func(w http.ResponseWriter, r *http.Request) {
		healthy.Store(false) // from now on /health and / return 503
		log.Printf("[%s] now FAILING (health=503, requests=503)", name)
	})
	mux.HandleFunc("POST /admin/recover", func(w http.ResponseWriter, r *http.Request) {
		healthy.Store(true) // back to normal
		log.Printf("[%s] RECOVERED", name)
	})

	// Every other path: the "business" endpoint.
	// LEARN: this func is a closure - it "captures" name, delayMs, served and
	// healthy from main(), so every request can use them.
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Headers must be set BEFORE the body is written: once the first byte of
		// the body goes out, the headers have already been sent.
		w.Header().Set("X-Backend", name) // Envoy can log this with %RESP(X-BACKEND)%
		if !healthy.Load() {
			http.Error(w, "backend failing", http.StatusServiceUnavailable)
			return
		}
		if delayMs > 0 {
			// Simulate a slow server (used by the least_request demo).
			// time.Duration(300) * time.Millisecond = 300ms.
			time.Sleep(time.Duration(delayMs) * time.Millisecond)
		}
		n := served.Add(1) // add 1 atomically and get the new value
		w.Header().Set("Content-Type", "application/json")
		// Build a reply struct and encode it as JSON straight into the response.
		json.NewEncoder(w).Encode(reply{
			Backend:  name,
			Hostname: host,
			Path:     r.URL.Path,
			UserID:   r.Header.Get("X-User-Id"), // "" if the header was not sent
			Served:   n,
			Time:     time.Now().Format(time.RFC3339Nano), // e.g. 2026-11-30T10:18:04.82Z
		})
		// One log line per request. %q prints the string in quotes, %s as-is.
		// r.RemoteAddr = who connected to us: Envoy's IP when behind Envoy.
		log.Printf("[%s] #%d %s %s user=%q from=%s",
			name, n, r.Method, r.URL.Path, r.Header.Get("X-User-Id"), r.RemoteAddr)
	})

	// --- 4. Start the server. ---
	log.Printf("[%s] listening on :%s (delay=%dms)", name, port, delayMs)
	// ListenAndServe opens the port and serves requests FOREVER (it blocks).
	// It only returns if something goes wrong (e.g. port already in use);
	// log.Fatal then prints that error and exits.
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
