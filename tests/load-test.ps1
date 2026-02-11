param(
    [int]$TotalRequests = 1000,
    [int]$Concurrent = 50,
    [string]$BaseUrl = "http://localhost:8080",
    [string]$ApiKey = "test-key-pro-tier"
)

Write-Host "`n🔥 Load Testing Rate Limiter" -ForegroundColor Cyan
Write-Host "============================================" -ForegroundColor Cyan
Write-Host "Total Requests: $TotalRequests" -ForegroundColor White
Write-Host "Concurrency:    $Concurrent" -ForegroundColor White
Write-Host "Target:         $BaseUrl" -ForegroundColor White
Write-Host "============================================`n" -ForegroundColor Cyan

# Initialize counters
$script:success = 0
$script:rateLimited = 0
$script:errors = 0
$script:latencies = @()
$script:mutex = New-Object System.Threading.Mutex($false)

# Function to make HTTP request
function Invoke-LoadTest {
    param([int]$RequestId)
    
    try {
        $startTime = Get-Date
        
        $response = Invoke-WebRequest -Uri "$BaseUrl/api/data" `
            -Headers @{"X-API-Key" = $ApiKey} `
            -UseBasicParsing `
            -TimeoutSec 10 `
            -ErrorAction Stop
        
        $endTime = Get-Date
        $latency = ($endTime - $startTime).TotalMilliseconds
        
        $script:mutex.WaitOne() | Out-Null
        if ($response.StatusCode -eq 200) {
            $script:success++
            $script:latencies += $latency
        }
        $script:mutex.ReleaseMutex()
        
    } catch {
        $script:mutex.WaitOne() | Out-Null
        if ($_.Exception.Response.StatusCode.value__ -eq 429) {
            $script:rateLimited++
        } else {
            $script:errors++
        }
        $script:mutex.ReleaseMutex()
    }
}

# Run load test
Write-Host "🚀 Starting load test..." -ForegroundColor Yellow

$startTestTime = Get-Date
$jobs = @()

for ($i = 0; $i -lt $TotalRequests; $i++) {
    $jobs += Start-Job -ScriptBlock {
        param($url, $key, $reqId, $funcDef)
        
        # Recreate function in job scope
        Invoke-Expression $funcDef
        
        Invoke-LoadTest -RequestId $reqId
    } -ArgumentList $BaseUrl, $ApiKey, $i, ${function:Invoke-LoadTest}.ToString()
    
    # Limit concurrent jobs
    while ((Get-Job -State Running).Count -ge $Concurrent) {
        Start-Sleep -Milliseconds 10
    }
    
    # Progress indicator
    if (($i + 1) % 100 -eq 0) {
        Write-Host "  Progress: $($i + 1)/$TotalRequests requests sent..." -ForegroundColor Gray
    }
}

Write-Host "`n⏳ Waiting for all requests to complete..." -ForegroundColor Yellow

# Wait for all jobs to complete
$jobs | Wait-Job | Out-Null

# Collect results from jobs
foreach ($job in $jobs) {
    Receive-Job -Job $job -ErrorAction SilentlyContinue | Out-Null
    Remove-Job -Job $job
}

$endTestTime = Get-Date
$totalDuration = ($endTestTime - $startTestTime).TotalSeconds

# Calculate statistics
$totalProcessed = $script:success + $script:rateLimited + $script:errors

if ($script:latencies.Count -gt 0) {
    $avgLatency = ($script:latencies | Measure-Object -Average).Average
    $minLatency = ($script:latencies | Measure-Object -Minimum).Minimum
    $maxLatency = ($script:latencies | Measure-Object -Maximum).Maximum
    $sortedLatencies = $script:latencies | Sort-Object
    $p95Index = [Math]::Floor($sortedLatencies.Count * 0.95)
    $p99Index = [Math]::Floor($sortedLatencies.Count * 0.99)
    $p95Latency = $sortedLatencies[$p95Index]
    $p99Latency = $sortedLatencies[$p99Index]
} else {
    $avgLatency = 0
    $minLatency = 0
    $maxLatency = 0
    $p95Latency = 0
    $p99Latency = 0
}

$throughput = [Math]::Round($totalProcessed / $totalDuration, 2)
$successRate = [Math]::Round(($script:success / $totalProcessed) * 100, 2)
$rateLimitRate = [Math]::Round(($script:rateLimited / $totalProcessed) * 100, 2)

# Display Results
Write-Host "`n============================================" -ForegroundColor Cyan
Write-Host "📊 LOAD TEST RESULTS" -ForegroundColor Cyan
Write-Host "============================================" -ForegroundColor Cyan

Write-Host "`n📈 Request Statistics:" -ForegroundColor Yellow
Write-Host "  Total Requests:  $totalProcessed" -ForegroundColor White
$successMsg = "  Success:         $($script:success) ($successRate percent)"
Write-Host $successMsg -ForegroundColor Green
$rateLimitMsg = "  Rate Limited:    $($script:rateLimited) ($rateLimitRate percent)"
Write-Host $rateLimitMsg -ForegroundColor Red
Write-Host "  Errors:          $($script:errors)" -ForegroundColor Red

Write-Host "`n⚡ Performance Metrics:" -ForegroundColor Yellow
Write-Host "  Duration:        $([Math]::Round($totalDuration, 2))s" -ForegroundColor White
Write-Host "  Throughput:      $throughput req/sec" -ForegroundColor White

if ($script:latencies.Count -gt 0) {
    Write-Host "`n⏱️  Latency Statistics:" -ForegroundColor Yellow
    Write-Host "  Min:             $([Math]::Round($minLatency, 2))ms" -ForegroundColor White
    Write-Host "  Avg:             $([Math]::Round($avgLatency, 2))ms" -ForegroundColor White
    Write-Host "  Max:             $([Math]::Round($maxLatency, 2))ms" -ForegroundColor White
    Write-Host "  P95:             $([Math]::Round($p95Latency, 2))ms" -ForegroundColor Cyan
    Write-Host "  P99:             $([Math]::Round($p99Latency, 2))ms" -ForegroundColor Cyan
}

Write-Host "`n============================================" -ForegroundColor Cyan

# Benchmark comparison
Write-Host "`n🎯 Performance Assessment:" -ForegroundColor Yellow
if ($throughput -gt 1000) {
    Write-Host "  EXCELLENT - Exceeds 1000 req/sec" -ForegroundColor Green
} elseif ($throughput -gt 500) {
    Write-Host "  GOOD - Above 500 req/sec" -ForegroundColor Green
} elseif ($throughput -gt 100) {
    Write-Host "  ACCEPTABLE - Above 100 req/sec" -ForegroundColor Yellow
} else {
    Write-Host "  NEEDS OPTIMIZATION - Below 100 req/sec" -ForegroundColor Red
}

if ($script:latencies.Count -gt 0 -and $p95Latency -lt 10) {
    Write-Host "  LOW LATENCY - P95 less than 10ms" -ForegroundColor Green
} elseif ($p95Latency -lt 50) {
    Write-Host "  GOOD LATENCY - P95 less than 50ms" -ForegroundColor Green
} else {
    Write-Host "  HIGH LATENCY - P95 greater than 50ms" -ForegroundColor Yellow
}

Write-Host "`nLoad test completed!" -ForegroundColor Green