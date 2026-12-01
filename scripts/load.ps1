# Simulate users (Windows PowerShell). Uses curl.exe, the real curl that ships with Windows.
#   .\scripts\load.ps1                     -> 30 requests, one at a time
#   .\scripts\load.ps1 -N 90 -Parallel 10  -> 90 requests from 10 parallel workers (least request demo)
#   .\scripts\load.ps1 -N 9 -User alice    -> send an X-User-Id header
# (Blocked? Run once per terminal:  Set-ExecutionPolicy -Scope Process Bypass)

# param(...) declares the script's options. [int]/[string] = their type; "= 30" = default value.
param(
  [int]$N = 30,                              # how many requests in total
  [int]$Parallel = 1,                        # how many "users" send at the same time
  [string]$Url = "http://localhost:10000/",  # Envoy's listener
  [string]$User = ""                         # optional X-User-Id header value
)
# curl -w ("write-out") format, printed after each request:
# %{http_code} = status (200, 503...), %header{x-backend} = the X-Backend response header (curl 7.84+).
$fmt = "%{http_code} %header{x-backend}\n"   # curl prints the status + the X-Backend response header

if ($Parallel -le 1) {                       # -le = "less than or equal"
  # ---- Sequential: one request after the other ----
  for ($i = 1; $i -le $N; $i++) {
    # Build curl's arguments as an array:
    #   -s = silent (no progress bar), -o NUL = throw the body away (NUL = Windows' /dev/null)
    #   -w = print our format line instead
    $a = @("-s", "-o", "NUL", "-w", "req $i -> $fmt")
    if ($User) { $a += @("-H", "X-User-Id: $User") }   # add the header only if -User was given
    curl.exe @a $Url                         # @a = "splatting": pass each array item as one argument
  }
} else {
  # ---- Parallel: several background jobs at once ----
  # Each background job is one "user" sending its share of the requests.
  $per = [math]::Ceiling($N / $Parallel)     # requests per worker, rounded up (90/10 = 9)
  Write-Host "Starting $Parallel workers x $per requests..."
  # 1..$Parallel = the numbers 1 to 10; for each, start a job (a separate PowerShell process).
  $jobs = 1..$Parallel | ForEach-Object {
    # -ArgumentList passes our variables into the job ($_ = the current worker number).
    Start-Job -ArgumentList $_, $per, $Url, $fmt -ScriptBlock {
      param($w, $per, $Url, $fmt)            # the job receives them here
      for ($i = 1; $i -le $per; $i++) { curl.exe -s -o NUL -w "worker $w req $i -> $fmt" $Url }
    }
  }
  $jobs | Wait-Job | Receive-Job             # wait for all jobs, then print their output
  $jobs | Remove-Job                         # clean up the finished jobs
}
