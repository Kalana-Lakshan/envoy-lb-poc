# Envoy Load-Balancing PoC

Stock Envoy (`envoyproxy/envoy:v1.40-latest`, not the Choreo Labs build) load-balances curl traffic across three
simulated Go backends. A small Go viewer turns Envoy's access log into a live, per-backend table, so a supervisor
can *see* the load balancing happen.

```
 curl / scripts  ──►  Envoy :10000  ──►  backend-1 / backend-2 / backend-3   (Go, Phase 1)
                      (envoy.yaml)        
                          │ JSON access log (1 line per request)
                          ▼
                     Go viewer  ──►  live lines + distribution table           (Go, Phase 4)
```

| Folder / file | Phase | What it is |
|---|---|---|
| `backend/main.go` | 1 | One Go HTTP service. Run 3 times with different `NAME`s = 3 backends |
| `envoy/envoy.yaml` | 2 | **The deliverable**: listener → route → cluster (round robin) → 3 endpoints, JSON access log |
| `envoy/variants/*.yaml` | 3 | Same file with one change each: weighted, least request, random, ring hash, maglev, health checks, outlier detection, retries |
| `docker-compose.yaml` | 2 | Runs everything with one command |
| `scripts/*.ps1` / `*.sh` | 2–3 | curl-based "users" (PowerShell for Windows, .sh for Git Bash/WSL) |
| `viewer/main.go` | 4 | Reads Envoy's access log, prints per-request lines + a distribution table |
| `PROGRESS.md` | all | Your hand-off log for new chat sessions |

---

## 0. Prerequisites (Windows) — do this first

1. **Go** (done): `go version` → 1.22 or newer.
2. **Docker Desktop** with the WSL 2 backend: https://docs.docker.com/desktop/setup/install/windows-install/
   Start it, then check: `docker version` and `docker compose version`.
   *Envoy is only shipped as Linux images, so Docker is required.*
3. **curl.exe** ships with Windows 10/11: `curl.exe --version` (7.84+ needed for `%header{...}` in the scripts).
4. PowerShell scripts blocked? Run once per terminal: `Set-ExecutionPolicy -Scope Process Bypass`
5. Open the folder in VS Code and install the **Go** extension (hover = docs, red squiggles = errors).

> In PowerShell, `curl` is an alias for `Invoke-WebRequest`. Always type **`curl.exe`**.

## Quick start (all commands from this folder)

```powershell
docker compose up --build            # terminal 1: builds the backends, starts 3 backends + Envoy
go run ./viewer -follow              # terminal 2: live viewer
.\scripts\load.ps1 -N 30             # terminal 3: 30 requests -> watch terminal 2
curl.exe localhost:9901/clusters     # Envoy admin: per-host counters and health
```

Check the Envoy config before running it (catches YAML mistakes in 1 second):
```powershell
docker run --rm -v "${PWD}\envoy:/cfg:ro" envoyproxy/envoy:v1.40-latest --mode validate -c /cfg/envoy.yaml
docker run --rm -v "${PWD}\envoy:/cfg:ro" envoyproxy/envoy:v1.40-latest --mode validate -c /cfg/variants/health.yaml
```

---

## The 3-day plan (deadline: Wednesday)

The code is complete. Your job is to **run each piece, read it in the order below, and be able to explain it**.
Do the checkpoint before moving on. Read the linked page only when you hit the concept.

### Day 1 (Mon afternoon) — Phase 0 + 1: Go backends · ~3 h

1. Install Docker Desktop (it downloads in the background while you work on Go).
2. Run one backend without Docker:
   ```powershell
   $env:NAME="backend-1"; $env:PORT="8081"; go run ./backend
   ```
   In another terminal: `curl.exe -i localhost:8081/hello` (see the `X-Backend` header and JSON body).
   Try: `curl.exe -X POST localhost:8081/admin/fail`, then `curl.exe -i localhost:8081/health` → 503.
   Then `curl.exe -X POST localhost:8081/admin/recover`.
