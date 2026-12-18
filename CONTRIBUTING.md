# Contributing

Thanks for considering contributing to snapTrans.

## Development Setup

1. Install Go 1.22+, the Wails v2 CLI, and Node.js 22+.
2. `cd frontend && npm install`
3. Copy `.env.sample` to `.env` and fill in `LLM_API_KEY`.
4. Unzip `RapidOCR-json_v0.2.0` next to `build/bin/snapTrans.exe`, or set `RAPIDOCR_EXE_PATH`.

## Commands

- Frontend tests: `cd frontend && npm test`
- Frontend type check: `cd frontend && npm run typecheck`
- Frontend build: `cd frontend && npm run build`
- Backend tests: `go test ./...`
- Desktop dev run: `wails dev`
- Desktop build: `wails build`

### Windows upgrade check

Run `powershell -NoProfile -ExecutionPolicy Bypass -File scripts/check-upgrade.ps1`
from a checkout with the original `v0.2.1` tag. It uses that version's Go
stores and the current ones on disposable data, including a synthetic DPAPI
key, a saved card, deletion in the older version and a corrupted history file.
No installed profile or registry entry is changed.

### Browser DPI and pixel check

Start the local Vite demo with `npm --prefix frontend run dev -- --port 5193 --strictPort`.
With Chrome installed, run these commands from the repository root in a separate PowerShell window.

```powershell
npx.cmd --yes --package @playwright/cli playwright-cli --session=snap-dpi open http://127.0.0.1:5193 --browser=chrome
npx.cmd --yes --package @playwright/cli playwright-cli --session=snap-dpi run-code --filename=scripts/check-capture-dpi.js
npx.cmd --yes --package @playwright/cli playwright-cli --session=snap-dpi run-code --filename=scripts/check-settings-layout.js
npx.cmd --yes --package @playwright/cli playwright-cli --session=snap-dpi close
```

Expect ten results for 100%, 125%, 150%, 175% and 200% scaling. Each case
drags in reverse, resizes the viewport and decodes the exported PNG. Ordinary
screenshots must match the original pixels exactly. Translated screenshots must
change the interior and preserve the outer five pixels. The script uses the
synthetic Vite demo in isolated browser contexts and an in-memory clipboard.
The settings check exercises all six categories in Chinese and English at five
window sizes. Its ten summaries report the smallest scroll area at each size.
It fails if the save button is hidden, a control overflows horizontally or
less than 150 CSS pixels remain for settings content.

### Small text and overlay checks

With Vite running as above, open a fresh CLI session and render invented
documents in Chrome. The Go test uses the bundled OCR engine offline.

