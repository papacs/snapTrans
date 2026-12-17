param(
    [Parameter(Mandatory=$true)][string]$OutputDirectory,
    [ValidateSet('Calibri','Arial','Verdana')][string]$Fixture = 'Calibri'
)
# Render a new, unsaved workbook through desktop Excel. Capture only this
# worksheet window, without reading the desktop or using the clipboard.
$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.Drawing
Add-Type -TypeDefinition @"
using System;
using System.Runtime.InteropServices;
public static class ExcelView {
    [DllImport("user32.dll", CharSet=CharSet.Unicode)]
    static extern IntPtr FindWindowEx(IntPtr parent, IntPtr after, string name, string title);
    public static IntPtr Child(IntPtr parent, string name) {
        return FindWindowEx(parent, IntPtr.Zero, name, null);
    }
    [DllImport("user32.dll")]
    public static extern bool PrintWindow(IntPtr window, IntPtr dc, uint flags);
}
"@

function Save-WorksheetImage([IntPtr]$View, [int]$Width, [int]$Height, [string]$Path) {
    $bmp = [System.Drawing.Bitmap]::new($Width, $Height)
    $g = [System.Drawing.Graphics]::FromImage($bmp)
    try {
        $dc = $g.GetHdc()
        try {
            if (![ExcelView]::PrintWindow($View, $dc, 1)) { throw 'Cannot render worksheet' }
        } finally { $g.ReleaseHdc($dc) }
        $bmp.Save($Path, [System.Drawing.Imaging.ImageFormat]::Png)
    } finally {
        $g.Dispose()
        $bmp.Dispose()
    }
}

$root = (New-Item -ItemType Directory -Force $OutputDirectory).FullName
$values = @('Product','Order ID','Total','Monitor','AC-00628','123.50','Cable','LN-08342','59.95',
            'Adapter','BK-20518','15.80','Screen','RT-40106','699.00','Printer','CP-17639','259.00')
if ($Fixture -eq 'Arial') {
    $values = @('Item','Batch','Price','Paper','JD-92074','85.20','Desk','VK-10693','729.60',
                'Mouse','FT-37412','39.80','Dock','RP-41567','146.90','Camera','NC-50814','325.00')
} elseif ($Fixture -eq 'Verdana') {
    $values = @('Stock','Ref','Cost','Lamp','PT-69172','62.39','Rack','GL-80316','128.06',
                'Binder','ZA-69581','17.45','Light','BV-12683','153.28','Board','VX-71506','490.67')
}
$excel = New-Object -ComObject Excel.Application
try {
    $excel.DisplayAlerts = $false
    $state = $excel.WindowState
    $excel.WindowState = -4143 # xlNormal
    $was = @($excel.Left, $excel.Top, $excel.Width, $excel.Height)
    $excel.Width = 740
    $excel.Height = 530
    $excel.Left = -12000
    $excel.Top = -12000
    $book = $excel.Workbooks.Add(-4167) # xlWorksheet
    $sheet = $book.Worksheets.Item(1)
    $range = $sheet.Range('A1:C6')
    $range.NumberFormat = '@'
    for ($i = 0; $i -lt $values.Count; $i++) {
        $sheet.Cells.Item(1+[math]::Floor($i/3),1+$i%3).Value2 = $values[$i]
    }
    $range.ColumnWidth = 17
    $range.RowHeight = 18
    $range.Font.Name = $Fixture
    $range.Font.Size = 11
    $sheet.Range('C2:C6').HorizontalAlignment = -4152 # xlRight
    $sheet.Range('A1:C1').Font.Bold = $true
    $sheet.Range('D9').Select() | Out-Null
    $win = $excel.ActiveWindow
    $excel.Visible = $true # Excel does not paint hidden sheets
    $win.DisplayHeadings = $false
    $desk = [ExcelView]::Child($excel.Hwnd, 'XLDESK')
    if ($desk -eq [IntPtr]::Zero) { throw 'No worksheet host' }
    $view = [ExcelView]::Child($desk, 'EXCEL7')
    if ($view -eq [IntPtr]::Zero) { throw 'No worksheet' }
    $dcInfo = [System.Drawing.Graphics]::FromHwnd($view)
    $dpi = $dcInfo.DpiX
    $dcInfo.Dispose()
    foreach ($style in 'plain','banded','dark') {
        if ($style -ne 'plain') {
            $sheet.Range('A1:C1').Interior.Color = 0x714B19
            $sheet.Range('A1:C1').Font.Color = 0xffffff
            foreach ($row in 2..6) {
                $band = $sheet.Range("A${row}:C${row}")
                if ($style -eq 'banded') {
                    $band.Interior.Color = @(0xf9f2e8,0xffffff)[$row%2]
                } else {
                    $band.Interior.Color = @(0x352a20,0x4b392a)[$row%2]
                    $band.Font.Color = 0xffffff
                }
            }
        }
        foreach ($zoom in 70,85,100,125) {
            $win.Zoom = $zoom
            Start-Sleep -Milliseconds 100
            # Round each column and row before summing, as Excel does.
            $width = 3 * [Math]::Round($range.Width/3*$dpi*$zoom/7200)
            $height = 6 * [Math]::Round($range.Height/6*$dpi*$zoom/7200)
            Save-WorksheetImage $view $width $height (Join-Path $root "$style-$zoom.png")
        }
    }
    [IO.File]::WriteAllLines((Join-Path $root 'cells.txt'),$values,[Text.UTF8Encoding]::new($false))
} finally {
    try {
        if ($book) { $book.Close($false) }
        if ($was) {
            $excel.Visible = $false
            $excel.Left = $was[0]
            $excel.Top = $was[1]
            $excel.Width = $was[2]
            $excel.Height = $was[3]
            $excel.WindowState = $state
        }
    } finally {
        $excel.Quit()
        [void][Runtime.InteropServices.Marshal]::FinalReleaseComObject($excel)
    }
}
