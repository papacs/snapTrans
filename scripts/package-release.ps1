[CmdletBinding()]
param(
    [Parameter(Mandatory = $true)]
    [ValidatePattern('^v?\d+\.\d+\.\d+(?:-[0-9A-Za-z.-]+)?$')]
    [string]$Version,

    [string]$RapidOCRSource = "build/bin/RapidOCR-json_v0.2.0",

    [string]$OutputDirectory = "dist",

    [ValidatePattern('^[^\\/:*?"<>|\r\n]+\.exe$')]
    [string]$ExecutableName = "snapTrans.exe",

    [switch]$SkipBuild
)

$ErrorActionPreference = "Stop"
. (Join-Path $PSScriptRoot 'build-identity.ps1')
. (Join-Path $PSScriptRoot 'build-common.ps1')
$repoRoot = (Resolve-Path -LiteralPath (Join-Path $PSScriptRoot "..")).Path
$normalizedVersion = $Version.TrimStart("v")
$packageName = "snapTrans-v$normalizedVersion-windows-x64"

$appVersionPath = Join-Path $repoRoot "internal/version/version.go"
$appSource = Get-Content -Raw -LiteralPath $appVersionPath
$versionMatch = [regex]::Match($appSource, 'const Number = "([^"]+)"')
if (-not $versionMatch.Success) {
    throw "Could not read version from $appVersionPath"
}
if ($versionMatch.Groups[1].Value -ne $normalizedVersion) {
    throw "Requested version $normalizedVersion does not match version $($versionMatch.Groups[1].Value)"
}
$frontend = Get-Content -Raw -Encoding UTF8 -LiteralPath (Join-Path $repoRoot 'frontend/package.json') | ConvertFrom-Json
$windows = Get-Content -Raw -Encoding UTF8 -LiteralPath (Join-Path $repoRoot 'wails.json') | ConvertFrom-Json
$notes = Get-Content -Encoding UTF8 -LiteralPath (Join-Path $repoRoot 'docs/RELEASE-NOTES.md') -TotalCount 1
if ($frontend.version -cne $normalizedVersion -or $windows.info.productVersion -ne ($normalizedVersion -split '-')[0] -or $notes -cne "# snapTrans v$normalizedVersion") {
    throw 'Version mismatch in frontend/package.json, wails.json or docs/RELEASE-NOTES.md'
}

if (-not [IO.Path]::IsPathRooted($RapidOCRSource)) {
    $RapidOCRSource = Join-Path $repoRoot $RapidOCRSource
}
if (-not (Test-Path -LiteralPath $RapidOCRSource) -and
    [IO.Path]::GetFullPath($RapidOCRSource) -eq [IO.Path]::GetFullPath((Join-Path $repoRoot 'build/bin/RapidOCR-json_v0.2.0'))) {
    & (Join-Path $PSScriptRoot 'ensure-rapidocr.ps1')
}
$rapidOCRPath = (Resolve-Path -LiteralPath $RapidOCRSource).Path
$rapidOCRExecutable = Join-Path $rapidOCRPath "RapidOCR-json.exe"
$rapidOCRModels = Join-Path $rapidOCRPath "models"
if (-not (Test-Path -LiteralPath $rapidOCRExecutable -PathType Leaf)) {
    throw "RapidOCR-json.exe was not found at $rapidOCRExecutable"
}
if (-not (Test-Path -LiteralPath $rapidOCRModels -PathType Container)) {
    throw "RapidOCR models were not found at $rapidOCRModels"
}

$sourceDigest = Get-SnapTransSourceDigest -RepoRoot $repoRoot
$buildIdentity = (Get-Date).ToUniversalTime().ToString('yyyyMMddTHHmmssZ') + '-' + $sourceDigest
if (-not $SkipBuild) {
    Invoke-SnapTransWailsBuild -RepoRoot $repoRoot -BuildArguments @('-o', $ExecutableName, '-ldflags', "-X snaptrans/internal/desktop.buildID=$buildIdentity")
}

