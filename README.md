# Envoy Load-Balancing PoC

Stock Envoy (`envoyproxy/envoy:v1.40-latest`) spreads requests over three small Go backends.
You send requests from the terminal and see in each backend's log which requests it received.

```
curl.exe  ->  Envoy :10000  ->  backend-1 / backend-2 / backend-3
```

| File | What it is |
|---|---|
| `backend/main.go` | A tiny Go web server. Replies `Hello from backend-N` and logs every request |
| `backend/Dockerfile` | How Docker builds the backend |
| `envoy/envoy.yaml` | Envoy config: **round robin** (1, 2, 3, 1, 2, 3 ...) |
| `envoy/weighted.yaml` | Envoy config: **weighted** round robin, 5:3:1 |
| `docker-compose.yaml` | Starts the 3 backends + Envoy |

## Requirements
Docker (Rancher Desktop with the `dockerd (moby)` engine) and `curl.exe` (built into Windows).
In PowerShell always type `curl.exe`, not `curl`.

## Run it (PowerShell, from this folder)

**Terminal 1** - start everything:
```powershell
docker compose up -d --build
```

**Terminal 2** - watch the backends' logs live (Ctrl+C to stop watching):
```powershell
docker compose logs -f backend1 backend2 backend3
```

**Terminal 1** - send requests:
```powershell
curl.exe localhost:10000/hello
```
Send it several times. The replies go `Hello from backend-1`, `-2`, `-3`, `-1` ... and in terminal 2
each backend logs the requests it received, for example `backend-2 received GET /hello`.

Send 9 requests at once:
```powershell
1..9 | ForEach-Object { curl.exe -s localhost:10000/req$_ }
```

See Envoy's per-backend request counters:
```powershell
curl.exe -s localhost:9901/clusters | findstr rq_total
```

## Switch to weighted load balancing
```powershell
$env:ENVOY_CONFIG="weighted.yaml"; docker compose up -d --force-recreate envoy
```
Now 9 requests go 5 / 3 / 1 to backend-1 / 2 / 3. Back to round robin:
```powershell
$env:ENVOY_CONFIG=""; docker compose up -d --force-recreate envoy
```

## Stop everything
```powershell
docker compose down
```

## Check an Envoy config before running it
```powershell
docker run --rm -v "${PWD}\envoy:/cfg:ro" envoyproxy/envoy:v1.40-latest --mode validate -c /cfg/envoy.yaml
```

## Troubleshooting
| Symptom | Fix |
|---|---|
| `curl` prints a PowerShell object | use `curl.exe` |
| Changed `main.go` but nothing changed | `docker compose up -d --build` (rebuilds the image) |
| Changed an Envoy YAML but nothing changed | `docker compose up -d --force-recreate envoy` |
| `no healthy upstream` | backends not running: `docker compose ps` |
| Envoy container exits | `docker compose logs envoy`, and run the validate command above |
