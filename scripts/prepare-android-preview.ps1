param(
    [string]$SdkRoot = $env:ANDROID_HOME,
    [string]$Apk = (Join-Path $PSScriptRoot '../android/app/build/outputs/apk/preview/app-preview.apk')
)
$ErrorActionPreference = 'Stop'
$root = (Resolve-Path (Join-Path $PSScriptRoot '..')).Path
$site = Join-Path $root 'website'
$tools = Join-Path $SdkRoot 'build-tools/35.0.0'
$manifest = Join-Path $site 'android-version.json'
$redirects = Join-Path $site '_redirects'
$Apk = (Resolve-Path -LiteralPath $Apk).Path

# Public fingerprint of the original sideloaded Android preview. No private
# credentials are needed to verify this. A new debug keystore cannot upgrade it.
$expected = '152bb3ce6bc1398601b362173c750140531b6a80aa6c3451360a9786a3b5ace3'
$cert = & "$tools/apksigner.bat" verify --print-certs $Apk
if ($LASTEXITCODE -ne 0 -or -not ($cert -match "certificate SHA-256 digest: $expected$")) {
    throw 'APK signature does not match the installed Android preview.'
}
$badging = & "$tools/aapt.exe" dump badging $Apk
if ($LASTEXITCODE -ne 0 -or $badging -match '^application-debuggable') { throw 'Use a non-debuggable preview APK.' }
if ($badging[0] -notmatch "^package: name='com\.papacs\.snaptrans' versionCode='(\d+)' versionName='(\d+\.\d+\.\d+)'") {
    throw 'Unexpected APK metadata.'
}
$code = [int]$Matches[1]
$version = $Matches[2]
$hash = (Get-FileHash -LiteralPath $Apk -Algorithm SHA256).Hash.ToLowerInvariant()
if (Test-Path -LiteralPath $manifest) {
    $old = Get-Content -LiteralPath $manifest -Raw | ConvertFrom-Json
    if ($old.versionCode -gt $code -or ($old.versionCode -eq $code -and $old.sha256 -ne $hash) -or
        ($old.versionName -eq $version -and $old.versionCode -ne $code)) {
        throw 'Bump both versionCode and versionName before replacing an existing build.'
    }
}
$name = "snapTrans-Android-$version.apk"
$dest = Join-Path (New-Item -ItemType Directory -Force -Path (Join-Path $root 'dist')).FullName $name
if ((Test-Path -LiteralPath $dest) -and (Get-FileHash -LiteralPath $dest).Hash -ne $hash) {
    throw 'An APK with this version already exists in dist.'
}
Copy-Item -LiteralPath $Apk -Destination $dest
if ((Get-FileHash -LiteralPath $dest).Hash -ne $hash) { throw 'APK copy failed verification.' }
$url = "https://github.com/papacs/snapTrans/releases/download/android-v$version/$name"
$lines = if (Test-Path -LiteralPath $redirects) {
    Get-Content -LiteralPath $redirects | Where-Object { $_ -notmatch '^/android\s' }
}
$encoding = [System.Text.UTF8Encoding]::new($false)
[IO.File]::WriteAllLines($redirects, [string[]](@("/android $url 302") + @($lines | Where-Object { $null -ne $_ })), $encoding)
$json = [ordered]@{
    packageName = 'com.papacs.snaptrans'
    versionCode = $code
    versionName = $version
    sha256 = $hash
} | ConvertTo-Json
[IO.File]::WriteAllText($manifest, $json + [Environment]::NewLine, $encoding)
Write-Output $dest
Write-Output $url
Write-Output $hash
