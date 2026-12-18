$ErrorActionPreference = 'Stop'

$sourceDir = $PSScriptRoot
$outputDir = Join-Path (Split-Path $sourceDir -Parent) 'release'
New-Item -ItemType Directory -Force -Path $outputDir | Out-Null

Push-Location $sourceDir
try {
    go test -tags gui ./...
    go test -tags mcp ./...
    go build -tags gui -trimpath -ldflags='-s -w -H=windowsgui' -o (Join-Path $outputDir 'infra-ai-manager.exe') .
    go build -tags mcp -trimpath -ldflags='-s -w' -o (Join-Path $outputDir 'infra-ai-manager-mcp.exe') .
}
finally {
    Pop-Location
}

Get-ChildItem -LiteralPath $outputDir -Filter '*.exe' |
    Where-Object { $_.Name -in @('infra-ai-manager.exe', 'infra-ai-manager-mcp.exe') } |
    Select-Object Name, Length, FullName
