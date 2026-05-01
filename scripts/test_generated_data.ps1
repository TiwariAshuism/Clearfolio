Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'

function Resolve-RepoRoot {
    <#
    .SYNOPSIS
    Resolve repo root from this script location.
    #>
    return (Resolve-Path (Join-Path $PSScriptRoot '..')).Path
}

function Assert-CommandExists {
    <#
    .SYNOPSIS
    Fail fast if a required command is missing.
    #>
    param(
        [Parameter(Mandatory = $true)]
        [string] $Name
    )

    if (-not (Get-Command $Name -ErrorAction SilentlyContinue)) {
        throw "Required command '$Name' not found in PATH."
    }
}

function Invoke-Step {
    <#
    .SYNOPSIS
    Run a step and print a clear header.
    #>
    param(
        [Parameter(Mandatory = $true)]
        [string] $Title,

        [Parameter(Mandatory = $true)]
        [scriptblock] $ScriptBlock
    )

    Write-Host ""
    Write-Host "==> $Title"
    & $ScriptBlock
}

$repoRoot = Resolve-RepoRoot
Set-Location $repoRoot

Assert-CommandExists -Name 'python'
Assert-CommandExists -Name 'go'

$rootJsonPath = Join-Path $repoRoot 'test_trades_1000.json'
$ledgerJsonPath = Join-Path $repoRoot 'services\ledger-service\testdata\test_trades_1000.json'

Invoke-Step -Title 'Generate deterministic trade data' -ScriptBlock {
    python (Join-Path $repoRoot 'scripts\generate_test_data.py')
}

if (-not (Test-Path -Path $rootJsonPath -PathType Leaf)) {
    throw "Expected '$rootJsonPath' to exist after generation, but it was not found."
}

Invoke-Step -Title 'Copy dataset into ledger-service testdata' -ScriptBlock {
    New-Item -ItemType Directory -Force -Path (Split-Path -Parent $ledgerJsonPath) | Out-Null
    Copy-Item -Force $rootJsonPath $ledgerJsonPath
}

Invoke-Step -Title 'Run tax-service tests' -ScriptBlock {
    Push-Location (Join-Path $repoRoot 'services\tax-service')
    try {
        go test ./...
    } finally {
        Pop-Location
    }
}

Invoke-Step -Title 'Run ledger-service tests' -ScriptBlock {
    Push-Location (Join-Path $repoRoot 'services\ledger-service')
    try {
        go test ./...
    } finally {
        Pop-Location
    }
}

Invoke-Step -Title 'Run portfolio-service tests' -ScriptBlock {
    Push-Location (Join-Path $repoRoot 'services\portfolio-service')
    try {
        go test ./...
    } finally {
        Pop-Location
    }
}

Write-Host ""
Write-Host "All generated-data steps completed successfully."
