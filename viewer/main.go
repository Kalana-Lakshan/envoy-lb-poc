// viewer: shows the supervisor, live, how Envoy is load balancing.
//
// It reads Envoy's JSON access log (one JSON object per request), prints one
// readable line per request, and every few seconds prints a per-backend table.
//
// Two ways to run it (from the project root):
//
//	go run ./viewer -follow                                   (runs "docker compose logs" for you; works in PowerShell too)
//	Get-Content sample.log | go run ./viewer                  (offline: read a saved log file)
//	docker compose logs --no-log-prefix envoy | go run ./viewer   (everything logged so far)
//
// Envoy BUFFERS access-log lines and writes them in batches, so a request can
// take a few seconds to show up. If lines seem "missing", wait and try again.
//
// DESIGN: two goroutines connected by a channel.
//
//	readLog goroutine  --(entry)-->  channel  -->  main loop (select) --> counts + prints
//	                                               time.Ticker -------^   (table every N s)
//
// Only the main loop touches the counters, so no mutex (lock) is needed.
//
// LEARN (Phase 4): bufio.Scanner, encoding/json, goroutines, channels,
// select, time.Ticker, maps of pointers, sort, os/exec, flag.
package main // a runnable program (see backend/main.go for the basics)

import (
	"bufio"         // read input line by line (Scanner)
	"encoding/json" // parse the JSON log lines
	"flag"          // command-line options like -follow and -every 2s
	"fmt"           // formatted printing (Printf)
	"io"            // io.Reader: "anything you can read bytes from" (stdin, a pipe, a file)
	"log"           // log.Fatal on errors
	"os"            // os.Stdin, os.Stderr
	"os/exec"       // start another program (docker compose logs)
	"sort"          // sort the backend names for a stable table
	"strconv"       // string -> number
	"strings"       // TrimSpace, HasPrefix, Repeat, ...
	"time"          // Ticker, Duration, Now
)

// entry is one access-log line we care about.
// LEARN: a struct groups related fields, like a class without methods.
type entry struct {
	Backend    string  // "backend-1" (from the X-Backend response header), or "(none)"
	Upstream   string  // "172.19.0.2:8080" = the host Envoy picked
	Path       string  // "/orders/1"
	User       string  // X-User-Id header, "-" if none
	Status     string  // "200", "503", ...
	Flags      string  // Envoy response flags, e.g. "UH" = no healthy upstream
	DurationMs float64 // how long the request took, in milliseconds
}

// stats is the running total for one backend.
type stats struct {
	Count   int     // requests seen
	Errors  int     // requests whose status did not start with "2"
	TotalMs float64 // sum of durations, to compute the average
}

// str turns any JSON value (string, number, null) into a string.
// LEARN: "any" is the empty interface: a box that can hold a value of any type.
func str(v any) string {
	if v == nil { // JSON null (e.g. "user": null when no X-User-Id was sent)
		return "-"
	}
	return fmt.Sprint(v) // 200 -> "200", "backend-1" -> "backend-1"
}

// readLog parses lines from r and sends entries on out.
// It runs in its own goroutine (see main). When input ends it closes out,
// which tells the main loop "no more entries".
// LEARN: "chan<- entry" means this function may only SEND on the channel.
func readLog(r io.Reader, out chan<- entry) {
	defer close(out)          // LEARN: defer runs when the function returns
	sc := bufio.NewScanner(r) // reads r one line at a time
	for sc.Scan() {           // Scan() returns false at the end of the input
		line := strings.TrimSpace(sc.Text()) // also strips Windows "\r"
		// Envoy's own startup logs are not JSON - skip them.
		// (If you forgot --no-log-prefix, the line starts with "envoy-1 | {...": cut the prefix.)
		if i := strings.Index(line, "{"); i > 0 {
			line = line[i:] // keep everything from the first "{"
		}
		if !strings.HasPrefix(line, "{") {
			continue // not JSON at all: go to the next line
		}
		// LEARN: decoding into a map handles both 200 and "200",
		// because Envoy versions differ in how they type JSON values.
		var m map[string]any
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			continue // broken JSON: skip it
		}
		// Envoy's startup log has a line "runtime: {}" - valid JSON, but not a request.
		// LEARN: "v, ok := m[k]" - ok is false when the key is missing from the map.
		if _, ok := m["status"]; !ok {
			continue
		}
		d, _ := strconv.ParseFloat(str(m["duration_ms"]), 64) // "12" -> 12.0 (0 if it fails)
		backend := str(m["backend"])
		if backend == "-" {
			backend = "(none)" // Envoy answered itself, e.g. 503 "no healthy upstream"
		}
		out <- entry{ // LEARN: "<-" sends a value into the channel
			Backend:    backend,
			Upstream:   str(m["upstream"]),
			Path:       str(m["path"]),
			User:       str(m["user"]),
			Status:     str(m["status"]),
			Flags:      str(m["flags"]),
			DurationMs: d,
		}
	}
	// Loop ended = input ended (or the docker compose process stopped).
	// The deferred close(out) runs now.
}

