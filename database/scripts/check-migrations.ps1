#!/usr/bin/env pwsh
<#
.SYNOPSIS
    Validates, applies, rolls back, and re-applies all Liquibase migrations
    against an ephemeral PostgreSQL 18 container.
#>
[CmdletBinding()]
param()

Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'

$ContainerName = 'openboard-migrations-check-pg'
$ImageName = 'openboard-migrations:test'
$ChangelogFile = 'migrations/changelog/db.changelog-master.yaml'
$RepoRoot = (Resolve-Path (Join-Path -Path $PSScriptRoot -ChildPath '..\..')).Path
$DatabaseDir = Join-Path -Path $RepoRoot -ChildPath 'database'

function Invoke-Docker {
    param(
        [Parameter(Mandatory)]
        [string[]]$Arguments
    )

    & docker @Arguments
    if ($LASTEXITCODE -ne 0) {
        throw "docker $($Arguments -join ' ') failed with exit code $LASTEXITCODE"
    }
}

function Invoke-Liquibase {
    param(
        [Parameter(Mandatory)]
        [string]$Action
    )

    Invoke-Docker @(
        'run', '--rm',
        '--network', "container:$ContainerName",
        $ImageName,
        "--changelog-file=$ChangelogFile",
        '--url=jdbc:postgresql://localhost:5432/openboard',
        '--username=openboard',
        '--password=openboard',
        $Action
    )
}

function Remove-EphemeralPostgres {
    $previous = $ErrorActionPreference
    $ErrorActionPreference = 'Continue'
    try {
        & docker rm -f $ContainerName 2>$null | Out-Null
    }
    finally {
        $ErrorActionPreference = $previous
    }
}

function Wait-ForPostgres {
    $previous = $ErrorActionPreference
    $ErrorActionPreference = 'Continue'
    try {
        for ($attempt = 1; $attempt -le 30; $attempt++) {
            & docker exec $ContainerName pg_isready -U openboard -d openboard 2>$null | Out-Null
            if ($LASTEXITCODE -eq 0) {
                return
            }
            Start-Sleep -Seconds 1
        }
        throw 'PostgreSQL container did not become ready within 30 seconds.'
    }
    finally {
        $ErrorActionPreference = $previous
    }
}

Invoke-Docker @('build', '-t', $ImageName, $DatabaseDir)
Remove-EphemeralPostgres

try {
    Invoke-Docker @(
        'run', '-d', '--rm',
        '--name', $ContainerName,
        '-e', 'POSTGRES_DB=openboard',
        '-e', 'POSTGRES_USER=openboard',
        '-e', 'POSTGRES_PASSWORD=openboard',
        'postgres:18-alpine'
    )

    Wait-ForPostgres
    Invoke-Liquibase 'validate'
    Invoke-Liquibase 'update-testing-rollback'
}
finally {
    Remove-EphemeralPostgres
}