$executablePath = Join-Path $repoRoot "build/bin/$ExecutableName"
if (-not (Test-Path -LiteralPath $executablePath -PathType Leaf)) {
    throw "snapTrans.exe was not found at $executablePath"
}
$metadata = & go version -m $executablePath
if ($LASTEXITCODE -ne 0) { throw 'Could not inspect executable build identity' }
$buildIdentity = Assert-SnapTransBuildIdentity -Metadata ($metadata -join "`n") -ExpectedDigest (Get-SnapTransSourceDigest -RepoRoot $repoRoot)

if (-not [IO.Path]::IsPathRooted($OutputDirectory)) {
    $OutputDirectory = Join-Path $repoRoot $OutputDirectory
}
$outputRoot = [IO.Path]::GetFullPath($OutputDirectory)
$packageRoot = [IO.Path]::GetFullPath((Join-Path $outputRoot $packageName))
$archivePath = [IO.Path]::GetFullPath((Join-Path $outputRoot "$packageName.zip"))
$checksumPath = [IO.Path]::GetFullPath((Join-Path $outputRoot "SHA256SUMS.txt"))

$outputPrefix = $outputRoot.TrimEnd([IO.Path]::DirectorySeparatorChar) + [IO.Path]::DirectorySeparatorChar
if (-not $packageRoot.StartsWith($outputPrefix, [StringComparison]::OrdinalIgnoreCase)) {
    throw "Package path escaped the output directory: $packageRoot"
}

New-Item -ItemType Directory -Force -Path $outputRoot | Out-Null
if (Test-Path -LiteralPath $packageRoot) {
    Remove-Item -LiteralPath $packageRoot -Recurse -Force
}
if (Test-Path -LiteralPath $archivePath) {
    Remove-Item -LiteralPath $archivePath -Force
}
if (Test-Path -LiteralPath $checksumPath) {
    Remove-Item -LiteralPath $checksumPath -Force
}

New-Item -ItemType Directory -Path $packageRoot | Out-Null
Copy-Item -LiteralPath $executablePath -Destination (Join-Path $packageRoot "snapTrans.exe")
Copy-Item -LiteralPath $rapidOCRPath -Destination (Join-Path $packageRoot "RapidOCR-json_v0.2.0") -Recurse
Copy-Item -LiteralPath (Join-Path $repoRoot "LICENSE") -Destination $packageRoot
Copy-Item -LiteralPath (Join-Path $repoRoot "README.md") -Destination $packageRoot
Copy-Item -LiteralPath (Join-Path $repoRoot "THIRD-PARTY-NOTICES.md") -Destination $packageRoot
Copy-Item -LiteralPath (Join-Path $repoRoot "docs/RELEASE-NOTES.md") -Destination (Join-Path $packageRoot "RELEASE-NOTES.md")
Copy-Item -LiteralPath (Join-Path $repoRoot "scripts/Check-install.cmd") -Destination $packageRoot
$guide = Get-Content -Raw -Encoding UTF8 -LiteralPath (Join-Path $repoRoot 'docs/START-HERE.txt')
[IO.File]::WriteAllText((Join-Path $packageRoot 'START-HERE.txt'), $guide, [Text.UTF8Encoding]::new($true))
Set-Content -LiteralPath (Join-Path $packageRoot 'BUILD.txt') -Value "Version: $normalizedVersion`nBuild: $buildIdentity" -Encoding ascii

Compress-Archive -LiteralPath $packageRoot -DestinationPath $archivePath -CompressionLevel Optimal
$archiveHash = (Get-FileHash -LiteralPath $archivePath -Algorithm SHA256).Hash.ToLowerInvariant()
"$archiveHash  $([IO.Path]::GetFileName($archivePath))" | Set-Content -LiteralPath $checksumPath -Encoding ascii

Write-Output "Package: $archivePath"
Write-Output "Checksum: $checksumPath"
Write-Output "Build: $buildIdentity"
