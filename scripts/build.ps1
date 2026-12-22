$ErrorActionPreference = 'Stop'

$sourceDir = [IO.Path]::GetFullPath((Join-Path $PSScriptRoot '..'))
$outputDir = Join-Path $sourceDir 'release'
New-Item -ItemType Directory -Force -Path $outputDir | Out-Null

Push-Location $sourceDir
try {
    $targetArchitecture = go env GOARCH
    if ($LASTEXITCODE -ne 0) { throw 'Failed to determine the Go target architecture.' }
    go run github.com/tc-hib/go-winres@v0.3.3 simply --manifest none --icon cmd/infra-ai-manager/web/logo.png --arch $targetArchitecture --out cmd/infra-ai-manager/app_icon
    if ($LASTEXITCODE -ne 0) { throw 'Failed to generate the Windows application icon.' }

    go test -tags gui ./...
    if ($LASTEXITCODE -ne 0) { throw 'GUI tests failed.' }
    go test -tags mcp ./...
    if ($LASTEXITCODE -ne 0) { throw 'MCP tests failed.' }
    go build -tags gui -trimpath -ldflags='-s -w -H=windowsgui' -o (Join-Path $outputDir 'infra-ai-manager.exe') ./cmd/infra-ai-manager
    if ($LASTEXITCODE -ne 0) { throw 'GUI build failed.' }
    go build -tags mcp -trimpath -ldflags='-s -w' -o (Join-Path $outputDir 'infra-ai-manager-mcp.exe') ./cmd/infra-ai-manager
    if ($LASTEXITCODE -ne 0) { throw 'MCP build failed.' }
}
finally {
    Pop-Location
}

Get-ChildItem -LiteralPath $outputDir -Filter '*.exe' |
    Where-Object { $_.Name -in @('infra-ai-manager.exe', 'infra-ai-manager-mcp.exe') } |
    Select-Object Name, Length, FullName
