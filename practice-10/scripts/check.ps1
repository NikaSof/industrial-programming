param([string]$BaseUrl = 'http://localhost:8080')
$ErrorActionPreference = 'Stop'
# curl.exe читает UTF-8 файл: это устраняет различия кодировки PowerShell.
function Send-Request([string]$Method, [string]$Path, [object]$Body, [string]$Token, [int]$Expected) {
    $payloadFile = [System.IO.Path]::GetTempFileName()
    try {
        $curlArgs = @('-sS', '-X', $Method, "$BaseUrl$Path", '-w', "`n%{http_code}")
        if ($null -ne $Body) {
            [System.IO.File]::WriteAllText($payloadFile, ($Body | ConvertTo-Json -Compress), [System.Text.UTF8Encoding]::new($false))
            $curlArgs += @('-H', 'Content-Type: application/json', '--data-binary', "@$payloadFile")
        }
        if ($Token) { $curlArgs += @('-H', "Authorization: Bearer $Token") }
        $lines = @(& curl.exe @curlArgs)
        if ($LASTEXITCODE -ne 0) { throw 'curl failed' }
        $status = [int]$lines[-1]
        if ($status -ne $Expected) { throw "$Method $Path returned $status, expected $Expected" }
        Write-Host "$Method $Path -> $status"
        $json = ($lines[0..($lines.Count - 2)] -join "`n") | ConvertFrom-Json
        return $json
    } finally { Remove-Item -LiteralPath $payloadFile -ErrorAction SilentlyContinue }
}
$admin = Send-Request POST '/api/v1/login' @{email='admin@example.com';password='secret123'} '' 200
$user = Send-Request POST '/api/v1/login' @{email='user@example.com';password='secret123'} '' 200
$null = Send-Request GET '/api/v1/me' $null $admin.access 200
$null = Send-Request GET '/api/v1/admin/stats' $null $admin.access 200
$null = Send-Request GET '/api/v1/admin/stats' $null $user.access 403
$null = Send-Request GET '/api/v1/users/2' $null $user.access 200
$null = Send-Request GET '/api/v1/users/1' $null $user.access 403
$fresh = Send-Request POST '/api/v1/refresh' @{refresh=$user.refresh} '' 200
if ($fresh.access -eq $user.access -or $fresh.refresh -eq $user.refresh) { throw 'Tokens were not rotated' }
$null = Send-Request POST '/api/v1/refresh' @{refresh=$user.refresh} '' 401
$null = Send-Request GET '/api/v1/me' $null $fresh.access 200
Write-Host 'All checks passed. Tokens were not printed.'
