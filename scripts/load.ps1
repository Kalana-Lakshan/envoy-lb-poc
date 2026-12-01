# Simulate users (Windows PowerShell). Uses curl.exe, the real curl that ships with Windows.
#   .\scripts\load.ps1                     -> 30 requests, one at a time
#   .\scripts\load.ps1 -N 90 -Parallel 10  -> 90 requests from 10 parallel workers (least request demo)
#   .\scripts\load.ps1 -N 9 -User alice    -> send an X-User-Id header
param(
  [int]$N = 30,
  [int]$Parallel = 1,
  [string]$Url = "http://localhost:10000/",
  [string]$User = ""
)
$fmt = "%{http_code} %header{x-backend}\n"   # curl prints the status + the X-Backend response header

if ($Parallel -le 1) {
  for ($i = 1; $i -le $N; $i++) {
    $a = @("-s", "-o", "NUL", "-w", "req $i -> $fmt")
    if ($User) { $a += @("-H", "X-User-Id: $User") }
    curl.exe @a $Url
  }
} else {
  # Each background job is one "user" sending its share of the requests.
  $per = [math]::Ceiling($N / $Parallel)
  Write-Host "Starting $Parallel workers x $per requests..."
  $jobs = 1..$Parallel | ForEach-Object {
    Start-Job -ArgumentList $_, $per, $Url, $fmt -ScriptBlock {
      param($w, $per, $Url, $fmt)
      for ($i = 1; $i -le $per; $i++) { curl.exe -s -o NUL -w "worker $w req $i -> $fmt" $Url }
    }
  }
  $jobs | Wait-Job | Receive-Job
  $jobs | Remove-Job
}
