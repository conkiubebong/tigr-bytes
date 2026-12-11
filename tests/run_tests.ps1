# Runs the tigr-bytes tests from a clean checkout. Usage: powershell -NoProfile -File tests/run_tests.ps1
# Set DAOMAI to the compiler path when daomai is not on PATH.
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$daomai = if ($env:DAOMAI) { $env:DAOMAI } else { 'daomai' }
Push-Location $root
try {
    $failed = 0
    foreach ($test in 'tests/test_unit.tg', 'tests/test_golden.tg') {
        & $daomai run --path . --path tests $test
        if ($LASTEXITCODE -ne 0) { Write-Host "FAILED $test"; $failed++ }
    }
    if ($failed -gt 0) { exit 1 }
    Write-Host 'all tests passed'
} finally { Pop-Location }