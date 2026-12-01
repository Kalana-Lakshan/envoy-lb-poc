# LB PoC: progress log
Env: OS=Windows 11  go=1.27.4  docker=29.9.2 (Rancher Desktop, dockerd/moby)  docker compose=v5.7.0  curl.exe=8.21.0  envoy image=envoyproxy/envoy:v1.40-latest
Deadline: Wednesday 2 Dec 2026

## Scope (decided 1 Dec)
Simplified the project to the essentials: 3 Go backends + stock Envoy + docker-compose.
- Kept: backend/ (minimal Go server + /health), envoy/envoy.yaml (round robin), envoy/weighted.yaml (5:3:1)
- Removed: scripts/ (curl load scripts), viewer/ (Go log viewer), the other 7 Envoy variants
  (least_request, random, ring_hash, maglev, health, outlier, resilient), go.work, .gitattributes.
  They are still in git history (commit 898fbe5) if needed later.
- Requests are sent with curl.exe by hand; the distribution is seen in each backend's own log
  (`docker compose logs -f backend1 backend2 backend3`) and in Envoy's `/clusters` counters.

## Checkpoints
- [x] Setup (Go, Rancher Desktop, curl.exe) - 30 Nov
- [ ] Backends: run, read main.go, explain, one change of my own
- [ ] Round robin: 1-2-3 pattern in backend logs, /clusters counters
- [ ] Weighted: 5:3:1 split observed and explained
- [ ] Demo rehearsed

## What works now (commands that succeed)
- see README.md "Run it"

## Results
| Config | Command | Expected | Observed | Explanation |
|--------|---------|----------|----------|-------------|
| envoy.yaml (round robin) | | | | |
| weighted.yaml | | | | |

## Open problems / errors (paste exact error text)
-

## Things I learned (one line each, in my own words)
-

## Next step
- Run README "Run it", read backend/main.go and envoy/envoy.yaml