```powershell
$env:SNAPTRANS_QUALITY_DIR = (New-Item -ItemType Directory -Force output/playwright/quality11).FullName
$env:SNAPTRANS_OCR_EXE = (Resolve-Path ./build/bin/RapidOCR-json_v0.2.0/RapidOCR-json.exe).Path
npx.cmd --yes --package @playwright/cli playwright-cli --session=snap-quality open http://127.0.0.1:5193 --browser=chrome
npx.cmd --yes --package @playwright/cli playwright-cli --session=snap-quality run-code --filename=scripts/render-ocr-samples.js
New-Item -ItemType Directory -Force output/playwright/quality15, output/playwright/quality17, output/playwright/quality18 | Out-Null
npx.cmd --yes --package @playwright/cli playwright-cli --session=snap-quality run-code --filename=scripts/check-overlay-quality.js
npx.cmd --yes --package @playwright/cli playwright-cli --session=snap-quality run-code --filename=scripts/check-table-overlay.js
npx.cmd --yes --package @playwright/cli playwright-cli --session=snap-quality close
go test -count=1 -v -run '^TestLocal(SmallText|Gradient)Quality$' ./internal/ocr
# Optional. Use Windows stock backgrounds locally with the synthetic schedule.
$env:SNAPTRANS_GLYPH_DIR = (New-Item -ItemType Directory -Force build/benchmarks/preview18/glyphs).FullName
pwsh -NoProfile -File scripts/render-ocr-symbols.ps1 -OutputDirectory $env:SNAPTRANS_GLYPH_DIR
go test -count=1 -v -run '^TestLocal(GlyphQuality|AmountNeedsExactDigitsAndPrefix)$' ./internal/ocr
$env:SNAPTRANS_PHOTO_DIR = Join-Path $env:WINDIR Web
go test -count=1 -v -run '^TestLocalPhotoQuality$' ./internal/ocr
$env:SNAPTRANS_CLEARTYPE_DIR = (New-Item -ItemType Directory -Force output/playwright/quality12/cleartype).FullName
pwsh -NoProfile -File scripts/render-ocr-cleartype.ps1 -OutputDirectory $env:SNAPTRANS_CLEARTYPE_DIR
$env:SNAPTRANS_TINY_DIR = (New-Item -ItemType Directory -Force output/playwright/quality13/tiny).FullName
pwsh -NoProfile -File scripts/render-ocr-cleartype.ps1 -Tiny -OutputDirectory $env:SNAPTRANS_TINY_DIR
$env:SNAPTRANS_FIELDS_DIR = (New-Item -ItemType Directory -Force output/playwright/quality14/fields).FullName
pwsh -NoProfile -File scripts/render-ocr-cleartype.ps1 -Fields -OutputDirectory $env:SNAPTRANS_FIELDS_DIR
$env:SNAPTRANS_PRICES_DIR = (New-Item -ItemType Directory -Force output/playwright/quality15/prices).FullName
pwsh -NoProfile -File scripts/render-ocr-cleartype.ps1 -Prices -OutputDirectory $env:SNAPTRANS_PRICES_DIR
go test -count=1 -v -run '^TestLocal(ClearTypeQuality|TinyClearType|TinySingleLines|NumericFields|TinyPrices)$' ./internal/ocr
```

The field suite renders one fictional invoice in three fonts, three sizes
and four palettes. It verifies the identifier, amount, date and time on their
own rows. The tiny-price fixture adds 12 images of a second invoice to check
currency suffixes. The dark table test uses simulated streaming events and a private
clipboard. It checks partial and altered numbers and compares exported pixels
at five display scales.

Use Microsoft YaHei, Microsoft YaHei UI, Calibri, Segoe UI and Arial on Windows. Compare the
first and final reads of the same pixels against 149 expected lines and cells
across 21 images. Whitespace is ignored. Check order and box placement, keep
the blank image empty and allow one mismatch on each of the two hardest
Chinese samples. Font rasterization can vary between machines. The overlay
check injects local events and tests text contrast, wrapping, horizontal
expansion, clipping, numeric columns, divider clearance and the full-text
dialog at five scales. It also compares exported pixels around icons and
amounts using an in-memory clipboard. The separate ClearType test uses
PowerShell 7 to render 60 lines across four palettes and three font sizes.
The tiny-text set adds 120 lines in Segoe UI and Microsoft YaHei UI, plus
ten single-line selections from those images. The gradient check uses the
browser-rendered schedule as a mask for 18 synthetic backgrounds, including
ten with horizontal ripples. The long paragraph check inspects the bottom
right corner of the expanded region on screen and in the copied PNG.
Run the same fixture and cycle count when comparing WebView latencies.
Large uniform margins are omitted only for OCR, so include both sparse
and dense selections when evaluating speed.

### Optional desktop Excel check

On Windows with desktop Excel and the three fonts installed, run the following
from the repository root. The renderer starts a separate Excel instance,
creates an unsaved workbook with fictional values and captures only its
worksheet window off-screen. The PNG files are local test artifacts.
Keep Excel's green corner markers for numbers stored as text enabled to
exercise marker detection. The reference run used 96 DPI and Excel 2010.

