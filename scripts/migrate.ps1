Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"

$rootDir = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
Set-Location $rootDir

function Get-ComposeCommand {
    if (Get-Command "docker-compose" -ErrorAction SilentlyContinue) {
        return @("docker-compose")
    }
    return @("docker", "compose")
}

$compose = Get-ComposeCommand

$dbUser = if ($env:DB_USER) { $env:DB_USER } else { "user" }
$dbName = if ($env:DB_NAME) { $env:DB_NAME } else { "crypto_db" }

$migrationsDir = Join-Path $rootDir "shared\db\migrations"
if (-not (Test-Path $migrationsDir)) {
    Write-Host "No migrations directory found at $migrationsDir"
    exit 0
}

$migrations = Get-ChildItem -Path $migrationsDir -Filter "*.sql" | Sort-Object Name
if ($null -eq $migrations -or $migrations.Count -eq 0) {
    Write-Host "No migration files found in shared/db/migrations"
    exit 0
}

foreach ($m in $migrations) {
    Write-Host "Applying migration: $($m.FullName)"
    $sql = Get-Content -Path $m.FullName -Raw

    # Pipe SQL into psql running inside the postgres container.
    $null = $sql | & $compose -f "docker-compose.yaml" exec -T postgres `
        psql -U $dbUser -d $dbName -v ON_ERROR_STOP=1 -f -
}

Write-Host "Migrations applied successfully."

