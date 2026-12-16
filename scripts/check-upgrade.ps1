# Test the actual v0.2.1 stores against this checkout, using only synthetic data.
$ErrorActionPreference = 'Stop'
$repo = (Resolve-Path (Join-Path $PSScriptRoot '..')).Path
Push-Location $repo
try {
    $revision = 'fd13f2ea6b0e993434dfcbcb00817bb198e95381'
    if ((git rev-parse 'v0.2.1^{commit}') -ne $revision) { throw 'Expected the original v0.2.1 Git tag.' }
    $parent = (New-Item -ItemType Directory -Force 'build/benchmarks').FullName
    $name = '_upgrade_' + [guid]::NewGuid().ToString('N')
    $work = (New-Item -ItemType Directory -Path (Join-Path $parent $name)).FullName
    $archive = Join-Path $work 'legacy.zip'
    git archive --format=zip --output="$archive" $revision internal/config internal/history
    if ($LASTEXITCODE) { throw 'Cannot extract v0.2.1 stores.' }
    Expand-Archive -LiteralPath $archive -DestinationPath $work
    $source = [IO.File]::ReadAllText((Join-Path $PSScriptRoot 'testdata/upgrade_test.go'))
    $source = $source.Replace('snaptrans/legacy/', "snaptrans/build/benchmarks/$name/")
    [IO.File]::WriteAllText((Join-Path $work 'upgrade_test.go'), $source, [Text.UTF8Encoding]::new($false))
    go test -v -count=1 "./build/benchmarks/$name"
    if ($LASTEXITCODE) { throw 'Upgrade regression detected.' }
} finally {
    Pop-Location
    if ($work -and [IO.Path]::GetDirectoryName($work) -eq $parent -and [IO.Path]::GetFileName($work) -match '^_upgrade_[0-9a-f]{32}$') {
        Remove-Item -LiteralPath $work -Recurse -Force
    }
}
