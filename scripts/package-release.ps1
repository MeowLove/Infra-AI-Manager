param(
    [string]$Version = 'v3.5.0'
)

$ErrorActionPreference = 'Stop'

if ($Version -notmatch '^v[0-9]+\.[0-9]+\.[0-9]+$') {
    throw 'Version must use the form v1.2.3.'
}

$sourceDir = [IO.Path]::GetFullPath((Join-Path $PSScriptRoot '..'))
$releaseDir = Join-Path $sourceDir 'release'
$desktopExe = Join-Path $releaseDir 'infra-ai-manager.exe'
$mcpExe = Join-Path $releaseDir 'infra-ai-manager-mcp.exe'
$archiveName = "Infra-AI-Manager-$Version-windows-amd64.zip"
$archivePath = Join-Path $releaseDir $archiveName
$stageDir = Join-Path $releaseDir ".package-stage-$PID"
$createdStage = $false
$files = @(
    'infra-ai-manager.exe',
    'infra-ai-manager-mcp.exe',
    'README.md',
    'README_CN.md',
    'CHANGELOG.md',
    'docs/MCP-REFERENCE.md',
    'docs/img/Demo-Servers.jpg',
    'docs/img/Demo-Application.jpg',
    'docs/img/Demo-AI-Authorization.jpg',
    'docs/img/Demo-Backup-Recovery.jpg',
    'docs/img/Demo-Workspaces.jpg',
    'LICENSE'
)

if ($Version -ne 'v3.5.0') {
    throw 'Update the release documentation and package version before packaging a different version.'
}

Push-Location $sourceDir
try {
    $targetArchitecture = go env GOARCH
    if ($LASTEXITCODE -ne 0 -or $targetArchitecture -ne 'amd64') {
        throw 'The Windows release package requires the amd64 Go architecture.'
    }
    & (Join-Path $PSScriptRoot 'build.ps1')

    $reportedVersion = (& $mcpExe version | Out-String).Trim()
    if ($LASTEXITCODE -ne 0 -or $reportedVersion -ne "Infra AI Manager $Version") {
        throw "The MCP executable version does not match $Version."
    }

    if (Test-Path -LiteralPath $stageDir) {
        throw "Package staging directory already exists: $stageDir"
    }

    New-Item -ItemType Directory -Path $stageDir | Out-Null
    $createdStage = $true
    foreach ($file in $files) {
        $sourcePath = if ($file -like '*.exe') { Join-Path $releaseDir $file } else { Join-Path $sourceDir $file }
        if (-not (Test-Path -LiteralPath $sourcePath -PathType Leaf)) {
            throw "Release input is missing: $sourcePath"
        }
        $destination = Join-Path $stageDir $file
        New-Item -ItemType Directory -Force -Path (Split-Path -Parent $destination) | Out-Null
        Copy-Item -LiteralPath $sourcePath -Destination $destination
    }

    Compress-Archive -Path (Join-Path $stageDir '*') -DestinationPath $archivePath -CompressionLevel Optimal -Force
    $archive = [IO.Compression.ZipFile]::OpenRead($archivePath)
    try {
        $entries = @($archive.Entries | Where-Object { -not $_.FullName.EndsWith('/') } | ForEach-Object { $_.FullName.Replace([char]92, [char]47) })
    }
    finally { $archive.Dispose() }
    if ($entries.Count -ne $files.Count) {
        throw 'The package archive failed its file-count check.'
    }
    foreach ($file in $files) {
        if ($file -notin $entries) { throw "The package archive is missing $file." }
    }
    if ($entries -match '(^|/)(data|webview2|backups?)(/|$)|\.sqlite($|-)|\.db($|-)') {
        throw 'The package archive contains a runtime-data path.'
    }

    Get-FileHash -LiteralPath $archivePath -Algorithm SHA256 | Select-Object Algorithm, Hash, Path
}
finally {
    if ($createdStage -and (Test-Path -LiteralPath $stageDir)) {
        Remove-Item -LiteralPath $stageDir -Recurse -Force
    }
    Pop-Location
}
