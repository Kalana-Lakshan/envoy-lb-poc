#!/usr/bin/env bash
# Simulate users (Git Bash / WSL / Linux / macOS).
#   ./scripts/load.sh            -> 30 requests, one at a time
#   ./scripts/load.sh 90 10      -> 90 requests, 10 at a time (needed for least request)
N=${1:-30}
P=${2:-1}
URL=${3:-http://localhost:10000/}
seq "$N" | xargs -P "$P" -I{} \
  curl -s -o /dev/null -w "req {} -> %{http_code} %header{x-backend}\n" "$URL"
