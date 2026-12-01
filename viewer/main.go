// viewer: shows the supervisor, live, how Envoy is load balancing.
//
// It reads Envoy's JSON access log (one JSON object per request), prints one
// readable line per request, and every few seconds prints a per-backend table.
//
// Two ways to run it (from the project root):
//
//	go run ./viewer -follow                                   (runs "docker compose logs" for you; works in PowerShell too)
//	docker compose logs -f --no-log-prefix envoy | go run ./viewer   (pipe mode, Linux/macOS/WSL)
//
// LEARN (Phase 4): bufio.Scanner, encoding/json, goroutines, channels,
// select, time.Ticker, maps of pointers, sort, os/exec, flag.
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"time"
)

// entry is one access-log line we care about.
// LEARN: a struct groups related fields, like a class without methods.
type entry struct {
	Backend    string
	Upstream   string
	Path       string
	User       string
	Status     string
	Flags      string
	DurationMs float64
}

// stats is the running total for one backend.
type stats struct {
	Count   int
	Errors  int
	TotalMs float64
}

// str turns any JSON value (string, number, null) into a string.
// LEARN: "any" is the empty interface: a box that can hold a value of any type.
func str(v any) string {
	if v == nil {
		return "-"
	}
	return fmt.Sprint(v)
}

// readLog parses lines from r and sends entries on out.
// It runs in its own goroutine (see main). When input ends it closes out,
// which tells the main loop "no more entries".
// LEARN: "chan<- entry" means this function may only SEND on the channel.
func readLog(r io.Reader, out chan<- entry) {
	defer close(out) // LEARN: defer runs when the function returns
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text()) // also strips Windows "\r"
		// Envoy's own startup logs are not JSON - skip them.
		// (If you forgot --no-log-prefix, the line starts with "envoy-1 | {...": cut the prefix.)
		if i := strings.Index(line, "{"); i > 0 {
			line = line[i:]
		}
		if !strings.HasPrefix(line, "{") {
			continue
		}
		// LEARN: decoding into a map handles both 200 and "200",
		// because Envoy versions differ in how they type JSON values.
		var m map[string]any
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			continue
		}
		// Envoy's startup log has a line "runtime: {}" - valid JSON, but not a request.
		// LEARN: "v, ok := m[k]" - ok is false when the key is missing from the map.
		if _, ok := m["status"]; !ok {
			continue
		}
		d, _ := strconv.ParseFloat(str(m["duration_ms"]), 64)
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
}

// printSummary prints the distribution table.
func printSummary(per map[string]*stats, total int) {
	// LEARN: map iteration order is random, so collect the keys and sort them.
	names := make([]string, 0, len(per))
	for n := range per {
		names = append(names, n)
	}
	sort.Strings(names)

	fmt.Printf("\n==== distribution after %d requests (%s) ====\n", total, time.Now().Format("15:04:05"))
	fmt.Printf("%-12s %7s %7s %8s %9s  %s\n", "BACKEND", "COUNT", "SHARE", "ERRORS", "AVG(ms)", "BAR")
	for _, n := range names {
		s := per[n]
		// LEARN: convert to float64 BEFORE dividing, or integer division gives 0.
		share := 100 * float64(s.Count) / float64(total)
		fmt.Printf("%-12s %7d %6.1f%% %8d %9.1f  %s\n",
			n, s.Count, share, s.Errors, s.TotalMs/float64(s.Count), strings.Repeat("#", int(share/2)))
	}
	fmt.Println()
}

// openInput decides where log lines come from: stdin, or "docker compose logs -f".
func openInput(follow bool, service string) io.Reader {
	if !follow {
		return os.Stdin
	}
	// LEARN: os/exec starts another program; we read its standard output.
	// --tail 0 = only NEW lines, so old requests don't pollute the demo.
	cmd := exec.Command("docker", "compose", "logs", "-f", "--no-log-prefix", "--tail", "0", service)
	out, err := cmd.StdoutPipe()
	if err != nil {
		log.Fatal(err)
	}
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		log.Fatalf("could not run docker compose (run the viewer from the project root): %v", err)
	}
	fmt.Fprintln(os.Stderr, "viewer: following 'docker compose logs' for", service, "- send some requests...")
	return out
}

func main() {
	// LEARN: flags give the program command-line options, e.g.  -every 10s
	every := flag.Duration("every", 5*time.Second, "how often to print the summary table")
	follow := flag.Bool("follow", false, "run 'docker compose logs -f' yourself instead of reading stdin")
	service := flag.String("service", "envoy", "compose service whose logs to follow")
	flag.Parse()

	// Producer: one goroutine reads + parses and sends entries on a channel.
	// LEARN: "go f()" runs f concurrently; channels connect goroutines safely.
	entries := make(chan entry, 100)
	go readLog(openInput(*follow, *service), entries)

	// Consumer: ONLY this loop touches per/total, so no mutex is needed.
	per := map[string]*stats{}
	total := 0
	tick := time.NewTicker(*every)
	defer tick.Stop()

	for {
		// LEARN: select waits on several channels and runs whichever is ready first.
		select {
		case e, ok := <-entries:
			if !ok { // channel closed = input ended
				if total > 0 {
					printSummary(per, total)
				}
				return
			}
			total++
			s := per[e.Backend]
			if s == nil { // first time we see this backend
				s = &stats{}
				per[e.Backend] = s
			}
			s.Count++
			s.TotalMs += e.DurationMs
			if !strings.HasPrefix(e.Status, "2") {
				s.Errors++
			}
			user := ""
			if e.User != "-" && e.User != "" {
				user = " user=" + e.User
			}
			flags := ""
			if e.Flags != "-" && e.Flags != "" {
				flags = " flags=" + e.Flags // e.g. UH = no healthy upstream, URX = retries exhausted
			}
			fmt.Printf("#%-5d %-6s -> %-10s (%s) status=%s %.0fms%s%s\n",
				total, e.Path, e.Backend, e.Upstream, e.Status, e.DurationMs, user, flags)
		case <-tick.C:
			if total > 0 {
				printSummary(per, total)
			}
		}
	}
}
