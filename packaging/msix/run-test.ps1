# Runner test for the 9xADN Store MSIX. Installs the test package, connects
# Claude, checks the real Claude config from unpackaged PowerShell, checks the
# desktop shortcut, then installs a higher-version package (Store update) and
# checks again. Claude must get the unpackaged copy
# %LOCALAPPDATA%\9xADN\bin\xen-node.exe (the WindowsApps execution alias does
# not connect stdio when a packaged Claude Desktop launches it), the copy must
# answer MCP initialize over stdio and be refreshed after the update.
# Exits 1 if any check fails.
param(
  [Parameter(Mandatory)][string]$Msix,
  [Parameter(Mandatory)][string]$MsixUpdate,
  [Parameter(Mandatory)][string]$Cer,
  [string]$IdentityName = '9xADN.Test',
  [string]$OldExe = '',    # unpackaged web exe of an older version (e.g. 0.06.9)
  [string]$NewerExe = ''   # unpackaged web exe of a newer version (e.g. 0.06.12)
)
$ErrorActionPreference = 'Continue'
$root = (Resolve-Path (Join-Path $PSScriptRoot '..\..')).Path
$out = Join-Path $root 'msix-out'
New-Item -ItemType Directory -Force -Path $out | Out-Null
$log = Join-Path $out 'test-log.txt'
$script:fails = 0
function L([string]$m) { $line = "[{0}] {1}" -f (Get-Date -Format 'HH:mm:ss'), $m; Write-Host $line; Add-Content -Path $log -Value $line }
function Check([string]$name, [bool]$ok) { if ($ok) { L "PASS  $name" } else { L "FAIL  $name"; $script:fails++ } }

L "Windows: $((Get-CimInstance Win32_OperatingSystem).Caption) $([Environment]::OSVersion.Version)"
Import-Certificate -FilePath $Cer -CertStoreLocation 'Cert:\LocalMachine\TrustedPeople' | Out-Null

$realClaude = Join-Path $env:APPDATA 'Claude\claude_desktop_config.json'
$realData = Join-Path $env:LOCALAPPDATA '9xADN'
$alias = Join-Path $env:LOCALAPPDATA 'Microsoft\WindowsApps\xen-node.exe'
$copia = Join-Path $env:LOCALAPPDATA '9xADN\bin\xen-node.exe'
$binDir = Join-Path $env:LOCALAPPDATA '9xADN\bin'
$desktop = [Environment]::GetFolderPath('Desktop')
$lnk = Join-Path $desktop '9xADN.lnk'
$programs = Join-Path $env:LOCALAPPDATA 'Programs\9xADN'

function Stop-App {
  # Also the WebView2 processes started by the packaged app: if one is still
  # closing, the Store-style update fails with 0x80073D02 (resources in use).
  for ($i = 0; $i -lt 15; $i++) {
    $ps = @(Get-Process | Where-Object { $_.ProcessName -in @('9xADN', 'xen-node') })
    $wv = @(Get-CimInstance Win32_Process -Filter "Name='msedgewebview2.exe'" -ErrorAction SilentlyContinue | Where-Object { $_.CommandLine -match '(?i)9xADN' })
    if ($ps.Count -eq 0 -and $wv.Count -eq 0) { break }
    $ps | Stop-Process -Force -ErrorAction SilentlyContinue
    $wv | ForEach-Object { Stop-Process -Id $_.ProcessId -Force -ErrorAction SilentlyContinue }
    Start-Sleep 1
  }
  Start-Sleep 2
}
function Clean-State {
  Stop-App
  Get-AppxPackage -Name $IdentityName | Remove-AppxPackage -ErrorAction SilentlyContinue
  Remove-Item -Recurse -Force (Join-Path $env:APPDATA 'Claude') -ErrorAction SilentlyContinue
  Remove-Item -Recurse -Force $realData -ErrorAction SilentlyContinue
  Remove-Item -Recurse -Force $programs -ErrorAction SilentlyContinue
  Remove-Item -Force $lnk -ErrorAction SilentlyContinue
  Start-Sleep 2
}

function Sha([string]$p) { if (Test-Path -LiteralPath $p) { return (Get-FileHash -LiteralPath $p -Algorithm SHA256).Hash } return '' }

