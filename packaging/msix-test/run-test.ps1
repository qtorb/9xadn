# TEST ONLY: build two MSIX variants of 9xADN 0.06.10 and compare them.
$ErrorActionPreference = 'Continue'
$root = $env:GITHUB_WORKSPACE
$out = Join-Path $root 'msix-out'
New-Item -ItemType Directory -Force -Path $out | Out-Null
$log = Join-Path $out 'test-log.txt'
function L([string]$m) { $line = "[{0}] {1}" -f (Get-Date -Format 'HH:mm:ss'), $m; Write-Host $line; Add-Content -Path $log -Value $line }
function Dump([string]$title, $obj) { L "== $title"; ($obj | Out-String -Width 400).TrimEnd() -split "\r?\n" | ForEach-Object { L "   $_" } }

L "Windows: $((Get-CimInstance Win32_OperatingSystem).Caption) $([Environment]::OSVersion.Version)"
L "APPDATA=$env:APPDATA LOCALAPPDATA=$env:LOCALAPPDATA USERPROFILE=$env:USERPROFILE"
L "Source commit: $(git rev-parse HEAD)  versioApp: $((Select-String -Path cmd/xen-node/node.go -Pattern 'versioApp\s*=\s*\"([^\"]+)\"').Matches[0].Groups[1].Value)"

# ---------- SDK tools ----------
$kits = Join-Path (Get-Item 'HKLM:\SOFTWARE\Microsoft\Windows Kits\Installed Roots').GetValue('KitsRoot10') 'bin'
$makeappx = Get-ChildItem $kits -Recurse -Filter makeappx.exe | Where-Object FullName -match '\\x64\\' | Sort-Object FullName -Descending | Select-Object -First 1
$signtool = Get-ChildItem $kits -Recurse -Filter signtool.exe | Where-Object FullName -match '\\x64\\' | Sort-Object FullName -Descending | Select-Object -First 1
L "makeappx: $($makeappx.FullName)"
L "signtool: $($signtool.FullName)"

# ---------- build exe exactly like windows-exe.yml ----------
go run ./tools/winres -version 0.06.10
$env:CGO_ENABLED = '0'; $env:GOOS = 'windows'; $env:GOARCH = 'amd64'
go build -trimpath -ldflags "-H=windowsgui" -o dist/xen-node-windows-amd64.exe ./cmd/xen-node
if ($LASTEXITCODE -ne 0) { throw "go build failed" }
Remove-Item Env:GOOS; Remove-Item Env:GOARCH
L "exe built: $((Get-Item dist/xen-node-windows-amd64.exe).Length) bytes sha256=$((Get-FileHash dist/xen-node-windows-amd64.exe).Hash)"

# ---------- layout + logos ----------
$stage = Join-Path $root 'msix-stage'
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

# ---------- throwaway signing cert (never uploaded) ----------
$cert = New-SelfSignedCertificate -Type Custom -Subject 'CN=9xADN test' -KeyUsage DigitalSignature -FriendlyName '9xADN MSIX test' -CertStoreLocation 'Cert:\CurrentUser\My' -NotAfter (Get-Date).AddDays(2) -TextExtension @('2.5.29.37={text}1.3.6.1.5.5.7.3.3', '2.5.29.19={text}')
$cerPath = Join-Path $env:RUNNER_TEMP 'msix-test.cer'
Export-Certificate -Cert $cert -FilePath $cerPath | Out-Null
Import-Certificate -FilePath $cerPath -CertStoreLocation 'Cert:\LocalMachine\TrustedPeople' | Out-Null
L "test cert thumbprint $($cert.Thumbprint) (self-signed, throwaway)"