```powershell
$env:SNAPTRANS_OCR_EXE = (Resolve-Path ./build/bin/RapidOCR-json_v0.2.0/RapidOCR-json.exe).Path
foreach ($font in 'Calibri','Arial','Verdana') {
    $env:SNAPTRANS_EXCEL_DIR = (New-Item -ItemType Directory -Force "build/benchmarks/excel/$font").FullName
    pwsh -NoProfile -File scripts/render-ocr-excel.ps1 -Fixture $font -OutputDirectory $env:SNAPTRANS_EXCEL_DIR
    go test -count=1 -v -run '^TestLocalExcelQuality$' ./internal/ocr
}
```

Each workbook uses different products, codes and amounts. The test checks
one box per cell using its centre, and measures exact text (case-sensitive,
ignoring whitespace) in three styles at 70%, 85%, 100% and 125% worksheet
zoom. Font rendering, Excel versions and regional settings may affect scores.

### Native window check (Windows)

Run `scripts/desktop-smoke.ps1 -Automated` for the desktop regression suite.
On an interactive Windows desktop, add `-NativeWindows` to check each attached
display using an isolated Wails window and a temporary WebView2 profile. A
small red test pin appears briefly. The test checks fullscreen and settings
bounds, pin dimensions, pointer zoom and a simulated DPI change. An isolated
loopback server also verifies that a new capture cancels the previous stream
and only the new translation emits a token and completion event. It leaves
display settings, global shortcuts and user data alone. Check actual dragging
across different display scales separately using the printed checklist.

### Optional Thai OCR smoke test (Windows)

Use a synthetic PNG with three large, high-contrast Tahoma lines. Include
`ใบแจ้งหนี้`, `ยอดรวม 1,250 บาท` and `Invoice No. 1234` on separate lines.
The test downloads the pinned model and dictionary into a temporary cache
and compares persistent and one-shot recognition. It makes no translation requests.

```powershell
$env:SNAPTRANS_THAI_TEST_IMAGE = (Resolve-Path ./thai-test.png).Path
$env:SNAPTRANS_OCR_EXE = (Resolve-Path ./build/bin/RapidOCR-json_v0.2.0/RapidOCR-json.exe).Path
go test -count=1 -run '^TestLocalThaiOCR$' ./internal/ocr
```

For automatic OCR, create a second PNG with these nine lines in order, using
Microsoft YaHei UI for Chinese and Tahoma for English and Thai.

```text
订单确认 2026-12-16
商家已收到货款 1,250.00 元
Invoice No. 1234
ใบแจ้งหนี้
ยอดรวม 1,250 บาท
Grand total  USD 120.00
付款方式：信用卡
สวัสดีครับ
012-345-6789
```

```powershell
$env:SNAPTRANS_MIXED_TEST_IMAGE = (Resolve-Path ./mixed-test.png).Path
go test -count=1 -run '^TestLocalMixedOCR$' ./internal/ocr
```

The following benchmark only measures duplicate removal on 300 distinct text blocks.

```powershell
go test ./internal/ocr -run '^$' -bench '^BenchmarkDenseDedupe$' -count=3
```

### Local recognition timing and repeated captures

Use a synthetic PNG with readable Chinese or English text, such as the mixed
test image above. Run from the repository root in PowerShell.

```powershell
$env:SNAPTRANS_BENCH_IMAGE = (Resolve-Path ./mixed-test.png).Path
$env:SNAPTRANS_OCR_EXE = (Resolve-Path ./build/bin/RapidOCR-json_v0.2.0/RapidOCR-json.exe).Path
go test -run '^$' -bench '^BenchmarkRegionFirstToken$' -benchtime=6x -count=3 ./internal/desktop
$env:SNAPTRANS_REGION_SOAK = '1'
go test -count=1 -timeout=180s -run '^TestLocalRegionSoak$' -v ./internal/desktop
```

The benchmark places the sample on a 1920 × 1080 frame and times the shared
crop and OCR path through the first token from a fixed loopback response.
It covers fresh recognition, reuse on the same frozen frame and recapturing
identical pixels. The worker and connection are already warm. The timings
exclude screen acquisition, WebView rendering and external model latency.
`B/op` counts cumulative allocations in Go for each operation.

