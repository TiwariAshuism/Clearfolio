param(
    [string]$UserId = "1",
    [string]$JwtSecret = "supersecret",
    [string]$JwtIssuer = "crypto-app"
)

$ErrorActionPreference = "Stop"

function Write-Step {
    param([string]$Message)
    Write-Host "==> $Message"
}

function Get-ComposeCommand {
    if (Get-Command docker -ErrorAction SilentlyContinue) {
        return $true
    }
    throw "docker is required"
}

function Invoke-Compose {
    param(
        [string[]]$ComposeArgs
    )
    Get-ComposeCommand | Out-Null
    & docker compose @ComposeArgs
}

function Wait-HttpOk {
    param(
        [string]$Url,
        [int]$TimeoutSec = 120,
        [hashtable]$Headers = @{}
    )
    $deadline = (Get-Date).AddSeconds($TimeoutSec)
    while ((Get-Date) -lt $deadline) {
        try {
            $resp = Invoke-WebRequest -Uri $Url -Headers $Headers -UseBasicParsing -TimeoutSec 5
            if ($resp.StatusCode -eq 200) {
                return
            }
        } catch {
            Start-Sleep -Seconds 2
        }
    }
    throw "timed out waiting for $Url"
}

function To-Base64Url {
    param([byte[]]$Bytes)
    $s = [Convert]::ToBase64String($Bytes)
    $s = $s.TrimEnd('=').Replace('+', '-').Replace('/', '_')
    return $s
}

function New-TestJwt {
    param(
        [string]$Uid,
        [string]$Secret,
        [string]$Issuer
    )
    $headerJson = '{"alg":"HS256","typ":"JWT"}'
    $now = [DateTimeOffset]::UtcNow.ToUnixTimeSeconds()
    $payloadObj = @{
        user_id = [int]$Uid
        iss = $Issuer
        aud = "crypto-app"
        exp = $now + 3600
        iat = $now
    }
    $payloadJson = $payloadObj | ConvertTo-Json -Compress

    $header = To-Base64Url ([Text.Encoding]::UTF8.GetBytes($headerJson))
    $payload = To-Base64Url ([Text.Encoding]::UTF8.GetBytes($payloadJson))
    $unsigned = "$header.$payload"

    $hmac = [System.Security.Cryptography.HMACSHA256]::new([Text.Encoding]::UTF8.GetBytes($Secret))
    try {
        $signatureBytes = $hmac.ComputeHash([Text.Encoding]::UTF8.GetBytes($unsigned))
    } finally {
        $hmac.Dispose()
    }
    $signature = To-Base64Url $signatureBytes
    return "$unsigned.$signature"
}

function Invoke-Json {
    param(
        [string]$Method,
        [string]$Url,
        [object]$Body,
        [hashtable]$Headers = @{}
    )
    $json = $null
    if ($null -ne $Body) {
        $json = $Body | ConvertTo-Json -Depth 10 -Compress
    }
    if ($null -ne $json) {
        return Invoke-RestMethod -Method $Method -Uri $Url -Headers $Headers -Body $json -ContentType "application/json"
    }
    return Invoke-RestMethod -Method $Method -Uri $Url -Headers $Headers
}

function Wait-ForCondition {
    param(
        [scriptblock]$Check,
        [string]$FailureMessage,
        [int]$TimeoutSec = 60
    )
    $deadline = (Get-Date).AddSeconds($TimeoutSec)
    while ((Get-Date) -lt $deadline) {
        if (& $Check) {
            return
        }
        Start-Sleep -Seconds 2
    }
    throw $FailureMessage
}

function Assert-True {
    param(
        [bool]$Condition,
        [string]$Message
    )
    if (-not $Condition) {
        throw $Message
    }
}

function New-ReferenceId {
    param([string]$Prefix)
    return "$Prefix-$([DateTimeOffset]::UtcNow.ToUnixTimeMilliseconds())"
}

function Submit-NormalizedTransaction {
    param([hashtable]$Transaction)
    return Invoke-Json -Method "POST" -Url "http://localhost:8083/internal/pipeline/ingest" -Body $Transaction
}

function Wait-LedgerReference {
    param([string]$ReferenceId)
    Wait-ForCondition -Check {
        $timeline = Invoke-Json -Method "GET" -Url "http://localhost:8082/api/v1/ledger/timeline" -Body $null -Headers $authHeaders
        return $timeline.entries.reference_id -contains $ReferenceId
    } -FailureMessage "ledger timeline never included reference id $ReferenceId"
}

