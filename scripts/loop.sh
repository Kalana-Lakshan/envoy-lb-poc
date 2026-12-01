#!/usr/bin/env bash
# ^ run this file with bash.
# Continuous traffic (5 req/s) for the failover demos. Ctrl+C to stop. Same idea as loop.ps1.
while true; do                     # loop forever
  # -s silent, -o /dev/null discard body, -w print "status backend-name"
  curl -s -o /dev/null -w "%{http_code} %header{x-backend}\n" http://localhost:10000/
  sleep 0.2                        # wait 200 ms -> about 5 requests per second
done
