# Run with PowerShell 7 on Windows. Only generated text is drawn.
param([Parameter(Mandatory = $true)][string]$OutputDirectory, [switch]$Tiny, [switch]$Fields, [switch]$Prices)
$ErrorActionPreference = "Stop"
Add-Type -AssemblyName System.Drawing
$output = (New-Item -ItemType Directory -Force -Path $OutputDirectory).FullName
$lines = @("Service ticket 56382", "取件时间 14:25", "Balance due 78.60", "周五下午发货", "View shipping details")
$fonts = @("Microsoft YaHei")
$sizes = @(9, 11, 13)
if (($Fields -and $Tiny) -or ($Prices -and ($Fields -or $Tiny))) { throw 'Choose one sample set per directory.' }
if ($Prices) {
    $lines = @("Parcel ID LN-08342", "Paid GBP 315.65", "ETA 2028-09-24", "取货时间 10:25", "Delivery accepted")
    $fonts = @("Segoe UI", "Microsoft YaHei UI", "Calibri")
    $sizes = @(8)
} elseif ($Fields) {
    $lines = @("Invoice ID AC-00628", "Total USD 146.90", "Due 2027-03-28", "签到时间 08:35", "Payment received")
    $fonts = @("Segoe UI", "Microsoft YaHei UI", "Calibri")
    $sizes = @(8, 9, 11)
} elseif ($Tiny) {
    $lines = @("Refund request 37456", "预计到达 18:30", "Amount paid 26.90", "确认收货地址", "Confirm billing address")
    $fonts = @("Segoe UI", "Microsoft YaHei UI")
    $sizes = @(8, 9, 12)
}
[IO.File]::WriteAllLines((Join-Path $output 'lines.txt'), $lines, [Text.UTF8Encoding]::new($false))
foreach ($palette in @(@("light", 250, 42), @("dark", 32, 220), @("muted", 249, 199), @("dim", 36, 84))) {
    $name, $bg, $fg = $palette
    foreach ($family in $fonts) {
      foreach ($size in $sizes) {
        $bitmap = [Drawing.Bitmap]::new(368, 166)
        $graphics = [Drawing.Graphics]::FromImage($bitmap)
        $font = [Drawing.Font]::new($family, [single]$size, [Drawing.FontStyle]::Regular, [Drawing.GraphicsUnit]::Pixel)
        $brush = [Drawing.SolidBrush]::new([Drawing.Color]::FromArgb($fg, $fg, $fg))
        try {
            $graphics.Clear([Drawing.Color]::FromArgb($bg, $bg, $bg))
            $graphics.TextRenderingHint = [Drawing.Text.TextRenderingHint]::ClearTypeGridFit
            for ($i = 0; $i -lt $lines.Length; $i++) {
                $graphics.DrawString($lines[$i], $font, $brush, [single]18, [single](12 + $i * 30))
            }
            $file = if ($Tiny -or $Fields -or $Prices) { "$family-$name-$size.png" } else { "$name-$size.png" }
            $bitmap.Save((Join-Path $output $file), [Drawing.Imaging.ImageFormat]::Png)
        } finally {
            $brush.Dispose()
            $font.Dispose()
            $graphics.Dispose()
            $bitmap.Dispose()
        }
      }
    }
}