function Get-LedgerReferenceCount {
    param([string]$ReferenceId)
    $timeline = Invoke-Json -Method "GET" -Url "http://localhost:8082/api/v1/ledger/timeline" -Body $null -Headers $authHeaders
    return @($timeline.entries | Where-Object { $_.reference_id -eq $ReferenceId }).Count
}

function Assert-LedgerReferenceCount {
    param(
        [string]$ReferenceId,
        [int]$ExpectedCount
    )
    $count = Get-LedgerReferenceCount -ReferenceId $ReferenceId
    Assert-True ($count -eq $ExpectedCount) "expected ledger reference id $ReferenceId count=$ExpectedCount, got=$count"
}

function Recompute-Tax {
    $recompute = Invoke-Json -Method "POST" -Url "http://localhost:8087/internal/tax/recompute" -Body @{ user_id = $UserId } -Headers $authHeaders
    Assert-True ($recompute.status -eq "ok") "unexpected recompute response: $($recompute | ConvertTo-Json -Compress)"
}

Write-Step "Starting required services"
Invoke-Compose -ComposeArgs @("up", "-d", "--build", "postgres", "redis", "redpanda", "pipeline-service", "ledger-service", "tax-service", "api-gateway")

$jwt = New-TestJwt -Uid $UserId -Secret $JwtSecret -Issuer $JwtIssuer
$authHeaders = @{ Authorization = "Bearer $jwt" }

Write-Step "Waiting for service health endpoints"
Wait-HttpOk "http://localhost:8083/api/v1/pipeline/health"
Wait-HttpOk "http://localhost:8082/api/v1/ledger/health" -Headers $authHeaders -TimeoutSec 240
Wait-HttpOk "http://localhost:8087/api/v1/tax/health" -Headers $authHeaders -TimeoutSec 240

$buyReferenceId = New-ReferenceId "e2e-buy"
$buyTrade = @{
    id = $buyReferenceId
    user_id = $UserId
    type = "BUY"
    order_id = "e2e-order-buy"
    trade_id = "e2e-trade-buy"
    asset = "BTC"
    amount = "0.1"
    price = "30000"
    quote_asset = "USDT"
    value_native = "3000"
    value_in_inr_paise = 24000000
    fee = "0.0005"
    fee_asset = "BTC"
    fee_value_in_inr_paise = 100000
    timestamp = [DateTime]::UtcNow.ToString("o")
    source = "e2e"
    description = "E2E buy trade"
}

Write-Step "Submitting BUY transaction and duplicate check"
$enqueueBuy = Submit-NormalizedTransaction -Transaction $buyTrade
Assert-True ($enqueueBuy.status -eq "queued") "unexpected BUY pipeline status: $($enqueueBuy | ConvertTo-Json -Compress)"
$enqueueBuyDuplicate = Submit-NormalizedTransaction -Transaction $buyTrade
Assert-True ($enqueueBuyDuplicate.status -eq "duplicate") "expected duplicate BUY status, got: $($enqueueBuyDuplicate | ConvertTo-Json -Compress)"

$sellReferenceId = New-ReferenceId "e2e-sell"
$sellTrade = @{
    id = $sellReferenceId
    user_id = $UserId
    type = "SELL"
    order_id = "e2e-order-sell"
    trade_id = "e2e-trade-sell"
    asset = "BTC"
    amount = "0.05"
    price = "32000"
    quote_asset = "USDT"
    value_native = "1600"
    value_in_inr_paise = 13000000
    fee = "0.0002"
    fee_asset = "BTC"
    fee_value_in_inr_paise = 50000
    timestamp = [DateTime]::UtcNow.ToString("o")
    source = "e2e"
    description = "E2E sell trade"
}

Write-Step "Submitting SELL transaction and duplicate check"
$enqueueSell = Submit-NormalizedTransaction -Transaction $sellTrade
Assert-True ($enqueueSell.status -eq "queued") "unexpected SELL pipeline status: $($enqueueSell | ConvertTo-Json -Compress)"
$enqueueSellDuplicate = Submit-NormalizedTransaction -Transaction $sellTrade
Assert-True ($enqueueSellDuplicate.status -eq "duplicate") "expected duplicate SELL status, got: $($enqueueSellDuplicate | ConvertTo-Json -Compress)"

$rewardReferenceId = New-ReferenceId "e2e-airdrop"
$rewardTx = @{
    id = $rewardReferenceId
    user_id = $UserId
    type = "AIRDROP"
    asset = "ETH"
    amount = "0.25"
    value_in_inr_paise = 500000
    timestamp = [DateTime]::UtcNow.ToString("o")
    source = "staking"
    description = "E2E reward"
}

Write-Step "Submitting reward-income transaction"
$enqueueReward = Submit-NormalizedTransaction -Transaction $rewardTx
Assert-True ($enqueueReward.status -eq "queued") "unexpected AIRDROP pipeline status: $($enqueueReward | ConvertTo-Json -Compress)"

