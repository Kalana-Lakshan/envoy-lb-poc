# Each user sends 3 requests. With RING_HASH/MAGLEV on x-user-id,
# every user should always land on the same backend.
foreach ($u in "alice", "bob", "carol", "dave", "erin") {
  foreach ($i in 1..3) {
    $r = Invoke-RestMethod -Uri "http://localhost:10000/" -Headers @{ "X-User-Id" = $u }
    "{0,-6} -> {1}" -f $u, $r.backend
  }
}