The 120-cycle test interrupts every tenth request, compares recognized text
and boxes to an uncompressed reference, and checks that dismissed frames and
asset URLs are released. It records the Go heap after collection and the
goroutine count every 30 cycles. WebView2 and native OCR process memory are
outside those measurements. Both checks use synthetic inputs only.

### Model verification and crop preparation

Use the bundled engine. The first benchmark verifies the executable,
the original models and an already populated cache on every iteration.
The second compares PNG preparation for identical sparse 1920 × 1080
selections. Neither starts OCR or sends a request to a translation service.

```powershell
$env:SNAPTRANS_OCR_EXE = (Resolve-Path ./build/bin/RapidOCR-json_v0.2.0/RapidOCR-json.exe).Path
go test -run '^$' -bench '^Benchmark(VerifyStockCache|SparseSelectionPNG)$' -benchmem -benchtime=11x -count=3 ./internal/ocr
```

When changing model metadata, update each stock model's configured digest
from its verified source bytes with the new metadata appended. Run
`go test -count=1 -run '^TestLocalStockProfileChecksums$' ./internal/ocr`
with the variable above set. A missing or outdated digest falls back to
the source-derived cache location and a full cache check.

### Cold starts and fresh selections

Keep the image and executable variables above. Use a synthetic fixture with
readable text in its top-left 450 × 150 pixels. Run on an otherwise idle system.

```powershell
$env:SNAPTRANS_REGION_LATENCY = '20'
go test -count=1 -timeout=6m -run '^TestLocalRegionLatency$' -v ./internal/desktop
```

Each 450 × 150, 790 × 480 and 1919 × 1079 sample pair starts a new OCR process
and reuses it once. Both passes clear the result cache and compare text and
normalized boxes with an uncompressed PNG. Cold refers to the child process.
The on-disk model cache and OS file cache can already be warm. Timings include
the crop, fingerprint, PNG, startup and OCR. They exclude selection time, the
WebView and translation. The report includes the first sample, median, P95,
maximum and count at or above one second. Use at least 20 pairs per size and
alternate build order when comparing versions.

### Large selections

Use the same synthetic PNG and engine paths as above. The benchmark covers
1920 × 1080 and 3840 × 2160 offset views with repeated rows and gradients.
The opt-in test uses real local OCR on an offset 4K selection, compares all
text and normalized boxes with an uncompressed reference, then repeats each
selection under a different capture ID without clearing the result cache.

```powershell
go test -run '^TestLargeSelection' -bench '^BenchmarkLargeSelection$' -benchmem -benchtime=7x ./internal/desktop
$env:SNAPTRANS_4K_SAMPLES = '20'
go test -count=1 -timeout=4m -v -run '^TestLocal4KSelection$' ./internal/desktop
```

In the local log, `window_startup_ms` and `frontend_ready_ms` are elapsed
times from the start of the window runner. They overlap OCR startup.
`crop_ms` includes `fingerprint_ms`. Compare these with `prepare_ms` and
`recognize_ms` from the OCR engine before attributing a delay to translation.

### Longer runs

For longer runs, keep the image and executable variables above and build
the frontend. Use a readable synthetic PNG up to 1920 × 1080 pixels.

```powershell
$env:SNAPTRANS_SOAK_CAPTURES = '1800'
go test -count=1 -timeout=30m -v -run '^TestLocalRegionSoak$' ./internal/desktop
$env:SNAPTRANS_WEBVIEW_SOAK = '600'
go test -tags production -count=1 -timeout=25m -v -run '^TestHiddenWebViewSoak$' ./internal/desktop
```

Run the WebView test with `$env:SNAPTRANS_TEST_LOW_MEMORY = '1'` to exercise
the saved low memory preference. Use `'0'` for the default renderer. This
also selects the renderer for the native window placement test.

The second command runs the built Vue UI in a hidden Wails window. It checks
a fresh numbered translation from a local test stream and frame cleanup
after Escape on every cycle. Runs of at least 200 UI cycles pause for 70
seconds halfway through with a one-minute OCR idle timeout. The logged delay
starts when the frame is published and ends at OCR start after a simulated
drag. Run each native Wails test in a separate process.

