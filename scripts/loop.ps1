# Continuous traffic (about 5 requests/s) for the failover demos. Ctrl+C to stop.
param([string]$Url = "http://localhost:10000/", [int]$DelayMs = 200)
Write-Host "Sending traffic to $Url - Ctrl+C to stop"
while ($true) {
  curl.exe -s -o NUL -w "%{http_code} %header{x-backend}\n" $Url
  Start-Sleep -Milliseconds $DelayMs
}