$tpl = Get-Content packaging/msix-test/AppxManifest.template.xml -Raw
$variants = @(
  @{ Name = 'control-virtualized'; Props = ''; Cap = '' },
  @{ Name = 'unvirtualized'; Props = "<desktop6:FileSystemWriteVirtualization>disabled</desktop6:FileSystemWriteVirtualization>`r`n    <desktop6:RegistryWriteVirtualization>disabled</desktop6:RegistryWriteVirtualization>"; Cap = '<rescap:Capability Name="unvirtualizedResources" />' }
)
foreach ($v in $variants) {
  $m = $tpl.Replace('<!--VIRTUALIZATION-->', $v.Props).Replace('<!--UNVIRTUALIZED-->', $v.Cap)
  [IO.File]::WriteAllText((Join-Path $stage 'AppxManifest.xml'), $m, (New-Object Text.UTF8Encoding($false)))
  Copy-Item (Join-Path $stage 'AppxManifest.xml') (Join-Path $out "AppxManifest.$($v.Name).xml")
  $msix = Join-Path $out "9xADN-0.06.10-$($v.Name).msix"
  $r = & $makeappx.FullName pack /d $stage /p $msix /o 2>&1
  L "makeappx $($v.Name): exit $LASTEXITCODE"; $r | ForEach-Object { L "   $_" }
  $r = & $signtool.FullName sign /fd SHA256 /sha1 $cert.Thumbprint $msix 2>&1
  L "signtool $($v.Name): exit $LASTEXITCODE"; $r | ForEach-Object { L "   $_" }
}
Remove-Item "Cert:\CurrentUser\My\$($cert.Thumbprint)" -DeleteKey -ErrorAction SilentlyContinue

# ---------- helpers ----------
$realClaude = Join-Path $env:APPDATA 'Claude\claude_desktop_config.json'
$realData = Join-Path $env:LOCALAPPDATA '9xADN'
$alias = Join-Path $env:LOCALAPPDATA 'Microsoft\WindowsApps\xen-node.exe'
$desktop = [Environment]::GetFolderPath('Desktop')

function Clean-State {
  Get-Process | Where-Object { $_.ProcessName -in @('9xADN','xen-node') } | Stop-Process -Force -ErrorAction SilentlyContinue
  Get-AppxPackage -Name '9xADN.Test' | Remove-AppxPackage -ErrorAction SilentlyContinue
  Remove-Item -Recurse -Force (Join-Path $env:APPDATA 'Claude') -ErrorAction SilentlyContinue
  Remove-Item -Recurse -Force $realData -ErrorAction SilentlyContinue
  Remove-Item -Recurse -Force (Join-Path $env:LOCALAPPDATA 'Programs\9xADN') -ErrorAction SilentlyContinue
  Start-Sleep 2
}

function Invoke-Alias([string]$arguments, [string]$stdin, [int]$timeoutMs = 30000) {
  $psi = New-Object Diagnostics.ProcessStartInfo
  $psi.FileName = $alias
  $psi.Arguments = $arguments
  $psi.UseShellExecute = $false
  $psi.RedirectStandardInput = $true
  $psi.RedirectStandardOutput = $true
  $psi.RedirectStandardError = $true
  $psi.CreateNoWindow = $true
  try { $p = [Diagnostics.Process]::Start($psi) } catch { return @{ Code = 'start-failed'; Out = ''; Err = $_.Exception.Message } }
  if ($stdin) { $p.StandardInput.Write($stdin) }
  $p.StandardInput.Close()
  $so = $p.StandardOutput.ReadToEndAsync()
  $se = $p.StandardError.ReadToEndAsync()
  if (-not $p.WaitForExit($timeoutMs)) { $p.Kill(); return @{ Code = 'timeout'; Out = $so.Result; Err = $se.Result } }
  return @{ Code = $p.ExitCode; Out = $so.Result; Err = $se.Result }
}

function Wait-Panel {
  for ($i = 0; $i -lt 60; $i++) {
    $cands = @((Join-Path $realData 'panell.url')) + @(Get-ChildItem (Join-Path $env:LOCALAPPDATA 'Packages') -Directory -Filter '9xADN.Test_*' -ErrorAction SilentlyContinue | ForEach-Object { Join-Path $_.FullName 'LocalCache\Local\9xADN\panell.url' })
    foreach ($cand in $cands) {
      if (Test-Path $cand) {
        $u = (Get-Content $cand -Raw).Trim()
        try { $null = Invoke-WebRequest -UseBasicParsing "$u" -TimeoutSec 3; return @{ Url = $u.TrimEnd('/'); File = $cand } } catch {}
      }
    }
    Start-Sleep 1
  }
  return $null
}

