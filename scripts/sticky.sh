#!/usr/bin/env bash
# ^ run this file with bash.
# Each user sends 3 requests. With RING_HASH/MAGLEV on x-user-id,
# every user should always land on the same backend. Same idea as sticky.ps1.
for u in alice bob carol dave erin; do   # 5 simulated users
  for i in 1 2 3; do                     # 3 requests each
    # -H adds the X-User-Id header; -w prints "user -> backend-name"
    curl -s -o /dev/null -H "X-User-Id: $u" -w "$u -> %header{x-backend}\n" http://localhost:10000/
  done
done
