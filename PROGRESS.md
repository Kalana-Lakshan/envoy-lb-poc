# LB PoC: progress log
Env: OS=Windows 11  go=1.27.4  docker=29.9.2 (Rancher Desktop, dockerd/moby)  docker compose=v5.7.0  curl.exe=8.21.0  envoy image=envoyproxy/envoy:v1.40-latest
Deadline: Wednesday 2 Dec 2026

## Current setup
One Envoy, 6 Go backends, started with docker-compose.
- `/`       -> hello-1/2/3, round robin (cluster `hello` in `envoy/envoy.yaml`)
- `/orders` -> orders-1/2/3, weighted round robin 5:3:1 (cluster `orders` in `envoy/envoy.yaml`)

## Changes so far
- 1 Dec: simplified the project to backend/, envoy/ and docker-compose. Old extras
  (scripts, viewer, other Envoy configs) are in git history (commit 898fbe5).
- 2 Dec: added the `/orders` route with 3 new backends (orders1-3).
- 2 Dec: `/orders` uses weighted round robin; `envoy.yaml` loads that cluster from `weighted.yaml`.
- 2 Dec: renamed backend-1/2/3 to hello-1/2/3 and the cluster `backends` to `hello`.
- 2 Dec: moved the `orders` cluster into `envoy.yaml` (one config file) and deleted `weighted.yaml`.

## Checkpoints
- [x] Setup (Go, Rancher Desktop, curl.exe) - 30 Nov
- [x] `/orders` route with its own 3 backends - 2 Dec
- [ ] Backends: run, read main.go, explain, one change of my own
- [ ] Round robin on `/`: 1-2-3 pattern seen and explained
- [ ] Weighted on `/orders`: 5:3:1 split seen and explained
- [ ] Demo rehearsed

## Results
| Route | Command | Expected | Observed (2 Dec) |
|-------|---------|----------|------------------|
| `/` (round robin) | 6 x `curl.exe localhost:10000/hello` | hello-1, 2, 3, 1, 2, 3 | hello-1, 2, 3, 1, 2, 3 |
| `/orders` (weighted 5:3:1) | 9 x `curl.exe localhost:10000/orders` | orders-1 x5, orders-2 x3, orders-3 x1 | orders-1 x5, orders-2 x3, orders-3 x1 |

## Problems solved
- While `orders` was loaded from a separate file (weighted.yaml), Envoy needed two extra settings:
  `node:` (`node 'id' and 'cluster' are required`) and `validate_clusters: false`
  (`route: unknown cluster 'orders'`). With one file, neither is needed.

## Things I learned (one line each, in my own words)
-

## Next step
- Run README "Run it", read backend/main.go and envoy/envoy.yaml
