#!/usr/bin/env bash
# Each user sends 3 requests. With RING_HASH/MAGLEV on x-user-id,
# every user should always land on the same backend.
for u in alice bob carol dave erin; do
  for i in 1 2 3; do
    curl -s -o /dev/null -H "X-User-Id: $u" -w "$u -> %header{x-backend}\n" http://localhost:10000/
  done
done
