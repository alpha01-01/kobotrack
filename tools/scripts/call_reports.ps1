Start-Sleep -Seconds 2
$body = @{email='admin@kobotrack.com'; password='Admin123!'} | ConvertTo-Json
try {
    $resp = Invoke-RestMethod -Uri 'http://localhost:8080/api/auth/login' -Method Post -Body $body -ContentType 'application/json' -ErrorAction Stop
} catch {
    Write-Output "LOGIN_FAILED:`n$_"
    exit 1
}
$token = $resp.token
Write-Output "TOKEN: $token"
$hdr = @{ Authorization = "Bearer $token" }

Write-Output '--- COLLECTION RATE ---'
Invoke-RestMethod -Uri 'http://localhost:8080/api/reports/collection-rate?term=2025' -Method Get -Headers $hdr | ConvertTo-Json -Depth 5 | Write-Output

Write-Output '--- PAYMENTS ---'
Invoke-RestMethod -Uri 'http://localhost:8080/api/reports/payments?start_date=2020-01-01&end_date=2026-02-07' -Method Get -Headers $hdr | ConvertTo-Json -Depth 5 | Write-Output

Write-Output '--- OUTSTANDING ---'
Invoke-RestMethod -Uri 'http://localhost:8080/api/reports/outstanding-balances' -Method Get -Headers $hdr | ConvertTo-Json -Depth 5 | Write-Output

Write-Output '--- RECONCILIATION ---'
Invoke-RestMethod -Uri 'http://localhost:8080/api/reports/reconciliation-summary?start_date=2020-01-01&end_date=2026-02-07' -Method Get -Headers $hdr | ConvertTo-Json -Depth 5 | Write-Output
