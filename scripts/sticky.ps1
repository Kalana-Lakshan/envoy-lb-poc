# Each user sends 3 requests. With RING_HASH/MAGLEV on x-user-id,
# every user should always land on the same backend.
# (With round robin, the same user jumps between backends - try both to compare.)

foreach ($u in "alice", "bob", "carol", "dave", "erin") {   # 5 simulated users
  foreach ($i in 1..3) {                                     # 3 requests each
    # Invoke-RestMethod = PowerShell's HTTP client. It parses the JSON reply into an
    # object for us, so $r.backend is the "backend" field of the backend's JSON.
    # -Headers @{ ... } = a hashtable of request headers to send.
    $r = Invoke-RestMethod -Uri "http://localhost:10000/" -Headers @{ "X-User-Id" = $u }
    # -f = format operator: {0,-6} = first value left-aligned in 6 chars, {1} = second value.
    "{0,-6} -> {1}" -f $u, $r.backend
  }
}
