# Builds the 9xADN MSIX for the Microsoft Store test. Publishes nothing and
# submits nothing. The signing certificate is a throwaway self-signed one made
# in this job; only its PUBLIC part (.cer) is copied to the output folder.
param(
  [string]$IdentityName = '9xADN.Test',
  [string]$Publisher = 'CN=9xADN test',
  [string]$PublisherDisplay = '9xADN test',
  [string]$Version = '',          # app version, e.g. 0.06.10 (default: versioApp)
  [string]$PackageVersion = '',   # MSIX version, e.g. 0.6.10.0 (default: from Version)
  [string]$OutDir = 'msix-build',
  [string]$CertThumbprint = ''    # reuse a cert already in Cert:\CurrentUser\My
)
$ErrorActionPreference = 'Stop'
$root = (Resolve-Path (Join-Path $PSScriptRoot '..\..')).Path
Set-Location $root
if (-not $Version) {
  $Version = (Select-String -Path cmd/xen-node/node.go -Pattern 'versioApp\s*=\s*"([^"]+)"').Matches[0].Groups[1].Value
}
if (-not $PackageVersion) {
  $p = $Version.Split('.')
  if ($p.Count -ne 3) { throw "version $Version is not x.y.z" }
  $PackageVersion = '{0}.{1}.{2}.0' -f [int]$p[0], [int]$p[1], [int]$p[2]
}
if ($PackageVersion -notmatch '^\d+\.\d+\.\d+\.\d+$') { throw "bad package version $PackageVersion" }
foreach ($v in @($IdentityName, $Publisher, $PublisherDisplay)) {
  if ($v -match '[<>"&]') { throw "identity values must not contain XML characters" }
}
$out = Join-Path $root $OutDir
New-Item -ItemType Directory -Force -Path $out | Out-Null

$kits = Join-Path (Get-Item 'HKLM:\SOFTWARE\Microsoft\Windows Kits\Installed Roots').GetValue('KitsRoot10') 'bin'
$makeappx = Get-ChildItem $kits -Recurse -Filter makeappx.exe | Where-Object FullName -match '\\x64\\' | Sort-Object FullName -Descending | Select-Object -First 1
$signtool = Get-ChildItem $kits -Recurse -Filter signtool.exe | Where-Object FullName -match '\\x64\\' | Sort-Object FullName -Descending | Select-Object -First 1

# Same build as windows-exe.yml.
go run ./tools/winres -version $Version
if ($LASTEXITCODE -ne 0) { throw "winres failed" }
$env:CGO_ENABLED = '0'; $env:GOOS = 'windows'; $env:GOARCH = 'amd64'
New-Item -ItemType Directory -Force -Path dist | Out-Null
go build -trimpath -ldflags "-H=windowsgui" -o dist/xen-node-windows-amd64.exe ./cmd/xen-node
if ($LASTEXITCODE -ne 0) { throw "go build failed" }
Remove-Item Env:GOOS; Remove-Item Env:GOARCH

$stage = Join-Path $root "msix-stage-$PackageVersion"
if (Test-Path $stage) { Remove-Item -Recurse -Force $stage }
New-Item -ItemType Directory -Force -Path (Join-Path $stage 'Assets') | Out-Null
Copy-Item dist/xen-node-windows-amd64.exe (Join-Path $stage '9xADN.exe')
Add-Type -AssemblyName System.Drawing
$ico = New-Object System.Drawing.Icon((Join-Path $root 'assets/windows/9xadn.ico'), 256, 256)
$src = $ico.ToBitmap()
function Save-Logo([int]$w, [int]$h, [string]$path) {
  $bmp = New-Object System.Drawing.Bitmap($w, $h)
  $g = [System.Drawing.Graphics]::FromImage($bmp)
  $g.InterpolationMode = 'HighQualityBicubic'
  $g.Clear([System.Drawing.Color]::Transparent)
  $s = [Math]::Min($w, $h)
  $g.DrawImage($src, [int](($w - $s) / 2), [int](($h - $s) / 2), $s, $s)
  $bmp.Save($path, [System.Drawing.Imaging.ImageFormat]::Png)
  $g.Dispose(); $bmp.Dispose()
}
$assets = Join-Path $stage 'Assets'
Save-Logo 50 50 (Join-Path $assets 'StoreLogo.png')
Save-Logo 150 150 (Join-Path $assets 'Square150x150Logo.png')
Save-Logo 44 44 (Join-Path $assets 'Square44x44Logo.png')

$m = Get-Content packaging/msix/AppxManifest.template.xml -Raw
$m = $m.Replace('{{IDENTITY_NAME}}', $IdentityName).Replace('{{PUBLISHER}}', $Publisher).Replace('{{PUBLISHER_DISPLAY}}', $PublisherDisplay).Replace('{{VERSION}}', $PackageVersion)
[IO.File]::WriteAllText((Join-Path $stage 'AppxManifest.xml'), $m, (New-Object Text.UTF8Encoding($false)))

if ($CertThumbprint) {
  $cert = Get-Item "Cert:\CurrentUser\My\$CertThumbprint"
} else {
  $cert = New-SelfSignedCertificate -Type Custom -Subject $Publisher -KeyUsage DigitalSignature -FriendlyName '9xADN MSIX test' -CertStoreLocation 'Cert:\CurrentUser\My' -NotAfter (Get-Date).AddDays(30) -TextExtension @('2.5.29.37={text}1.3.6.1.5.5.7.3.3', '2.5.29.19={text}')
}
$msix = Join-Path $out "9xADN-$Version-$PackageVersion-x64-test.msix"
& $makeappx.FullName pack /d $stage /p $msix /o | Out-Host
if ($LASTEXITCODE -ne 0) { throw "makeappx failed" }
& $signtool.FullName sign /fd SHA256 /sha1 $cert.Thumbprint $msix | Out-Host
if ($LASTEXITCODE -ne 0) { throw "signtool failed" }
$cer = Join-Path $out '9xADN-msix-test.cer'
Export-Certificate -Cert $cert -FilePath $cer | Out-Null
Remove-Item -Recurse -Force $stage
Write-Host "built $msix"
Write-Host "thumbprint $($cert.Thumbprint)"
if ($env:GITHUB_OUTPUT) {
  "msix=$msix" | Out-File -Append $env:GITHUB_OUTPUT
  "thumbprint=$($cert.Thumbprint)" | Out-File -Append $env:GITHUB_OUTPUT
  "cer=$cer" | Out-File -Append $env:GITHUB_OUTPUT
}
