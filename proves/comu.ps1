# 9xADN · peces comunes de les proves 1 i 2 al portàtil. Cap secret va a la pantalla ni a cap línia d'ordres.
$ErrorActionPreference = 'Stop'
try { [Console]::OutputEncoding = New-Object System.Text.UTF8Encoding $false } catch { }
# Sense això, en una consola UTF-8 el PowerShell 5.1 posa un BOM al davant de tot el que Corre escriu.
try { [Console]::InputEncoding = New-Object System.Text.UTF8Encoding $false } catch { }
$Arrel = Join-Path ([Environment]::GetFolderPath('UserProfile')) '9xadn-prova2'
$Secrets = Join-Path $Arrel 'secrets'
$Aqui = Split-Path -Parent $MyInvocation.MyCommand.Path
$Utf8 = New-Object System.Text.UTF8Encoding $false
function Be($t) { Write-Host "BÉ   $t   [$((Get-Date).ToUniversalTime().ToString('yyyy-MM-ddTHH:mm:ssZ'))]" }
function Atura($t) { Write-Host "ATURAT: $t"; exit 1 }
function Desa([string]$nom, [string]$valor) {
    New-Item -ItemType Directory -Force $Secrets | Out-Null
    # Xifrat per Windows (DPAPI) amb l'usuari d'Albert: un altre usuari o un altre ordinador no ho poden obrir.
    ConvertTo-SecureString $valor -AsPlainText -Force | ConvertFrom-SecureString | Set-Content -Encoding ascii (Join-Path $Secrets $nom)
}
function Llegeix([string]$nom) {
    $f = Join-Path $Secrets $nom
    if (-not (Test-Path $f)) { Atura "falta ${nom}: cal omplir el quadre" }
    (New-Object Net.NetworkCredential '', ((Get-Content $f -TotalCount 1) | ConvertTo-SecureString)).Password
}
function Corre([string]$exe, [string]$opcions, [string]$entrada = '', [hashtable]$entorn = @{}) {
    # Escriu els bytes tal com són a l'entrada: el PowerShell 5.1, amb |, canviaria els accents i els finals de línia.
    $i = New-Object Diagnostics.ProcessStartInfo $exe, $opcions
    $i.UseShellExecute = $false; $i.RedirectStandardInput = $true; $i.RedirectStandardOutput = $true; $i.RedirectStandardError = $true
    $i.StandardOutputEncoding = $Utf8; $i.StandardErrorEncoding = $Utf8; $i.CreateNoWindow = $true
    foreach ($k in $entorn.Keys) { $i.EnvironmentVariables[$k] = $entorn[$k] }
    $p = [Diagnostics.Process]::Start($i)
    $o = $p.StandardOutput.ReadToEndAsync(); $e = $p.StandardError.ReadToEndAsync()
    $b = $Utf8.GetBytes($entrada)
    try { $p.StandardInput.BaseStream.Write($b, 0, $b.Length); $p.StandardInput.BaseStream.Flush(); $p.StandardInput.BaseStream.Close() } catch { }
    $p.WaitForExit()
    [pscustomobject]@{ Codi = $p.ExitCode; Sortida = $o.Result; Errors = $e.Result }
}
$SshExe = 'ssh'
function Vps([string]$ordre, [string]$entrada = '') {
    $r = Corre $SshExe "-o BatchMode=yes -o ConnectTimeout=20 -o ServerAliveInterval=30 xen `"$ordre`"" $entrada
    if ($r.Sortida.Trim()) { Write-Host $r.Sortida.TrimEnd() }
    if ($r.Codi -ne 0) { if ($r.Errors.Trim()) { Write-Host $r.Errors.TrimEnd() }; Atura "el VPS ha dit que no (codi $($r.Codi))" }
    $r.Sortida
}
