#!/usr/bin/env bash
# ^ "shebang": tells Linux/Git Bash to run this file with bash.
# Simulate users (Git Bash / WSL / Linux / macOS). Same idea as load.ps1.
#   ./scripts/load.sh            -> 30 requests, one at a time
#   ./scripts/load.sh 90 10      -> 90 requests, 10 at a time (needed for least request)

# $1, $2, $3 = the script's arguments. ${1:-30} = argument 1, or 30 if it is missing.
N=${1:-30}                         # how many requests
P=${2:-1}                          # how many at the same time
URL=${3:-http://localhost:10000/}  # Envoy's listener

# seq "$N" prints the numbers 1..N, one per line.
# xargs runs one curl per number: -P "$P" = up to P at once, -I{} = put the number where {} is.
# curl: -s silent, -o /dev/null discard body, -w print status + X-Backend header.
seq "$N" | xargs -P "$P" -I{} \
  curl -s -o /dev/null -w "req {} -> %{http_code} %header{x-backend}\n" "$URL"
