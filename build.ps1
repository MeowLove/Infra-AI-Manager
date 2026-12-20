$ErrorActionPreference = 'Stop'

$sourceDir = $PSScriptRoot
$outputDir = Join-Path $sourceDir 'release'
New-Item -ItemType Directory -Force -Path $outputDir | Out-Null

Push-Location $sourceDir
try {
    $targetArchitecture = go env GOARCH
    if ($LASTEXITCODE -ne 0) { throw 'Failed to determine the Go target architecture.' }
    go run github.com/tc-hib/go-winres@v0.3.3 simply --manifest none --icon web/logo.png --arch $targetArchitecture --out app_icon
    if ($LASTEXITCODE -ne 0) { throw 'Failed to generate the Windows application icon.' }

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
