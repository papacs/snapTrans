param([Parameter(Mandatory=$true)][string]$OutputDirectory)
$ErrorActionPreference='Stop'
Add-Type -AssemblyName System.Drawing
$root=(New-Item -ItemType Directory -Force $OutputDirectory).FullName
$cases=@('0','1','2','3','4','5','6','7','8','9','S','Z','A','B','Q','I','中','￥','$','%','€','£','+','-','¥12.50','$48.90','€32.16','£95.07','-18.25%','+6.40%','E32.16','123.50','B95.07','O','l','-4.75','Y','Ｙ','C','E','e')
foreach($family in 'Segoe UI','Arial','Microsoft YaHei UI'){
 foreach($style in 'Regular','Bold'){
  for($i=0;$i -lt $cases.Count;$i++){
   $short=$cases[$i].Length -eq 1
   $width=if($short){180}else{420}
   $size=if($short){121}else{72}
   $bmp=[System.Drawing.Bitmap]::new($width,160)
   $g=[System.Drawing.Graphics]::FromImage($bmp)
   $font=[System.Drawing.Font]::new($family,$size,[System.Drawing.FontStyle]$style,[System.Drawing.GraphicsUnit]::Pixel)
   try{
    $g.Clear([System.Drawing.Color]::FromArgb(202,218,233))
    $g.TextRenderingHint=[System.Drawing.Text.TextRenderingHint]::AntiAliasGridFit
    if ($short){$g.DrawString($cases[$i],$font,[System.Drawing.Brushes]::Black,32,-4)}
    else{$g.DrawString($cases[$i],$font,[System.Drawing.Brushes]::Black,12,24)}
    $bmp.Save((Join-Path $root "$family-$style-$i.png"),[System.Drawing.Imaging.ImageFormat]::Png)
   }finally{$font.Dispose();$g.Dispose();$bmp.Dispose()}
  }
 }
}
[IO.File]::WriteAllLines((Join-Path $root 'lines.txt'),$cases,[Text.UTF8Encoding]::new($false))