// printSummary prints the distribution table.
// per = backend name -> its stats; total = all requests seen.
func printSummary(per map[string]*stats, total int) {
	// LEARN: map iteration order is random, so collect the keys and sort them.
	names := make([]string, 0, len(per)) // empty slice with room for len(per) names
	for n := range per {
		names = append(names, n)
	}
	sort.Strings(names) // backend-1, backend-2, backend-3

	fmt.Printf("\n==== distribution after %d requests (%s) ====\n", total, time.Now().Format("15:04:05"))
	// %-12s = left-aligned in 12 characters, %7s = right-aligned in 7: makes columns line up.
	fmt.Printf("%-12s %7s %7s %8s %9s  %s\n", "BACKEND", "COUNT", "SHARE", "ERRORS", "AVG(ms)", "BAR")
	for _, n := range names { // "_" = we don't need the index
		s := per[n]
		// LEARN: convert to float64 BEFORE dividing, or integer division gives 0.
		share := 100 * float64(s.Count) / float64(total)
		fmt.Printf("%-12s %7d %6.1f%% %8d %9.1f  %s\n",
			// %6.1f = number with 1 decimal; %% = a literal "%"; the bar has one "#" per 2%.
			n, s.Count, share, s.Errors, s.TotalMs/float64(s.Count), strings.Repeat("#", int(share/2)))
	}
	fmt.Println()
}

// openInput decides where log lines come from: stdin, or "docker compose logs -f".
func openInput(follow bool, service string) io.Reader {
	if !follow {
		return os.Stdin // read whatever is piped in (Get-Content sample.log | ...)
	}
	// LEARN: os/exec starts another program; we read its standard output.
	// --tail 0 = only NEW lines, so old requests don't pollute the demo.
	cmd := exec.Command("docker", "compose", "logs", "-f", "--no-log-prefix", "--tail", "0", service)
	out, err := cmd.StdoutPipe() // a pipe: what docker prints, we can read
	if err != nil {
		log.Fatal(err)
	}
	cmd.Stderr = os.Stderr              // docker's error messages go straight to our terminal
	if err := cmd.Start(); err != nil { // Start = run it in the background (Run would wait)
		log.Fatalf("could not run docker compose (run the viewer from the project root): %v", err)
	}
	// Printed to stderr so it doesn't mix with the request lines on stdout.
	fmt.Fprintln(os.Stderr, "viewer: following 'docker compose logs' for", service, "- send some requests...")
	return out
}

func main() {
	// LEARN: flags give the program command-line options, e.g.  -every 10s
	// Each flag.X returns a POINTER; we read the value with *every, *follow, ...
	every := flag.Duration("every", 5*time.Second, "how often to print the summary table")
	follow := flag.Bool("follow", false, "run 'docker compose logs -f' yourself instead of reading stdin")
	service := flag.String("service", "envoy", "compose service whose logs to follow")
	flag.Parse() // read os.Args and fill in the flags

	// Producer: one goroutine reads + parses and sends entries on a channel.
	// LEARN: "go f()" runs f concurrently; channels connect goroutines safely.
	entries := make(chan entry, 100) // buffered: holds up to 100 entries waiting to be counted
	go readLog(openInput(*follow, *service), entries)

	// Consumer: ONLY this loop touches per/total, so no mutex is needed.
	per := map[string]*stats{} // backend name -> pointer to its stats (so we can update in place)
	total := 0
	tick := time.NewTicker(*every) // sends a value on tick.C every N seconds
	defer tick.Stop()              // stop the ticker when main returns

	for { // loop forever (until the input ends)
		// LEARN: select waits on several channels and runs whichever is ready first.
		select {
		case e, ok := <-entries: // a new request line arrived (or the channel was closed)
			if !ok { // channel closed = input ended
				if total > 0 {
					printSummary(per, total) // final table
				}
				return // exit the program
			}
			total++
			s := per[e.Backend]
			if s == nil { // first time we see this backend
				s = &stats{} // & = make a new stats and take its address (a pointer)
				per[e.Backend] = s
			}
			s.Count++
			s.TotalMs += e.DurationMs
			if !strings.HasPrefix(e.Status, "2") { // 2xx = success, everything else = error
				s.Errors++
			}
			// Optional parts of the output line: only shown when they have a value.
			user := ""
			if e.User != "-" && e.User != "" {
				user = " user=" + e.User
			}
			flags := ""
			if e.Flags != "-" && e.Flags != "" {
				flags = " flags=" + e.Flags // e.g. UH = no healthy upstream, URX = retries exhausted
			}
			// One line per request, e.g.  #12    /      -> backend-3  (172.19.0.4:8080) status=200 0ms
			fmt.Printf("#%-5d %-6s -> %-10s (%s) status=%s %.0fms%s%s\n",
				total, e.Path, e.Backend, e.Upstream, e.Status, e.DurationMs, user, flags)
		case <-tick.C: // the ticker fired: time for a table
			if total > 0 {
				printSummary(per, total)
			}
		}
	}
}
