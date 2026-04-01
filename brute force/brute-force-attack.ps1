param(
    [ValidateSet("vulnerable", "protected")]
    [string]$Target = "vulnerable"
)

$endpoint = if ($Target -eq "protected") {
    "http://localhost:8080/api/login/protected"
} else {
    "http://localhost:8080/api/login/vulnerable"
}

$passwords = @("1111", "1234", "admin", "qwerty", "0000")

Write-Host "Target: $Target"
Write-Host "Endpoint: $endpoint"

foreach ($password in $passwords) {
    $body = @{
        login = "admin"
        password = $password
    } | ConvertTo-Json

    try {
        $response = Invoke-WebRequest `
            -Uri $endpoint `
            -Method POST `
            -Body $body `
            -ContentType "application/json" `
            -UseBasicParsing

        $content = $response.Content | ConvertFrom-Json
        Write-Host "Try password '$password' -> $($response.StatusCode) $($content.message)"

        if ($content.success) {
            Write-Host "FOUND PASSWORD: $password"
            break
        }
    } catch {
        $status = $_.Exception.Response.StatusCode.value__
        $reader = New-Object System.IO.StreamReader($_.Exception.Response.GetResponseStream())
        $raw = $reader.ReadToEnd()
        $content = $null

        if ($raw) {
            $content = $raw | ConvertFrom-Json
        }

        Write-Host "Try password '$password' -> $status $($content.message)"

        if ($status -eq 429) {
            Write-Host "BRUTE FORCE BLOCKED"
            break
        }
    }
}

stop