### Release-to-text timing on Windows

Use the same synthetic image and local executable as above. Rebuild the
frontend before measuring changes. The following two runs both force a
fresh loopback translation and pause 120 ms after the first text fragment.

```powershell
$env:SNAPTRANS_WEBVIEW_SOAK = '45'
$env:SNAPTRANS_TEST_SPLIT_STREAM = '1'
$env:SNAPTRANS_TEST_ALTERNATE_REGIONS = '0'
go test -tags production -count=1 -timeout=3m -v -run '^TestHiddenWebViewSoak$' ./internal/desktop
$env:SNAPTRANS_TEST_ALTERNATE_REGIONS = '1'
go test -tags production -count=1 -timeout=3m -v -run '^TestHiddenWebViewSoak$' ./internal/desktop
```

For a launch comparison, set `SNAPTRANS_WEBVIEW_SOAK` to 1 and repeat the
command in fresh processes, alternating `SNAPTRANS_TEST_WARM_STAGE` between
`startup` (previous OnStartup timing) and `launch` (current application).
The default `capture` keeps the original on-demand test. The log separates
the startup callback, DOM readiness, Vue readiness and first translated text.
Set `SNAPTRANS_TEST_EDITOR=1` to select another region after the last cycle
and verify that the production asset server loads the editor toolbar.
Set `SNAPTRANS_TEST_EARLY_CAPTURE=1` to delay the first capture's readiness
signal in the hidden driver, exercising the startup queue without reading a
real desktop. Leave this flag unset for normal latency measurements.

The first run forces OCR on every capture. The second alternates between
two rectangles using the normal OCR cache, with no history store attached.
Compare the median and P95 from mouse release to the first numbered sample
in the result panel. The second timing starts at the first content token,
excluding the row ID. Both stop on DOM mutation in the hidden WebView.
Physical display and remote provider latency are outside this test.

### Idle release and crash recovery

With the same synthetic PNG and local OCR executable defined above, run
the following in a separate PowerShell session.

```powershell
$env:SNAPTRANS_TEST_OCR_RECOVERY = '1'
go test -count=1 -timeout=60s -run '^TestLocalWorkerSleepAndRecovery$' -v ./internal/ocr
# Exercise the default five-minute idle interval.
$env:SNAPTRANS_TEST_FULL_IDLE = '1'
go test -count=1 -timeout=370s -run '^TestLocalWorkerSleepAndRecovery$' -v ./internal/ocr
```

The test waits for the child to exit, wakes the worker, interrupts only its
own child process and compares the recovered text and boxes to the reference.

### Portable bundle check

After extracting the ZIP, run `Check-install.cmd` for a bilingual result.
For automation, use `snapTrans.exe --check-install --quiet` and wait for its
exit code. Zero indicates that the bundled OCR executable and default models
match the embedded profile. One indicates missing or modified files.
This check runs before the single-instance guard and uses only the extracted
directory. It does not test the optional Thai pack or an external model.

## Guidelines

- Keep the immediate screenshot-to-translation flow as the top priority.
- Treat DPI scaling and multi-monitor coordinates as correctness-sensitive.
- Do not commit API keys, OCR binaries, generated build outputs, or local config files.
- Prefer small focused modules over a large `app.go`.
- Add or update tests for coordinate mapping, state transitions, OCR parsing, and config behavior.
- Use `frontend/src/services/backend.ts` as the frontend boundary for Wails calls and browser fallback behavior.
- Keep the tray limited to Settings and Quit in the selected UI language. The global shortcuts still start translation, screenshot editing and reply. Manage active pins in Settings → Productivity.

## Release Checklist

1. Run the full verification suite (frontend tests, type check, build; `go test ./...`).
2. Set `Number` in `internal/version/version.go`, update the frontend package and lockfile, and put the same version in the first heading of `docs/RELEASE-NOTES.md`. Use the numeric part in `wails.json` for Windows resources.
3. Run `wails build` and smoke-test the packaged exe: capture, translate, settings, tray, quit.
