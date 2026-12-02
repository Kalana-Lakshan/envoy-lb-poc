# Envoy Load-Balancing PoC

One Envoy proxy sends requests to small Go backends, using a different rule per path:

```
curl.exe  ->  Envoy :10000  ->  /orders  ->  orders-1 / orders-2 / orders-3     weighted round robin (5:3:1)
                            ->  /        ->  backend-1 / backend-2 / backend-3  round robin (1, 2, 3, 1, 2, 3 ...)
```

Each backend replies `Hello from <its name>` and logs every request it gets.

## Files
| File | What it is |
|---|---|
| `backend/main.go` | The Go web server (one program, run 6 times with different names) |
| `backend/Dockerfile` | How Docker builds the backend |
| `envoy/envoy.yaml` | Main Envoy config: the routes, and the round-robin cluster for `/` |
| `envoy/weighted.yaml` | The weighted cluster for `/orders` (loaded by `envoy.yaml`) |
| `docker-compose.yaml` | Starts the 6 backends + Envoy |

## How a request travels through the load balancer
This walks through what happens when you run:

```powershell
curl.exe http://localhost:10000/hello
```

| # | Step | What happens |
|---|------|--------------|
| 1 | **curl builds the request** | `curl.exe` turns the URL into an HTTP request message. |
| 2 | **Windows → Envoy container** | Rancher Desktop forwards `localhost:10000` into the Envoy container. |
| 3 | **Envoy's listener accepts the connection** | Envoy is listening on port `10000`. |
| 4 | **Envoy reads it as HTTP** | The HTTP connection manager parses the bytes into an HTTP request. |
| 5 | **Envoy picks a route** | Envoy checks the routes from top to bottom. `/hello` does not match `/orders`, so it matches the `/` prefix, which points to the cluster `backends`. |
| 6 | **The load balancer picks one backend** | Round robin picks `backend-1`, `backend-2` or `backend-3`. |
| 7 | **Envoy connects to that backend** | Envoy looks up the backend's IP through Docker's DNS and opens a connection. |
| 8 | **The Go backend receives it** | The Go server matches `/` and runs the handler. |
| 9 | **The backend logs it** | It prints `backend-2 received GET /hello`. |
| 10 | **The backend replies** | `Hello from backend-2` goes back to Envoy. |
| 11 | **Envoy returns it to curl** | curl prints the reply in your terminal. |
| 12 | **Docker shows the log** | `docker compose logs` shows what the backend printed. |

**For `curl.exe http://localhost:10000/orders`** the steps are the same, except:

| # | What changes |
|---|--------------|
| 5 | The path matches the `/orders` route first, which points to the cluster `orders` (loaded from `weighted.yaml`). |
| 6 | Weighted round robin picks `orders-1`, `orders-2` or `orders-3`: out of every 9 requests, 5 / 3 / 1. |
| 9-10 | The backend logs `orders-1 received GET /orders` and replies `Hello from orders-1`. |

## Requirements
Docker (Rancher Desktop with the `dockerd (moby)` engine) and `curl.exe` (built into Windows).
In PowerShell always type `curl.exe`, not `curl`.

## Run it (PowerShell, from this folder)
Start everything:
```powershell
docker compose up -d --build
```

Watch the backends' logs live in a second terminal (Ctrl+C to stop):
```powershell
docker compose logs -f backend1 backend2 backend3 orders1 orders2 orders3
```

Round robin on `/` (replies go backend-1, 2, 3, 1, 2, 3):
```powershell
1..6 | ForEach-Object { curl.exe -s localhost:10000/hello }
```

Weighted on `/orders` (9 requests go 5 / 3 / 1 to orders-1 / 2 / 3):
```powershell
1..9 | ForEach-Object { curl.exe -s localhost:10000/orders }
```

Envoy's request counter per backend:
```powershell
curl.exe -s localhost:9901/clusters | findstr rq_total
```

Stop everything:
```powershell
docker compose down
```

## Change the weights
Edit the `load_balancing_weight` numbers in `envoy/weighted.yaml`, then restart Envoy:
```powershell
docker compose up -d --force-recreate envoy
```

## Troubleshooting
| Problem | Fix |
|---|---|
| `curl` prints a PowerShell object | Use `curl.exe` |
| Changed `main.go`, nothing changed | `docker compose up -d --build` |
| Changed an Envoy YAML, nothing changed | `docker compose up -d --force-recreate envoy` |
| `no healthy upstream` | Backends not running: `docker compose ps` |
| Envoy stops or a route fails | Read the error in `docker compose logs envoy` |