3. Read `backend/main.go` top to bottom. Every `LEARN:` comment marks a concept. Links (5 min each):
   [Tour of Go basics](https://go.dev/tour/basics/1) ·
   [HTTP server](https://gobyexample.com/http-server) ·
   [Structs](https://gobyexample.com/structs) · [JSON](https://gobyexample.com/json) ·
   [Closures](https://gobyexample.com/closures) · [Env vars](https://gobyexample.com/environment-variables) ·
   [Atomic counters](https://gobyexample.com/atomic-counters) ·
   [Go 1.22 routing](https://go.dev/blog/routing-enhancements)
4. **Make one change yourself**: e.g. add `"version": "v1"` to the JSON reply, or log the request's `User-Agent`.

**Checkpoint:** you can answer — why `atomic.Int64` instead of `int`? What does the closure capture?
Why must headers be set before the body is written? What do `NAME`, `PORT`, `DELAY_MS` do?

### Day 2 (Tue) — Phase 2 + 3: Envoy · ~6 h

**Morning — Phase 2 (round robin).**
1. Read the [Envoy request flow](https://www.envoyproxy.io/docs/envoy/latest/intro/life_of_a_request) (skim; 15 min)
   and the [static config quick start](https://www.envoyproxy.io/docs/envoy/latest/start/quick-start/configuration-static).
2. Read `envoy/envoy.yaml` with this map in mind:
   `listeners` (port 10000) → `http_connection_manager` → `route_config` (`/` → cluster `backends`)
   → `http_filters: router` → `clusters: backends` → `lb_policy` → `load_assignment` (3 endpoints).
   `access_log` writes one JSON line per request — `upstream` = the host the load balancer picked.
3. `docker compose up --build`, then `.\scripts\load.ps1 -N 9` → expect backend-1,2,3,1,2,3,1,2,3.
4. `docker compose logs envoy` → see the JSON lines. `curl.exe localhost:9901/clusters | findstr rq_total`.
5. **Threading experiment**: in `docker-compose.yaml` change `--concurrency 1` → `4`, then
   `docker compose up -d --force-recreate envoy` and send 12 requests. The order is no longer a clean 1-2-3.
   Why? Each worker thread has its **own** load-balancer state and each new curl connection may land on a different
   worker ([threading model](https://www.envoyproxy.io/docs/envoy/latest/intro/arch_overview/intro/threading_model)).
   Set it back to 1.

**Afternoon — Phase 3 (one variant at a time).** First read
[Supported load balancers](https://www.envoyproxy.io/docs/envoy/latest/intro/arch_overview/upstream/load_balancing/load_balancers) (15 min).
Compare each variant with the base: `git diff --no-index envoy/envoy.yaml envoy/variants/weighted.yaml`
(or VS Code: right-click → *Select for Compare*). Switch variant (PowerShell):

```powershell
$env:ENVOY_CONFIG="variants/weighted.yaml"; docker compose up -d --force-recreate envoy
```

| Variant | Run | Expect | Explain |
|---|---|---|---|
| `envoy.yaml` | `.\scripts\load.ps1 -N 30` | exactly 10/10/10, in order | Round robin: each host in turn |
| `weighted.yaml` | `.\scripts\load.ps1 -N 90` | ~50 / 30 / 10 | `load_balancing_weight` 5:3:1 — canary-style splits |
| `least_request.yaml` | first `$env:BACKEND3_DELAY_MS="300"; docker compose up -d --force-recreate backend3`, then `.\scripts\load.ps1 -N 90 -Parallel 10`. Repeat with `envoy.yaml` to compare | backend-3 gets clearly fewer than with round robin | Power of two choices: pick 2 random hosts, use the one with fewer active requests. Needs **parallel** load — sequentially every host has 0 active requests |
| `random.yaml` | `.\scripts\load.ps1 -N 90` twice | ~30 each, different every run | Uniform random |
| `ring_hash.yaml` / `maglev.yaml` | `.\scripts\sticky.ps1` | each user always on the same backend | Consistent hashing on `x-user-id` (`hash_policy` in the route). Then `docker compose stop backend2` + run again: only backend-2's users move. `docker compose start backend2` after |
| `health.yaml` | terminal A: `.\scripts\loop.ps1`; terminal B: `curl.exe -X POST localhost:8082/admin/fail` … later `/admin/recover` | backend-2 disappears within ~4 s, comes back after recover. `curl.exe localhost:9901/clusters \| findstr health_flags` shows `/failed_active_hc` | Active health checks: Envoy probes `/health` every 2 s; 2 failures = unhealthy |
| `outlier.yaml` | same as health | backend-2 ejected after 3 errors; `/failed_outlier_check` | Passive: learns from real traffic, no probing |
| `resilient.yaml` | same as health | users see almost no 503s | Health checks + outlier detection + `retry_policy` (retry on another host) |
| `health.yaml`, fail **2 of 3** | fail backend-2 **and** backend-3 | traffic still goes to all 3! | **Panic threshold**: < 50 % healthy → Envoy assumes health checking is broken and ignores it ([doc](https://www.envoyproxy.io/docs/envoy/latest/intro/arch_overview/upstream/load_balancing/panic_threshold)) |

Reset after Phase 3: `$env:ENVOY_CONFIG=""; $env:BACKEND3_DELAY_MS=""; docker compose up -d --force-recreate`

**Checkpoint:** for every row you can say what you expected, what you saw, and why. Write it in `PROGRESS.md`.

### Day 3 (Wed) — Phase 4: the viewer + demo rehearsal · ~4 h

1. Run it: `go run ./viewer -follow` while `.\scripts\load.ps1 -N 60` runs. Switch to `weighted.yaml` and watch the
   shares change. (`-every 2s` refreshes the table faster.)
2. Read `viewer/main.go` in this order: `main()` → `openInput()` → `readLog()` → the `select` loop → `printSummary()`.
   The design: one goroutine reads + parses lines and sends them on a channel; the main loop is the only code that
   touches the map, so no mutex is needed. A `time.Ticker` triggers the table.
   Links: [Line filters](https://gobyexample.com/line-filters) · [Goroutines](https://gobyexample.com/goroutines) ·
   [Channels](https://gobyexample.com/channels) · [Closing channels](https://gobyexample.com/closing-channels) ·
   [Select](https://gobyexample.com/select) · [Tickers](https://gobyexample.com/tickers) ·
   [Maps](https://gobyexample.com/maps) · [Sorting](https://gobyexample.com/sorting) ·
   [Exec'ing processes](https://gobyexample.com/spawning-processes) · [Flags](https://gobyexample.com/command-line-flags)
3. Offline practice (no Docker needed): `docker compose logs --no-log-prefix envoy > sample.log`, then
   `Get-Content sample.log | go run ./viewer`.
4. **Make one change yourself**: e.g. print a `user=` column in the table, or highlight non-2xx lines.
5. Rehearse the demo below twice.

**Checkpoint:** you can explain goroutine vs channel vs select, why the map needs no lock, and why
`float64(count)/float64(total)` instead of `count/total`.

---

## 10-minute supervisor demo

| # | Do | Say |
|---|---|---|
| 1 | Show `envoy/envoy.yaml` | "Stock Envoy, ~60 lines: listener → route → cluster. The cluster's `lb_policy` decides which backend." |
| 2 | `go run ./viewer -follow` + `.\scripts\load.ps1 -N 30` | Round robin 1-2-3; `--concurrency 1` and why |
| 3 | `weighted.yaml` + `-N 90` | 5:3:1 traffic split, like a canary release |
| 4 | `least_request.yaml`, slow backend-3, `-Parallel 10` | Slow backend automatically gets less traffic |
| 5 | `ring_hash.yaml` + `sticky.ps1` | Sticky sessions by user id |
| 6 | `health.yaml` + `loop.ps1` + `/admin/fail` | Failover in ~4 s; recovery; `localhost:9901/clusters` |
| 7 | (optional) fail 2 of 3 | Panic threshold |
| 8 | Wrap-up | "The Gateway Controller builds these same Cluster objects in Go and pushes them over xDS — that's the next step (Phase 5)." |

## Useful Envoy admin URLs (http://localhost:9901)

- `/clusters` — per-host `rq_total`, `health_flags`, weights
- `/stats?filter=cluster.backends.upstream_rq` — request counters
- `/config_dump` — the config Envoy is actually running
- `/help` — everything else

## Troubleshooting

| Symptom | Fix |
|---|---|
| `curl` prints a PowerShell object | use `curl.exe` |
| scripts "cannot be loaded" | `Set-ExecutionPolicy -Scope Process Bypass` |
| `-> ` with no backend name in script output | your curl.exe is older than 7.84; use `.\scripts\sticky.ps1` style (`Invoke-RestMethod`) or update curl |
| port already in use | something else uses 8081-8083/9901/10000; stop it or change the left side of `ports:` |
| 503 with `flags=UH` | no healthy upstream: backends still starting, stopped, or failing |
| Envoy container exits | `docker compose logs envoy` and run the validate command above |
| viewer shows nothing | run it from this folder; is Envoy up? send a request; try `docker compose logs envoy` |
| `go: cannot find main module` | run `go run ./backend` / `./viewer` from this folder (the `go.work` file lives here) |
| backend change not visible in Docker | `docker compose up --build` (rebuilds the image) |

## What was tested

The Go code was compiled (`go vet`, `go build`) and smoke-tested; the viewer was fed sample Envoy log lines.
The YAML files were syntax-checked but not run against Envoy (no Docker there) — run the validate commands above first.