# The MCP command Claude has: the copy, or a side-by-side copy if the stable
# name was locked by a running MCP child.
function Es-Copia([string]$c) {
  if (-not $c) { return $false }
  if ($c -ieq $copia) { return $true }
  return ((Split-Path -Parent $c) -ieq $binDir) -and ((Split-Path -Leaf $c) -match '(?i)^xen-node-[0-9a-f]{16}\.exe$')
}

function Copia-Info([string]$etiqueta, [string]$installLocation) {
  $pkgExe = Join-Path $installLocation '9xADN.exe'
  L "$etiqueta copy exists: $(Test-Path -LiteralPath $copia); bin dir: $((Get-ChildItem -Force -LiteralPath $binDir -ErrorAction SilentlyContinue | ForEach-Object Name) -join ', ')"
  L "$etiqueta sha256 copy=$(Sha $copia) package=$(Sha $pkgExe)"
  Check "$etiqueta MCP copy %LOCALAPPDATA%\9xADN\bin\xen-node.exe exists" (Test-Path -LiteralPath $copia)
  Check "$etiqueta MCP copy is identical to the packaged 9xADN.exe" ((Sha $copia) -and ((Sha $copia) -eq (Sha $pkgExe)))
  try {
    $acl = Get-Acl -LiteralPath $binDir
    $me = [Security.Principal.WindowsIdentity]::GetCurrent().User.Value
    $sids = @($acl.Access | ForEach-Object { $_.IdentityReference.Translate([Security.Principal.SecurityIdentifier]).Value } | Sort-Object -Unique)
    L "$etiqueta bin ACL protected=$($acl.AreAccessRulesProtected) sids=$($sids -join ',')"
    Check "$etiqueta bin folder ACL is protected and only for the current user" ($acl.AreAccessRulesProtected -and $sids.Count -eq 1 -and $sids[0] -eq $me)
  } catch { Check "$etiqueta bin folder ACL readable" $false }
}

function Invoke-Alias([string]$arguments, [string]$stdin, [int]$timeoutMs = 30000, [string]$exe = $alias) {
  $psi = New-Object Diagnostics.ProcessStartInfo
  $psi.FileName = $exe; $psi.Arguments = $arguments
  $psi.UseShellExecute = $false
  $psi.RedirectStandardInput = $true; $psi.RedirectStandardOutput = $true; $psi.RedirectStandardError = $true
  $psi.CreateNoWindow = $true
  try { $p = [Diagnostics.Process]::Start($psi) } catch { return @{ Code = 'start-failed'; Out = ''; Err = $_.Exception.Message } }
  if ($stdin) { $p.StandardInput.Write($stdin) }
  $p.StandardInput.Close()
  $so = $p.StandardOutput.ReadToEndAsync(); $se = $p.StandardError.ReadToEndAsync()
  if (-not $p.WaitForExit($timeoutMs)) { $p.Kill(); return @{ Code = 'timeout'; Out = $so.Result; Err = $se.Result } }
  return @{ Code = $p.ExitCode; Out = $so.Result; Err = $se.Result }
}

