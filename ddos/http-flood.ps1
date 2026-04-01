param(
    [ValidateSet("vulnerable", "protected")]
    [string]$Target = "vulnerable",
    [int]$Requests = 100
)

$port = if ($Target -eq "protected") { 18081 } else { 18080 }
$url = "http://localhost:$port/"

Write-Host "Target: $Target"
Write-Host "URL: $url"
Write-Host "Requests: $Requests"

for ($i = 1; $i -le $Requests; $i++) {
    try {
        $response = Invoke-WebRequest -Uri $url -UseBasicParsing
        Write-Host "#$i -> $($response.StatusCode)"
    } catch {
        $status = $_.Exception.Response.StatusCode.value__
        Write-Host "#$i -> $status"
    }
}
