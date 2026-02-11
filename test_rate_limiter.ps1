Write-Host "`n🧪 Testing Advanced Rate Limiter" -ForegroundColor Cyan
Write-Host "================================`n" -ForegroundColor Cyan

# Test 1: Public endpoint
Write-Host "Test 1: Public Endpoint (/ping)" -ForegroundColor Yellow
$response = Invoke-RestMethod -Uri "http://localhost:8080/ping"
Write-Host "✅ Response: $($response.message)" -ForegroundColor Green
Write-Host ""

# Test 2: Protected endpoint WITHOUT API key
Write-Host "Test 2: Protected Endpoint (No API Key)" -ForegroundColor Yellow
try {
    Invoke-WebRequest -Uri "http://localhost:8080/api/data" -ErrorAction Stop
} catch {
    Write-Host "✅ Correctly blocked: Unauthorized" -ForegroundColor Green
}
Write-Host ""

# Test 3: Protected endpoint WITH API key
Write-Host "Test 3: Protected Endpoint (With API Key)" -ForegroundColor Yellow
$response = Invoke-RestMethod -Uri "http://localhost:8080/api/data" -Headers @{"X-API-Key"="test-key-pro-tier"}
Write-Host "✅ User: $($response.user_info.Username), Tier: $($response.user_info.Tier)" -ForegroundColor Green
Write-Host ""

# Test 4: Rate limiting (Free tier - 10 req/min)
Write-Host "Test 4: Rate Limiting (Free Tier - 10/min)" -ForegroundColor Yellow
$successCount = 0
$blockedCount = 0

for ($i=1; $i -le 15; $i++) {
    try {
        $null = Invoke-WebRequest -Uri "http://localhost:8080/api/data" -Headers @{"X-API-Key"="test-key-free-tier"} -ErrorAction Stop
        $successCount++
        Write-Host "  ✅ Request $i - Allowed" -ForegroundColor Green
    } catch {
        $blockedCount++
        Write-Host "  🚫 Request $i - Rate Limited" -ForegroundColor Red
    }
    Start-Sleep -Milliseconds 100
}

Write-Host "`n📊 Results: $successCount allowed, $blockedCount blocked" -ForegroundColor Cyan
Write-Host ""

# Test 5: Different tiers
Write-Host "Test 5: Different API Tiers" -ForegroundColor Yellow
$tiers = @{
    "test-key-free-tier" = "Free (10/min)"
    "test-key-pro-tier" = "Pro (100/min)"
    "test-key-enterprise" = "Enterprise (1000/min)"
}

foreach ($key in $tiers.Keys) {
    $response = Invoke-WebRequest -Uri "http://localhost:8080/api/data" -Headers @{"X-API-Key"=$key}
    $limit = $response.Headers["X-Ratelimit-Limit"]
    $remaining = $response.Headers["X-Ratelimit-Remaining"]
    Write-Host "  $($tiers[$key]): Limit=$limit, Remaining=$remaining" -ForegroundColor White
}
Write-Host ""

# Test 6: Metrics
Write-Host "Test 6: Metrics Dashboard" -ForegroundColor Yellow
$metrics = Invoke-RestMethod -Uri "http://localhost:8080/metrics"
Write-Host "  Total Requests: $($metrics.total_requests)" -ForegroundColor White
Write-Host "  Allowed: $($metrics.allowed_requests)" -ForegroundColor Green
Write-Host "  Blocked: $($metrics.blocked_requests)" -ForegroundColor Red
Write-Host "  Block Rate: $([math]::Round($metrics.block_rate, 2))%" -ForegroundColor Yellow
Write-Host "  Uptime: $([math]::Round($metrics.uptime_seconds, 2))s" -ForegroundColor Cyan
Write-Host ""

Write-Host "✅ All tests completed!`n" -ForegroundColor Green