function Wait-Panel {
  for ($i = 0; $i -lt 60; $i++) {
    $cand = Join-Path $realData 'panell.url'
    if (Test-Path $cand) {
      $u = (Get-Content $cand -Raw).Trim()
      try { $null = Invoke-WebRequest -UseBasicParsing "$u" -TimeoutSec 3; return $u.TrimEnd('/') } catch {}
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
    $txt = ''
    try { $txt = (New-Object IO.StreamReader($_.Exception.Response.GetResponseStream())).ReadToEnd() } catch {}
    return "ERROR $($_.Exception.Message) $txt"
  }
}

function Config-Command {
  if (-not (Test-Path $realClaude)) { return '' }
  try { return [string]((Get-Content $realClaude -Raw | ConvertFrom-Json).mcpServers.'9xadn'.command) } catch { return '' }
}

function Shortcut-Info {
  if (-not (Test-Path $lnk)) { return $null }
  $sh = New-Object -ComObject WScript.Shell
  $s = $sh.CreateShortcut($lnk)
  return @{ Target = $s.TargetPath; Args = $s.Arguments }
}

function Mcp-Tools([string]$exe = $alias) {
  $ini = '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","capabilities":{},"clientInfo":{"name":"claude-desktop-sim","version":"0"}}}' + "`n" + '{"jsonrpc":"2.0","method":"notifications/initialized"}' + "`n" + '{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}' + "`n"
  $m = Invoke-Alias 'mcp' $ini 40000 $exe
  L "mcp via ${exe}: exit=$($m.Code) err=$($m.Err.Trim())"
  $tools = @(); $init = $false
  $m.Out -split "\r?\n" | Where-Object { $_.Trim() } | ForEach-Object {
    try { $o = $_ | ConvertFrom-Json; if ($o.id -eq 1 -and $o.result) { $init = $true; L "   initialize -> $($o.result.serverInfo | ConvertTo-Json -Compress)" }; if ($o.id -eq 2) { $tools = @($o.result.tools | ForEach-Object { $_.name }) } } catch { L "   raw: $_" }
  }
  L "   tools/list -> $($tools.Count) tools: $($tools -join ', ')"
  return @{ Init = $init; Tools = $tools }
}

function Launch-Shortcut {
  Stop-App
  try { Start-Process -FilePath $lnk; L "started $lnk" } catch { L "shortcut launch FAILED: $($_.Exception.Message)" }
  $u = Wait-Panel
  if ($u) { L "panel up at $u after launching the shortcut" }
  Get-Process | Where-Object { $_.ProcessName -in @('9xADN', 'xen-node') } | ForEach-Object { L "running: pid=$($_.Id) name=$($_.ProcessName) path=$($_.Path)" }
  return $u
}

Clean-State

# ---------- 1. install ----------
L "######## INSTALL $Msix"
try { Add-AppxPackage -Path $Msix; L "Add-AppxPackage OK" } catch { L "Add-AppxPackage FAILED: $($_.Exception.Message)" }
$pkg = Get-AppxPackage -Name $IdentityName
Check "package installed" ([bool]$pkg)
if (-not $pkg) { exit 1 }
L "PackageFullName=$($pkg.PackageFullName) PFN=$($pkg.PackageFamilyName) InstallLocation=$($pkg.InstallLocation)"
L "alias present: $(Test-Path $alias)"

# First launch through the alias, as the Start menu / shortcut would.
$psi = New-Object Diagnostics.ProcessStartInfo
$psi.FileName = $alias; $psi.UseShellExecute = $false
try { $null = [Diagnostics.Process]::Start($psi); L "launched alias" } catch { L "launch via alias FAILED: $($_.Exception.Message)" }
$panel = Wait-Panel
Check "panel reachable after first launch" ([bool]$panel)
Start-Sleep 3
Get-Process | Where-Object { $_.ProcessName -in @('9xADN', 'xen-node') } | ForEach-Object { L "running: pid=$($_.Id) name=$($_.ProcessName) path=$($_.Path)" }

if ($panel) {
  L "GET /api/windows -> $(Api $panel GET '/api/windows' '')"
  L "POST /api/windows/install -> $(Api $panel POST '/api/windows/install' '{"engegada":false}')"
  L "POST /api/mcp/connecta claude -> $(Api $panel POST '/api/mcp/connecta' '{"client":"claude"}')"
  L "GET /api/mcp/clients -> $(Api $panel GET '/api/mcp/clients' '')"
}
Check "self-install copy %LOCALAPPDATA%\Programs\9xADN NOT created" (-not (Test-Path $programs))
Check "HKCU uninstall key 9xADN NOT created" (-not (Test-Path 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\9xADN'))

L "---- verification from unpackaged PowerShell ----"
$cmd = Config-Command
if (Test-Path $realClaude) { Get-Content $realClaude -Raw -split "\r?\n" | ForEach-Object { L "   | $_" } }
L "config command: $cmd"
Check "real Claude config exists and has 9xadn" ([bool]$cmd)
Check "config command is the unpackaged MCP copy $copia" ($cmd -ieq $copia)
Check "config command is not the WindowsApps execution alias" ($cmd -ine $alias)
Copia-Info "install:" $pkg.InstallLocation
Check "config command is not a versioned WindowsApps path" ($cmd -and ($cmd -notmatch '(?i)\\WindowsApps\\[^\\]+_\d'))
$virt = Join-Path $env:LOCALAPPDATA "Packages\$($pkg.PackageFamilyName)\LocalCache\Roaming\Claude\claude_desktop_config.json"
Check "no virtualized copy of the Claude config" (-not (Test-Path $virt))
$mcp = Mcp-Tools
Check "MCP initialize via alias" $mcp.Init
Check "MCP tools/list via alias returns 8 tools" ($mcp.Tools.Count -eq 8)
$mcpC = Mcp-Tools $copia
Check "MCP initialize over stdio via the unpackaged copy" $mcpC.Init
Check "MCP tools/list via the unpackaged copy returns 8 tools" ($mcpC.Tools.Count -eq 8)

$si = Shortcut-Info
Check "desktop shortcut 9xADN.lnk created on first launch" ([bool]$si)
if ($si) { L "shortcut target: $($si.Target) args: $($si.Args)" ; Check "shortcut target is the stable alias" ($si.Target -ieq $alias) }
$u = Launch-Shortcut
Check "desktop shortcut launches 9xADN" ([bool]$u)

# Turn the icon off from the panel, then on again.
if ($u) {
  L "POST icona off -> $(Api $u POST '/api/installacio/icona' '{"activa":false}')"
  Check "shortcut removed when turned off in the panel" (-not (Test-Path $lnk))
  L "POST icona on -> $(Api $u POST '/api/installacio/icona' '{"activa":true}')"
  Check "shortcut created again when turned on" (Test-Path $lnk)
}

# Simulate the old versioned path written by the earlier test build; the
# self-heal on the next start must repair it to the MCP copy.
Stop-App
if (Test-Path $realClaude) {
  $j = Get-Content $realClaude -Raw | ConvertFrom-Json
  $j.mcpServers.'9xadn'.command = Join-Path $pkg.InstallLocation '9xADN.exe'
  [IO.File]::WriteAllText($realClaude, ($j | ConvertTo-Json -Depth 10))
  L "wrote old versioned path: $(Config-Command)"
}
$null = Launch-Shortcut
Start-Sleep 2
$cmd = Config-Command
L "config command after restart: $cmd"
Check "old versioned WindowsApps path repaired to the MCP copy" ($cmd -ieq $copia)

# Simulate the WindowsApps execution alias written by the earlier test build
# (PR #349 at 95653d6); the self-heal must migrate it to the MCP copy.
Stop-App
if (Test-Path $realClaude) {
  $j = Get-Content $realClaude -Raw | ConvertFrom-Json
  $j.mcpServers.'9xadn'.command = $alias
  [IO.File]::WriteAllText($realClaude, ($j | ConvertTo-Json -Depth 10))
  L "wrote execution alias path: $(Config-Command)"
}
$null = Launch-Shortcut
Start-Sleep 2
$cmd = Config-Command
L "config command after restart: $cmd"
Check "WindowsApps execution alias migrated to the MCP copy" ($cmd -ieq $copia)

# ---------- 2. update to a higher version ----------
L "######## UPDATE $MsixUpdate"
Stop-App
$updated = $false
for ($try = 1; $try -le 3 -and -not $updated; $try++) {
  try { Add-AppxPackage -Path $MsixUpdate -ErrorAction Stop; $updated = $true; L "Add-AppxPackage (update) OK (attempt $try)" }
  catch { L "Add-AppxPackage (update) attempt $try FAILED: $($_.Exception.Message)"; Stop-App; Start-Sleep 3 }
}
$pkg2 = Get-AppxPackage -Name $IdentityName
L "after update: PackageFullName=$($pkg2.PackageFullName) InstallLocation=$($pkg2.InstallLocation)"
Check "updated to a higher package version" ($pkg2 -and $pkg2.PackageFullName -ne $pkg.PackageFullName)
$u = Launch-Shortcut
Check "desktop shortcut still launches 9xADN after the update" ([bool]$u)
Start-Sleep 2
$cmd = Config-Command
if (Test-Path $realClaude) { Get-Content $realClaude -Raw -split "\r?\n" | ForEach-Object { L "   | $_" } }
L "config command after update: $cmd"
Check "Claude config points to the MCP copy after the update" (Es-Copia $cmd)
Check "the path in the Claude config exists after the update" ((Es-Copia $cmd) -and (Test-Path -LiteralPath $cmd))
Copia-Info "update:" $pkg2.InstallLocation
$mcp = Mcp-Tools
Check "MCP tools/list via alias returns 8 tools after the update" ($mcp.Tools.Count -eq 8)
$mcpC = Mcp-Tools $cmd
Check "MCP initialize over stdio via the MCP copy after the update" $mcpC.Init
Check "MCP tools/list via the MCP copy returns 8 tools after the update" ($mcpC.Tools.Count -eq 8)
$si = Shortcut-Info
Check "shortcut still present after the update" ([bool]$si)
if ($si) { L "shortcut target after update: $($si.Target)"; Check "shortcut still targets the stable alias" ($si.Target -ieq $alias) }
Check "self-install copy still absent after the update" (-not (Test-Path $programs))

# ---------- 3. handover between Store and web exe ----------
function Panel-Version {
  $cand = Join-Path $realData 'panell.url'
  if (-not (Test-Path $cand)) { return '' }
  $b = (Get-Content $cand -Raw).Trim().TrimEnd('/')
  try { return [string]((Invoke-WebRequest -UseBasicParsing "$b/api/estat" -TimeoutSec 5).Content | ConvertFrom-Json).versio } catch { return '' }
}
function Start-Exe([string]$exe) {
  $psi = New-Object Diagnostics.ProcessStartInfo
  $psi.FileName = $exe; $psi.UseShellExecute = $false
  try { $null = [Diagnostics.Process]::Start($psi); L "started $exe" } catch { L "start FAILED $exe : $($_.Exception.Message)" }
}
function Wait-Version([string]$v, [int]$secs = 40) {
  for ($i = 0; $i -lt $secs; $i++) { if ((Panel-Version) -eq $v) { Start-Sleep 2; return ((Panel-Version) -eq $v) }; Start-Sleep 1 }
  return $false
}
function Procs { Get-Process | Where-Object { $_.ProcessName -in @('9xADN', 'xen-node') } | ForEach-Object { L "   running: pid=$($_.Id) name=$($_.ProcessName) path=$($_.Path)" } }

if ($OldExe -and $NewerExe) {
  L "######## HANDOVER Store <-> web exe"
  # The copy must survive the handover and still match the Store package.
  Copia-Info "before handover:" $pkg2.InstallLocation

  # a) older web exe 0.06.9 running, Store 0.06.10 starts -> older replaced
  Stop-App
  Start-Exe $OldExe
  Check "older web exe 0.06.9 running" (Wait-Version '0.06.9')
  Start-Exe $alias
  Check "Store 0.06.10 replaces the older running web exe 0.06.9" (Wait-Version '0.06.10')
  Procs

  # b) Store 0.06.10 running, older web exe 0.06.9 starts -> newer Store stays
  Stop-App
  Start-Exe $alias
  Check "Store 0.06.10 running" (Wait-Version '0.06.10')
  Start-Exe $OldExe
  Start-Sleep 12
  L "panel version after starting older web exe: $(Panel-Version)"
  Check "older web exe 0.06.9 does not close the newer Store instance" ((Panel-Version) -eq '0.06.10')
  Procs

  # c) Store 0.06.10 running, newer web exe 0.06.12 starts -> Store replaced
  Stop-App
  Start-Exe $alias
  Check "Store 0.06.10 running (again)" (Wait-Version '0.06.10')
  Start-Exe $NewerExe
  Check "newer web exe 0.06.12 replaces the older Store instance" (Wait-Version '0.06.12')
  Procs

  # d) newer web exe 0.06.12 running, Store 0.06.10 starts -> newer stays
  Stop-App
  Start-Exe $NewerExe
  Check "newer web exe 0.06.12 running" (Wait-Version '0.06.12')
  Start-Exe $alias
  Start-Sleep 12
  L "panel version after starting Store: $(Panel-Version)"
  Check "Store 0.06.10 does not close a newer running web exe 0.06.12" ((Panel-Version) -eq '0.06.12')
  Procs
  L "config command while the newer web exe is the running instance: $(Config-Command)"
  # En tornar a obrir la versió de la Store, l'autoreparació ha de tornar
  # a posar la drecera estable.
  Stop-App
  $null = Launch-Shortcut
  Start-Sleep 2
  L "config command after reopening the Store version: $(Config-Command)"
  Check "Claude config back to the MCP copy after reopening the Store version" (Es-Copia (Config-Command))
  Copia-Info "after handover:" $pkg2.InstallLocation
} else { L "handover test skipped (no OldExe/NewerExe)" }

Clean-State
L "######## RESULT: $script:fails failed checks"
if ($script:fails -gt 0) { exit 1 }
exit 0
