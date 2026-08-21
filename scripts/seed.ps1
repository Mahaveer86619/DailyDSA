# Thin wrapper around `go run ./cmd/seed` for PowerShell. Forwards all args:
#   .\scripts\seed.ps1 -reset
$ErrorActionPreference = "Stop"
Set-Location (Split-Path $PSScriptRoot -Parent)
go run ./cmd/seed @args
