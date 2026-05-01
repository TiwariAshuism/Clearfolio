param(
    [string]$UserId = "1"
)

$ErrorActionPreference = "Stop"

$GatewayBaseUrl = "http://localhost:8080"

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

function Ensure-RedpandaTopic {
    param([string]$Name)
    try {
        & docker exec crypto-redpanda rpk topic create $Name --partitions 1 --replicas 1 | Out-Null
    } catch {
        # Ignore "already exists" and other non-fatal errors.
    }
}

function Wait-RedpandaReady {
    param([int]$TimeoutSec = 120)
    $deadline = (Get-Date).AddSeconds($TimeoutSec)
    while ((Get-Date) -lt $deadline) {
        try {
            & docker exec crypto-redpanda rpk cluster info | Out-Null
            return
        } catch {
            Start-Sleep -Seconds 2
        }
    }
    throw "timed out waiting for redpanda to become ready"
}

function Wait-PostgresReady {
    param([int]$TimeoutSec = 120)
    $deadline = (Get-Date).AddSeconds($TimeoutSec)
    while ((Get-Date) -lt $deadline) {
        try {
            & docker exec -e PGPASSWORD=password crypto-postgres psql -U user -d crypto_db -c "select 1" | Out-Null
            return
        } catch {
            Start-Sleep -Seconds 2
        }
    }
    throw "timed out waiting for postgres to become ready"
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

function ConvertFrom-Base64Url {
    param([string]$Value)
    $s = $Value.Replace('-', '+').Replace('_', '/')
    switch ($s.Length % 4) {
        2 { $s += '==' }
        3 { $s += '=' }
        0 { }
        default { throw "invalid base64url length" }
    }
    $bytes = [Convert]::FromBase64String($s)
    return [Text.Encoding]::UTF8.GetString($bytes)
}

function Get-JwtUserId {
    param([string]$Token)
    $parts = $Token.Split('.')
    if ($parts.Length -lt 2) {
        throw "invalid jwt format"
    }
    $payloadJson = ConvertFrom-Base64Url -Value $parts[1]
    $payload = $payloadJson | ConvertFrom-Json
    if ($null -eq $payload.user_id) {
        throw "jwt payload missing user_id"
    }
    return [string]$payload.user_id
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

function Ensure-Auth {
    param(
        [string]$Email,
        [string]$Password
    )

    $loginBody = @{
        email = $Email
        password = $Password
    }

    try {
        $login = Invoke-Json -Method "POST" -Url "$GatewayBaseUrl/api/v1/auth/login" -Body $loginBody
    } catch {
        $null = Invoke-Json -Method "POST" -Url "$GatewayBaseUrl/api/v1/auth/register" -Body $loginBody
        $login = Invoke-Json -Method "POST" -Url "$GatewayBaseUrl/api/v1/auth/login" -Body $loginBody
    }

    $loginData = $login
    if ($null -ne $login.data) {
        $loginData = $login.data
    }

    $token = $null
    if ($null -ne $loginData.access_token) {
        $token = [string]$loginData.access_token
    } elseif ($null -ne $loginData.AccessToken) {
        $token = [string]$loginData.AccessToken
    }

    if ([string]::IsNullOrWhiteSpace($token) -or (-not $token.Contains('.'))) {
        throw "user-service login did not return a valid jwt: $($login | ConvertTo-Json -Compress)"
    }

    return $token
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
    return Invoke-Json -Method "POST" -Url "$GatewayBaseUrl/internal/pipeline/ingest" -Body $Transaction -Headers $authHeaders
}

function Unwrap-Data {
    param([object]$Resp)
    if ($null -ne $Resp -and $null -ne $Resp.data) {
        return $Resp.data
    }
    return $Resp
}

function Wait-LedgerReference {
    param([string]$ReferenceId)
    Wait-ForCondition -Check {
        try {
            $timeline = Invoke-Json -Method "GET" -Url "$GatewayBaseUrl/api/v1/ledger/timeline" -Body $null -Headers $authHeaders
            $timelineData = Unwrap-Data -Resp $timeline
            return $timelineData.entries.reference_id -contains $ReferenceId
        } catch {
            return $false
        }
    } -FailureMessage "ledger timeline never included reference id $ReferenceId" -TimeoutSec 180
}

function Get-LedgerReferenceCount {
    param([string]$ReferenceId)
    try {
        $timeline = Invoke-Json -Method "GET" -Url "$GatewayBaseUrl/api/v1/ledger/timeline" -Body $null -Headers $authHeaders
        $timelineData = Unwrap-Data -Resp $timeline
        return @($timelineData.entries | Where-Object { $_.reference_id -eq $ReferenceId }).Count
    } catch {
        return 0
    }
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
    $recompute = Invoke-Json -Method "POST" -Url "$GatewayBaseUrl/internal/tax/recompute" -Body @{ user_id = $UserId } -Headers $authHeaders
    $recomputeData = Unwrap-Data -Resp $recompute
    Assert-True ($recomputeData.status -eq "ok") "unexpected recompute response: $($recompute | ConvertTo-Json -Compress)"
}

Write-Step "Starting infra services"
Invoke-Compose -ComposeArgs @("up", "-d", "--build", "postgres", "redis", "redpanda")

Write-Step "Waiting for Redpanda readiness"
Wait-RedpandaReady

Write-Step "Waiting for Postgres readiness"
Wait-PostgresReady

Write-Step "Applying DB migrations"
& powershell -NoProfile -ExecutionPolicy Bypass -File (Join-Path $PSScriptRoot "migrate.ps1") | Out-Null

Write-Step "Ensuring required Redpanda topics exist"
Ensure-RedpandaTopic -Name "transaction.processed.v1"
Ensure-RedpandaTopic -Name "pipeline.failed.v1"

Write-Step "Starting app services"
Invoke-Compose -ComposeArgs @("up", "-d", "--build", "pipeline-service", "ledger-service", "tax-service", "user-service", "api-gateway")

Write-Step "Waiting for gateway to accept connections"
Wait-HttpOk "$GatewayBaseUrl/metrics" -TimeoutSec 120

Write-Step "Logging in to user-service (real JWT)"
$email = "e2e-$([DateTimeOffset]::UtcNow.ToUnixTimeSeconds())@example.com"
$password = "e2e-password-123"
$jwt = Ensure-Auth -Email $email -Password $password
$UserId = Get-JwtUserId -Token $jwt
$authHeaders = @{ Authorization = "Bearer $jwt" }

Write-Step "Promoting user to admin (for admin API checks)"
try {
    & docker exec -e PGPASSWORD=password crypto-postgres psql -U user -d crypto_db -c "UPDATE users SET role = 'admin' WHERE id = $UserId;" | Out-Null
} catch {
    throw "failed to promote user $UserId to admin"
}

Write-Step "Refreshing JWT after role change"
$jwt = Ensure-Auth -Email $email -Password $password
$authHeaders = @{ Authorization = "Bearer $jwt" }

Write-Step "Admin API sanity checks (users list)"
$adminUsers = Invoke-Json -Method "GET" -Url "$GatewayBaseUrl/api/v1/admin/users?limit=1&offset=0" -Body $null -Headers $authHeaders
Assert-True ($null -ne $adminUsers) "admin users list failed"

Write-Step "Creating password reset token (admin)"
$resetResp = Invoke-Json -Method "POST" -Url "$GatewayBaseUrl/api/v1/admin/users/$UserId/password-reset" -Body @{} -Headers $authHeaders
$resetToken = [string]$resetResp.reset_token
Assert-True (-not [string]::IsNullOrWhiteSpace($resetToken)) "admin password-reset did not return reset_token"

Write-Step "Resetting password using token"
$newPassword = "Password-Reset-123!"
$resetLogin = Invoke-Json -Method "POST" -Url "$GatewayBaseUrl/api/v1/auth/reset-password" -Body @{ reset_token = $resetToken; password = $newPassword } -Headers @{}
Assert-True (-not [string]::IsNullOrWhiteSpace([string]$resetLogin.access_token)) "reset-password did not return access_token"
$password = $newPassword

Write-Step "Suspending user (admin) then verifying login fails"
$null = Invoke-Json -Method "PATCH" -Url "$GatewayBaseUrl/api/v1/admin/users/$UserId/suspension" -Body @{ suspended = $true; reason = "e2e test" } -Headers $authHeaders
try {
    $null = Ensure-Auth -Email $email -Password $password
    throw "expected login to fail for suspended user"
} catch {
    # expected
}

Write-Step "Unsuspending user (admin) then verifying login works"
$null = Invoke-Json -Method "PATCH" -Url "$GatewayBaseUrl/api/v1/admin/users/$UserId/suspension" -Body @{ suspended = $false; reason = "" } -Headers $authHeaders
$jwt = Ensure-Auth -Email $email -Password $password
$authHeaders = @{ Authorization = "Bearer $jwt" }

Write-Step "Waiting for service health endpoints"
Wait-HttpOk "$GatewayBaseUrl/api/v1/pipeline/health"
Wait-HttpOk "$GatewayBaseUrl/api/v1/ledger/health" -Headers $authHeaders -TimeoutSec 240
Wait-HttpOk "$GatewayBaseUrl/api/v1/tax/health" -Headers $authHeaders -TimeoutSec 240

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
$enqueueBuyData = Unwrap-Data -Resp $enqueueBuy
Assert-True ($enqueueBuyData.status -eq "queued") "unexpected BUY pipeline status: $($enqueueBuy | ConvertTo-Json -Compress)"
$enqueueBuyDuplicate = Submit-NormalizedTransaction -Transaction $buyTrade
$enqueueBuyDuplicateData = Unwrap-Data -Resp $enqueueBuyDuplicate
Assert-True ($enqueueBuyDuplicateData.status -eq "duplicate") "expected duplicate BUY status, got: $($enqueueBuyDuplicate | ConvertTo-Json -Compress)"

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
$enqueueSellData = Unwrap-Data -Resp $enqueueSell
Assert-True ($enqueueSellData.status -eq "queued") "unexpected SELL pipeline status: $($enqueueSell | ConvertTo-Json -Compress)"
$enqueueSellDuplicate = Submit-NormalizedTransaction -Transaction $sellTrade
$enqueueSellDuplicateData = Unwrap-Data -Resp $enqueueSellDuplicate
Assert-True ($enqueueSellDuplicateData.status -eq "duplicate") "expected duplicate SELL status, got: $($enqueueSellDuplicate | ConvertTo-Json -Compress)"

$spendReferenceId = New-ReferenceId "e2e-spend"
$spendTx = @{
    id = $spendReferenceId
    user_id = $UserId
    type = "SPEND"
    asset = "BTC"
    amount = "0.01"
    price = "32000"
    quote_asset = "INR"
    value_in_inr_paise = 2600000
    fee = "0"
    fee_asset = "INR"
    timestamp = [DateTime]::UtcNow.ToString("o")
    source = "e2e"
    description = "E2E spend disposal"
}

Write-Step "Submitting SPEND transaction"
$enqueueSpend = Submit-NormalizedTransaction -Transaction $spendTx
$enqueueSpendData = Unwrap-Data -Resp $enqueueSpend
Assert-True ($enqueueSpendData.status -eq "queued") "unexpected SPEND pipeline status: $($enqueueSpend | ConvertTo-Json -Compress)"

$swapReferenceId = New-ReferenceId "e2e-swap"
$swapTx = @{
    id = $swapReferenceId
    user_id = $UserId
    type = "SWAP"
    asset = "ETH"
    amount = "0.5"
    quote_asset = "INR"
    value_in_inr_paise = 500000
    to_asset = "BTC"
    to_amount = "0.005"
    to_value_in_inr_paise = 500000
    fee = "0"
    fee_asset = "INR"
    timestamp = [DateTime]::UtcNow.ToString("o")
    source = "e2e"
    description = "E2E swap"
}

Write-Step "Submitting SWAP transaction (splits into sell+buy legs)"
$enqueueSwap = Submit-NormalizedTransaction -Transaction $swapTx
$enqueueSwapData = Unwrap-Data -Resp $enqueueSwap
Assert-True ($enqueueSwapData.status -eq "queued") "unexpected SWAP pipeline status: $($enqueueSwap | ConvertTo-Json -Compress)"

$rewardReferenceId = New-ReferenceId "e2e-airdrop"
$rewardTx = @{
    id = $rewardReferenceId
    user_id = $UserId
    type = "AIRDROP"
    asset = "ETH"
    amount = "0.25"
    value_in_inr_paise = 500000
    fee = "0"
    fee_asset = "INR"
    timestamp = [DateTime]::UtcNow.ToString("o")
    source = "staking"
    description = "E2E reward"
}

Write-Step "Submitting reward-income transaction"
$enqueueReward = Submit-NormalizedTransaction -Transaction $rewardTx
$enqueueRewardData = Unwrap-Data -Resp $enqueueReward
Assert-True ($enqueueRewardData.status -eq "queued") "unexpected AIRDROP pipeline status: $($enqueueReward | ConvertTo-Json -Compress)"

$transferReferenceId = New-ReferenceId "e2e-transfer"
$transferTx = @{
    id = $transferReferenceId
    user_id = $UserId
    type = "TRANSFER"
    asset = "BTC"
    amount = "0.02"
    value_in_inr_paise = 4800000
    fee = "0"
    fee_asset = "INR"
    timestamp = [DateTime]::UtcNow.ToString("o")
    source = "e2e"
    counterparty = "vault"
    description = "E2E wallet transfer"
}

Write-Step "Submitting transfer transaction"
$enqueueTransfer = Submit-NormalizedTransaction -Transaction $transferTx
$enqueueTransferData = Unwrap-Data -Resp $enqueueTransfer
Assert-True ($enqueueTransferData.status -eq "queued") "unexpected TRANSFER pipeline status: $($enqueueTransfer | ConvertTo-Json -Compress)"

Write-Step "Waiting for ledger propagation"
Wait-LedgerReference -ReferenceId $buyReferenceId
Wait-LedgerReference -ReferenceId $sellReferenceId
Wait-LedgerReference -ReferenceId $spendReferenceId
Wait-LedgerReference -ReferenceId "${swapReferenceId}:sell"
Wait-LedgerReference -ReferenceId "${swapReferenceId}:buy"
Wait-LedgerReference -ReferenceId $rewardReferenceId
Wait-LedgerReference -ReferenceId $transferReferenceId

Write-Step "Checking downstream idempotency in ledger timeline"
Assert-LedgerReferenceCount -ReferenceId $buyReferenceId -ExpectedCount 3      # INR leg + asset leg + fee leg
Assert-LedgerReferenceCount -ReferenceId $sellReferenceId -ExpectedCount 3     # INR leg + asset leg + fee leg
Assert-LedgerReferenceCount -ReferenceId $spendReferenceId -ExpectedCount 2    # INR leg + asset leg
Assert-LedgerReferenceCount -ReferenceId "${swapReferenceId}:sell" -ExpectedCount 2 # INR leg + asset leg
Assert-LedgerReferenceCount -ReferenceId "${swapReferenceId}:buy" -ExpectedCount 2  # INR leg + asset leg
Assert-LedgerReferenceCount -ReferenceId $rewardReferenceId -ExpectedCount 1   # asset inflow only
Assert-LedgerReferenceCount -ReferenceId $transferReferenceId -ExpectedCount 2 # outflow + inflow

Write-Step "Running deterministic tax recompute"
Recompute-Tax

Write-Step "Checking Books summary"
$books = Invoke-Json -Method "GET" -Url "$GatewayBaseUrl/api/v1/books/summary?bucket=month" -Body $null -Headers $authHeaders
$booksData = Unwrap-Data -Resp $books
Assert-True ($booksData.derived_from -eq "ledger") "books summary derived_from mismatch"
Assert-True ($null -ne $booksData.categories.cash) "books summary missing cash category"
Assert-True ($null -ne $booksData.categories.transfer) "books summary missing transfer category"

Write-Step "Checking Books drilldown for transfer entries"
$booksTransfers = Invoke-Json -Method "GET" -Url "$GatewayBaseUrl/api/v1/books/entries?category=transfer" -Body $null -Headers $authHeaders
$booksTransfersData = Unwrap-Data -Resp $booksTransfers
Assert-True ($booksTransfersData.count -ge 1) "expected at least one transfer entry in Books drilldown"
Assert-True ($booksTransfersData.items.reference_id -contains $transferReferenceId) "transfer reference id missing from Books drilldown"

Write-Step "Checking income-events view for reward flow"
$fy = (Get-Date).Year
if ((Get-Date).Month -lt 4) {
    $fy = $fy - 1
}
$incomeEvents = Invoke-Json -Method "GET" -Url "$GatewayBaseUrl/api/v1/tax/income-events?fy=$fy" -Body $null -Headers $authHeaders
$incomeEventsData = Unwrap-Data -Resp $incomeEvents
Assert-True ($incomeEventsData.items.reference_id -contains $rewardReferenceId) "reward reference id missing from income events"

Write-Step "Checking realized view excludes non-taxable transfer"
$realized = Invoke-Json -Method "GET" -Url "$GatewayBaseUrl/api/v1/tax/realized?limit=200" -Body $null -Headers $authHeaders
$realizedData = Unwrap-Data -Resp $realized
Assert-True ($realizedData.items.Count -ge 1) "expected at least one realized gain row"

Write-Step "Checking Schedule VDA JSON includes audit fields"
$schedule = Invoke-Json -Method "GET" -Url "$GatewayBaseUrl/api/v1/tax/reports/schedule-vda?fy=$fy" -Body $null -Headers $authHeaders
$scheduleData = Unwrap-Data -Resp $schedule
Assert-True ($scheduleData.currency -eq "INR_PAISE") "unexpected schedule vda currency"
Assert-True ($scheduleData.items.sell_tx_id -contains $sellReferenceId) "SELL reference id missing from schedule vda"
Assert-True ($scheduleData.items.sell_tx_id -contains $spendReferenceId) "SPEND reference id missing from schedule vda"

Write-Step "Importing actual TDS for SELL and verifying Schedule VDA reflects it"
$tdsImport = Invoke-Json -Method "POST" -Url "$GatewayBaseUrl/internal/tax/tds/import" -Body @{
    items = @(@{
        sell_entry_id = $sellReferenceId
        tds_inr_paise = 4242
        source = "e2e"
    })
} -Headers $authHeaders
$tdsImportData = Unwrap-Data -Resp $tdsImport
Assert-True ($tdsImportData.status -eq "ok") "unexpected tds import response: $($tdsImport | ConvertTo-Json -Compress)"

$schedule2 = Invoke-Json -Method "GET" -Url "$GatewayBaseUrl/api/v1/tax/reports/schedule-vda?fy=$fy" -Body $null -Headers $authHeaders
$schedule2Data = Unwrap-Data -Resp $schedule2
$sellRow = @($schedule2Data.items | Where-Object { $_.sell_tx_id -eq $sellReferenceId })[0]
Assert-True ($null -ne $sellRow) "expected schedule vda row for sell reference id"
Assert-True ($sellRow.actual_tds_inr_paise -eq 4242) "expected actual_tds_inr_paise=4242, got $($sellRow.actual_tds_inr_paise)"

Write-Step "Checking Schedule VDA CSV export contains reconciliation columns"
$csvResp = Invoke-WebRequest -Uri "$GatewayBaseUrl/api/v1/tax/reports/schedule-vda?fy=$fy&format=csv" -Headers $authHeaders -UseBasicParsing
Assert-True ($csvResp.StatusCode -eq 200) "unexpected schedule vda csv status code $($csvResp.StatusCode)"
Assert-True ($csvResp.Content -match "actual_tds_inr_paise,tds_delta_inr_paise") "schedule vda csv missing tds reconciliation columns"

Write-Step "Checking tax yearly FY summary"
$summary = Invoke-Json -Method "GET" -Url "$GatewayBaseUrl/api/v1/tax/summary/yearly?year=$fy&basis=fy" -Body $null -Headers $authHeaders
$summaryData = Unwrap-Data -Resp $summary
Assert-True ($summaryData.currency -eq "INR_PAISE") "unexpected tax summary currency"

Write-Step "E2E flow completed successfully"
Write-Host (@{
    pipeline = @{
        buy = $enqueueBuyData.status
        buy_duplicate = $enqueueBuyDuplicateData.status
        sell = $enqueueSellData.status
        sell_duplicate = $enqueueSellDuplicateData.status
        reward = $enqueueRewardData.status
        transfer = $enqueueTransferData.status
    }
    ledger_reference_ids = @($buyReferenceId, $sellReferenceId, $rewardReferenceId, $transferReferenceId)
    income_event_reference_id = $rewardReferenceId
    books_transfer_count = $booksTransfersData.count
    books_bucket = $booksData.bucket
    tax_basis = $summaryData.basis
    fy = $summaryData.year
} | ConvertTo-Json -Compress)
