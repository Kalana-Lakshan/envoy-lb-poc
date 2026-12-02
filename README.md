# Envoy Load-Balancing PoC

Stock Envoy (`envoyproxy/envoy:v1.40-latest`) spreads requests over small Go backends.
You send requests from the terminal and see in each backend's log which requests it received.

```
curl.exe  ->  Envoy :10000  ->  /orders  ->  orders-1 / orders-2 / orders-3     (weighted 5:3:1)
                            ->  /        ->  backend-1 / backend-2 / backend-3  (round robin)
```

# How a Request Travels Through the Load Balancer

This walks through what happens when you run:

```powershell
curl.exe http://localhost:10000/hello
```

## The steps

| # | Step | What happens |
|---|------|--------------|
| 1 | **curl builds the request** | `curl.exe` turns the URL into an HTTP request message. |
| 2 | **Windows → Envoy container** | Rancher Desktop forwards `localhost:10000` into the Envoy container. |
| 3 | **Envoy's listener accepts the connection** | Envoy is listening on port `10000`. |
| 4 | **Envoy reads it as HTTP** | The HTTP connection manager parses the bytes into an HTTP request. |
| 5 | **Envoy picks a route** | The path `/hello` matches the `/` prefix, which points to the cluster `backends`. |
| 6 | **The load balancer picks one backend** | Round robin picks `backend-1`, `backend-2` or `backend-3`. |
| 7 | **Envoy connects to that backend** | Envoy looks up the backend's IP through Docker's DNS and opens a connection. |
| 8 | **The Go backend receives it** | The Go server matches `/` and runs the handler. |
| 9 | **The backend logs it** | It prints `backend-2 received GET /hello`. |
| 10 | **The backend replies** | `Hello from backend-2` goes back to Envoy. |
| 11 | **Envoy returns it to curl** | curl prints the reply in your terminal. |
| 12 | **Docker shows the log** | `docker compose logs` shows what the backend printed. |

## Flow at a glance

```
curl.exe
   │  (1) HTTP request
   ▼
localhost:10000  ── (2) Rancher Desktop port forward
   │
   ▼
Envoy listener :10000           (3)
   │  HTTP connection manager    (4)
   │  route "/" → cluster backends (5)
   │  round robin                (6)
   ▼
backend-1 / backend-2 / backend-3   (7) Docker DNS lookup
   │  Go handler for "/"             (8)
   │  log: "backend-2 received GET /hello" (9)
   │  reply: "Hello from backend-2"  (10)
   ▼
Envoy → curl → your terminal     (11)
```

## Try it yourself

Send a few requests and watch the backend change each time:

```powershell
curl.exe http://localhost:10000/hello
```

See what each backend logged (step 12):

```powershell
docker compose logs
```



| File | What it is |
|---|---|
| `backend/main.go` | A tiny Go web server. Replies `Hello from backend-N` and logs every request |
| `backend/Dockerfile` | How Docker builds the backend |
| `envoy/envoy.yaml` | Main Envoy config: routes, and `/` → backend-1/2/3 with **round robin** (1, 2, 3, 1, 2, 3 ...) |
| `envoy/weighted.yaml` | The `orders` cluster, loaded by `envoy.yaml`: `/orders` → orders-1/2/3 with **weighted** round robin, 5:3:1 |
| `docker-compose.yaml` | Starts the 6 backends + Envoy |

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
docker compose logs -f backend1 backend2 backend3 orders1 orders2 orders3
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

## Weighted load balancing on /orders
`/orders` uses weighted round robin, so 9 requests go 5 / 3 / 1 to orders-1 / 2 / 3:
```powershell
1..9 | ForEach-Object { curl.exe -s localhost:10000/orders }
```
To change the split, edit the `load_balancing_weight` numbers in `envoy/weighted.yaml`, then restart Envoy:
```powershell
docker compose up -d --force-recreate envoy
```

## Stop everything
```powershell
docker compose down
```

## Check an Envoy config before running it
```powershell
docker run --rm -v "${PWD}\envoy:/cfg:ro" envoyproxy/envoy:v1.40-latest --mode validate -c /cfg/envoy.yaml
```
This checks `envoy.yaml` only. To catch mistakes in `weighted.yaml`, restart Envoy and read `docker compose logs envoy`.

## Troubleshooting
| Symptom | Fix |
|---|---|
| `curl` prints a PowerShell object | use `curl.exe` |
| Changed `main.go` but nothing changed | `docker compose up -d --build` (rebuilds the image) |
| Changed an Envoy YAML but nothing changed | `docker compose up -d --force-recreate envoy` |
| `no healthy upstream` | backends not running: `docker compose ps` |
| Envoy container exits | `docker compose logs envoy`, and run the validate command above |