$transferReferenceId = New-ReferenceId "e2e-transfer"
$transferTx = @{
    id = $transferReferenceId
    user_id = $UserId
    type = "TRANSFER"
    asset = "BTC"
    amount = "0.02"
    value_in_inr_paise = 4800000
    timestamp = [DateTime]::UtcNow.ToString("o")
    source = "e2e"
    counterparty = "vault"
    description = "E2E wallet transfer"
}

Write-Step "Submitting transfer transaction"
$enqueueTransfer = Submit-NormalizedTransaction -Transaction $transferTx
Assert-True ($enqueueTransfer.status -eq "queued") "unexpected TRANSFER pipeline status: $($enqueueTransfer | ConvertTo-Json -Compress)"

Write-Step "Waiting for ledger propagation"
Wait-LedgerReference -ReferenceId $buyReferenceId
Wait-LedgerReference -ReferenceId $sellReferenceId
Wait-LedgerReference -ReferenceId $rewardReferenceId
Wait-LedgerReference -ReferenceId $transferReferenceId

Write-Step "Checking downstream idempotency in ledger timeline"
Assert-LedgerReferenceCount -ReferenceId $buyReferenceId -ExpectedCount 1
Assert-LedgerReferenceCount -ReferenceId $sellReferenceId -ExpectedCount 1
Assert-LedgerReferenceCount -ReferenceId $rewardReferenceId -ExpectedCount 1
Assert-LedgerReferenceCount -ReferenceId $transferReferenceId -ExpectedCount 1

Write-Step "Running deterministic tax recompute"
Recompute-Tax

Write-Step "Checking Books summary"
$books = Invoke-Json -Method "GET" -Url "http://localhost:8082/api/v1/books/summary?bucket=month" -Body $null -Headers $authHeaders
Assert-True ($books.derived_from -eq "ledger") "books summary derived_from mismatch"
Assert-True ($null -ne $books.categories.cash) "books summary missing cash category"
Assert-True ($null -ne $books.categories.transfer) "books summary missing transfer category"

Write-Step "Checking Books drilldown for transfer entries"
$booksTransfers = Invoke-Json -Method "GET" -Url "http://localhost:8082/api/v1/books/entries?category=transfer" -Body $null -Headers $authHeaders
Assert-True ($booksTransfers.count -ge 1) "expected at least one transfer entry in Books drilldown"
Assert-True ($booksTransfers.items.reference_id -contains $transferReferenceId) "transfer reference id missing from Books drilldown"

Write-Step "Checking income-events view for reward flow"
$fy = (Get-Date).Year
if ((Get-Date).Month -lt 4) {
    $fy = $fy - 1
}
$incomeEvents = Invoke-Json -Method "GET" -Url "http://localhost:8087/api/v1/tax/income-events?fy=$fy" -Body $null -Headers $authHeaders
Assert-True ($incomeEvents.items.reference_id -contains $rewardReferenceId) "reward reference id missing from income events"

Write-Step "Checking realized view excludes non-taxable transfer"
$realized = Invoke-Json -Method "GET" -Url "http://localhost:8087/api/v1/tax/realized?limit=200" -Body $null -Headers $authHeaders
Assert-True (-not ($realized.items.sell_entry_id -contains $transferReferenceId)) "transfer reference id unexpectedly appeared in realized gains"

Write-Step "Checking realized view includes SELL trade"
Assert-True ($realized.items.sell_entry_id -contains $sellReferenceId) "SELL reference id missing from realized gains"

Write-Step "Checking tax yearly FY summary"
$summary = Invoke-Json -Method "GET" -Url "http://localhost:8087/api/v1/tax/summary/yearly?year=$fy&basis=fy" -Body $null -Headers $authHeaders
Assert-True ($summary.currency -eq "INR_PAISE") "unexpected tax summary currency"

Write-Step "E2E flow completed successfully"
Write-Host (@{
    pipeline = @{
        buy = $enqueueBuy.status
        buy_duplicate = $enqueueBuyDuplicate.status
        sell = $enqueueSell.status
        sell_duplicate = $enqueueSellDuplicate.status
        reward = $enqueueReward.status
        transfer = $enqueueTransfer.status
    }
    ledger_reference_ids = @($buyReferenceId, $sellReferenceId, $rewardReferenceId, $transferReferenceId)
    books_transfer_count = $booksTransfers.count
    income_event_reference_id = $rewardReferenceId
    books_bucket = $books.bucket
    tax_basis = $summary.basis
    fy = $summary.year
} | ConvertTo-Json -Compress)
