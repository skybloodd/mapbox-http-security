param(
    [ValidateSet("vulnerable", "protected")]
    [string]$Target = "vulnerable",
    [int]$Connections = 5,
    [int]$HoldSeconds = 30
)

$port = if ($Target -eq "protected") { 18081 } else { 18080 }
$clients = @()

Write-Host "Opening $Connections slow connections to localhost:$port"

for ($i = 1; $i -le $Connections; $i++) {
    $client = New-Object System.Net.Sockets.TcpClient("localhost", $port)
    $stream = $client.GetStream()
    $writer = New-Object System.IO.StreamWriter($stream)
    $writer.Write("GET / HTTP/1.1`r`nHost: localhost`r`n")
    $writer.Flush()
    $clients += $client
    Write-Host "Connection #$i opened"
}

Write-Host "Holding connections for $HoldSeconds seconds..."
Start-Sleep -Seconds $HoldSeconds

foreach ($client in $clients) {
    $client.Close()
}

Write-Host "Connections closed."
