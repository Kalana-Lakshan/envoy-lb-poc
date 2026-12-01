# Continuous traffic (about 5 requests/s) for the failover demos. Ctrl+C to stop.
# Use with health.yaml / outlier.yaml / resilient.yaml, then fail a backend in another
# terminal (curl.exe -X POST localhost:8082/admin/fail) and watch it disappear.

# Options: which URL to hit, and how long to wait between requests (200 ms = ~5 per second).
param([string]$Url = "http://localhost:10000/", [int]$DelayMs = 200)
Write-Host "Sending traffic to $Url - Ctrl+C to stop"
while ($true) {                              # loop forever
  # -s silent, -o NUL discard the body, -w print "status backend-name" (e.g. "200 backend-2")
  curl.exe -s -o NUL -w "%{http_code} %header{x-backend}\n" $Url
  Start-Sleep -Milliseconds $DelayMs         # pause before the next request
}