function Api([string]$base, [string]$method, [string]$path, [string]$body) {
  $h = @{ Origin = $base }
  try {
    if ($method -eq 'GET') { $r = Invoke-WebRequest -UseBasicParsing -Method GET -Uri "$base$path" -Headers $h -TimeoutSec 20 }
    else { $r = Invoke-WebRequest -UseBasicParsing -Method POST -Uri "$base$path" -Headers $h -ContentType 'application/json' -Body $body -TimeoutSec 30 }
    return "HTTP $($r.StatusCode): $($r.Content)"
  } catch {
    $resp = $_.Exception.Response
    $txt = ''
    try { $txt = (New-Object IO.StreamReader($resp.GetResponseStream())).ReadToEnd() } catch {}
    return "ERROR $($_.Exception.Message) $txt"
  }
}

function Show-Tree([string]$label, [string]$path) {
  if (Test-Path $path) {
    L "$label EXISTS: $path"
    Get-ChildItem -Recurse -Force $path -ErrorAction SilentlyContinue | ForEach-Object { L ("   {0}  {1}" -f $_.FullName.Substring($path.Length), $(if ($_.PSIsContainer) { '<dir>' } else { $_.Length })) }
  } else { L "$label missing: $path" }
}

$summary = @()
foreach ($v in $variants) {
  L ""
  L "################ VARIANT $($v.Name) ################"
  Clean-State
  $msix = Join-Path $out "9xADN-0.06.10-$($v.Name).msix"
  try { Add-AppxPackage -Path $msix; L "Add-AppxPackage OK" } catch { L "Add-AppxPackage FAILED: $($_.Exception.Message)" }
  $pkg = Get-AppxPackage -Name '9xADN.Test'
  if (-not $pkg) { L "package not installed; skipping"; continue }
  $pfn = $pkg.PackageFamilyName
  L "PackageFullName=$($pkg.PackageFullName) PFN=$pfn InstallLocation=$($pkg.InstallLocation) SignatureKind=$($pkg.SignatureKind)"
  $virt = Join-Path $env:LOCALAPPDATA "Packages\$pfn\LocalCache"
  Start-Sleep 2
  L "alias present: $(Test-Path $alias) ($alias)"
  if (Test-Path $alias) { L "alias attributes: $((Get-Item $alias -Force).Attributes); LinkType=$((Get-Item $alias -Force).LinkType)" }

  $psi = New-Object Diagnostics.ProcessStartInfo
  $psi.FileName = $alias; $psi.Arguments = '--safata'; $psi.UseShellExecute = $false
  try { $app = [Diagnostics.Process]::Start($psi); L "launched alias --safata pid=$($app.Id)" } catch { L "launch via alias FAILED: $($_.Exception.Message)" }
  $panel = Wait-Panel
  if ($panel) { L "panel up at $($panel.Url) (panell.url found at $($panel.File))" } else { L "panel NOT reachable" }
  Start-Sleep 3
  Get-Process | Where-Object { $_.ProcessName -in @('9xADN','xen-node') } | ForEach-Object { L "running: pid=$($_.Id) name=$($_.ProcessName) path=$($_.Path)" }

  if ($panel) {
    Dump "GET /api/estat" (Api $panel.Url GET '/api/estat' '')
    Dump "GET /api/mcp/clients (before)" (Api $panel.Url GET '/api/mcp/clients' '')
    Dump "POST /api/mcp/connecta claude" (Api $panel.Url POST '/api/mcp/connecta' '{"client":"claude"}')
    Dump "GET /api/mcp/clients (after)" (Api $panel.Url GET '/api/mcp/clients' '')
    Dump "POST /api/organismes" (Api $panel.Url POST '/api/organismes' '{"nom":"Prova MSIX","missio":"Comprovar dades"}')
    Dump "GET /api/organismes" (Api $panel.Url GET '/api/organismes' '')
  }

  L "---- verification from unpackaged PowerShell ----"
  $realHas = $false; $cmdPath = ''
  if (Test-Path $realClaude) {
    $c = Get-Content $realClaude -Raw
    L "REAL Claude config EXISTS: $realClaude"
    $c -split "\r?\n" | ForEach-Object { L "   | $_" }
    try { $j = $c | ConvertFrom-Json; if ($j.mcpServers.'9xadn') { $realHas = $true; $cmdPath = $j.mcpServers.'9xadn'.command; L "real config has 9xadn entry; command=$cmdPath; args=$($j.mcpServers.'9xadn'.args -join ' ')" } } catch { L "real config not JSON: $_" }
  } else { L "REAL Claude config MISSING: $realClaude" }
  $vClaude = Join-Path $virt 'Roaming\Claude\claude_desktop_config.json'
  $virtHas = $false
  if (Test-Path $vClaude) { $virtHas = $true; L "VIRTUALIZED Claude config EXISTS: $vClaude"; Get-Content $vClaude -Raw -split "\r?\n" | ForEach-Object { L "   | $_" }; try { $jv = (Get-Content $vClaude -Raw | ConvertFrom-Json); if (-not $cmdPath) { $cmdPath = $jv.mcpServers.'9xadn'.command } } catch {} } else { L "virtualized Claude config missing: $vClaude" }
  Show-Tree "real APPDATA\Claude" (Join-Path $env:APPDATA 'Claude')
  Show-Tree "package LocalCache" $virt
  Show-Tree "real LOCALAPPDATA\9xADN" $realData
  $realOrg = Join-Path $realData 'casa\organismes.json'
  L "real organismes.json present: $(Test-Path $realOrg)"
  L "virtualized organismes.json present: $(Test-Path (Join-Path $virt 'Local\9xADN\casa\organismes.json'))"

  $h = Invoke-Alias 'help' ''
  L "alias help: exit=$($h.Code) out=$($h.Out.Trim()) err=$($h.Err.Trim())"
  $ini = '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","capabilities":{},"clientInfo":{"name":"claude-desktop-sim","version":"0"}}}' + "`n" + '{"jsonrpc":"2.0","method":"notifications/initialized"}' + "`n" + '{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}' + "`n"
  $m = Invoke-Alias 'mcp' $ini 40000
  L "alias mcp: exit=$($m.Code) err=$($m.Err.Trim())"
  $tools = @()
  $m.Out -split "\r?\n" | Where-Object { $_.Trim() } | ForEach-Object {
    try { $o = $_ | ConvertFrom-Json; if ($o.id -eq 1) { L "   initialize -> serverInfo=$($o.result.serverInfo | ConvertTo-Json -Compress) protocol=$($o.result.protocolVersion)" }; if ($o.id -eq 2) { $tools = @($o.result.tools | ForEach-Object { $_.name }); L "   tools/list -> $($tools.Count) tools: $($tools -join ', ')" } } catch { L "   raw: $_" }
  }
  if ($cmdPath) { L "config command path: $cmdPath ; visible from unpackaged shell: $(Test-Path -LiteralPath $cmdPath)" }

  L "desktop folder: $desktop"
  Get-ChildItem $desktop -Filter '*.lnk' -ErrorAction SilentlyContinue | ForEach-Object { L "   desktop lnk: $($_.Name)" }
  L "desktop 9xADN.lnk present: $(Test-Path (Join-Path $desktop '9xADN.lnk'))"
  $sm = Join-Path $env:APPDATA 'Microsoft\Windows\Start Menu\Programs'
  Get-ChildItem $sm -Recurse -Filter '*9xADN*' -ErrorAction SilentlyContinue | ForEach-Object { L "   start menu (user): $($_.FullName)" }
  Get-ChildItem "$env:ProgramData\Microsoft\Windows\Start Menu\Programs" -Recurse -Filter '*9xADN*' -ErrorAction SilentlyContinue | ForEach-Object { L "   start menu (all users): $($_.FullName)" }
  Get-StartApps | Where-Object { $_.Name -like '*9xADN*' } | ForEach-Object { L "   Start apps entry: $($_.Name) -> $($_.AppID)" }
  L "self-install copy %LOCALAPPDATA%\Programs\9xADN present: $(Test-Path (Join-Path $env:LOCALAPPDATA 'Programs\9xADN'))"
  L "HKCU uninstall key 9xADN present: $(Test-Path 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\9xADN')"

  $summary += [pscustomobject]@{ Variant = $v.Name; RealClaudeConfig = $realHas; VirtualizedClaudeConfig = $virtHas; CommandInConfig = $cmdPath; RealData = (Test-Path $realOrg); McpTools = $tools.Count; DesktopLnk = (Test-Path (Join-Path $desktop '9xADN.lnk')) }
  Get-Process | Where-Object { $_.ProcessName -in @('9xADN','xen-node') } | Stop-Process -Force -ErrorAction SilentlyContinue
  Start-Sleep 2
}
Clean-State
Dump "SUMMARY" ($summary | Format-Table -AutoSize)
Get-ChildItem $out | ForEach-Object { L "artifact: $($_.Name) $($_.Length)" }
