[CmdletBinding()]
param([switch]$Automated, [switch]$NativeWindows)
$ErrorActionPreference = 'Stop'
$repoRoot = (Resolve-Path -LiteralPath (Join-Path $PSScriptRoot '..')).Path
if ($Automated) {
    Push-Location $repoRoot
    try {
        & go test -count=1 ./internal/capture ./internal/desktop
        if ($LASTEXITCODE -ne 0) { throw 'Desktop regression tests failed' }
        & go vet ./...
        if ($LASTEXITCODE -ne 0) { throw 'Go vet failed' }
    } finally { Pop-Location }
}
if ($NativeWindows) {
    if ($env:OS -ne 'Windows_NT') { throw 'Native window tests need a Windows desktop' }
    $previousWindows = $env:SNAPTRANS_TEST_NATIVE_WINDOWS
    $previousPins = $env:SNAPTRANS_TEST_NATIVE_PINS
    Push-Location $repoRoot
    try {
        $env:SNAPTRANS_TEST_NATIVE_WINDOWS = '1'
        $env:SNAPTRANS_TEST_NATIVE_PINS = '1'
        & go test -tags production -count=1 -timeout 60s -run '^(TestNativeWindowPlacement|TestNativePinSmoke)$' -v ./internal/desktop
        if ($LASTEXITCODE -ne 0) { throw 'Native window placement tests failed' }
    } finally {
        $env:SNAPTRANS_TEST_NATIVE_WINDOWS = $previousWindows
        $env:SNAPTRANS_TEST_NATIVE_PINS = $previousPins
        Pop-Location
    }
}
Write-Output @'
Windows desktop smoke checklist (PENDING until a person performs each step):
1. Open Settings from each display. Verify the window is centered in the work
   area and the Save button stays visible. Record the version and input mode.
2. At 100%, 125%, 150%, 175% and 200% display scaling, capture text. Verify
   immediate processing, overlay alignment and long-text scrolling. Change DPI at
   the same origin and ensure the next capture fills the display. Compare the
   pixel badge against the saved PNG, including the last row and column.
3. With a second display left/above the primary (negative coordinates), capture
   on each display. Drag past the boundary and confirm the crop stops at the edge
   of the frozen monitor. Move a pin between mixed-DPI displays.
   Check its suggested physical bounds, visibility, aspect ratio and close action.
4. Translate a short and a multiline image. Copy the TRANSLATED image into Paint;
   inspect its actual pixels for complete translated text, correct crop and wrapping.
5. Start translation, press Esc during OCR and streaming, then capture again.
   Confirm no old tokens appear in the new result and the hotkeys remain responsive.
6. Force an invalid test model, retry; in direct-image mode use OCR retry and
   verify it changes only that request. Restore a working model and translate again.
7. Disable history recording; translate a NEW sentence and check no entry is added.
   Re-enable and check new entries work. Clear recent entries and restart the app.
8. Swap translation/capture/reply hotkeys, save and exercise all three. Try a key
   occupied by another app; failed saving must retain the previous working keys.
9. On a successful result, open Retranslate and press Esc. The result stays open.
   Change target and OCR language, force a failure and restore the previous result.
   Verify that the next capture uses saved settings. Native text never offers images.
10. Check input notices while dragging in translation and reply modes. With a
    local test endpoint confirm OCR sends text only and vision sends the crop.
    Check first_visible and terminal UI events for each completed translation.

11. Trigger a second capture while an older window is closing. Check that old
    replies, repeats and scrolling retries do not use the new capture.

Automated checks do not mark these visual/hardware cases passed.
This script does not capture the desktop, invoke a model or modify local settings.
'@
