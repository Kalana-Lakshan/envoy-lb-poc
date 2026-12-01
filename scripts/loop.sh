#!/usr/bin/env bash
# Continuous traffic (5 req/s) for the failover demos. Ctrl+C to stop.
while true; do
  curl -s -o /dev/null -w "%{http_code} %header{x-backend}\n" http://localhost:10000/
  sleep 0.2
done
