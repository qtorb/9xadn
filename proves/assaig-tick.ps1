# 9xADN · assaig del pas 6 amb un Xen NOU i buit: comprova el token, la credencial i la xarxa al Windows. No toca el Xen #1.
$ErrorActionPreference = 'Stop'
. (Join-Path (Split-Path -Parent $MyInvocation.MyCommand.Path) 'comu.ps1')
$X = Join-Path $Arrel 'xen-run.exe'; $D = Join-Path $Arrel 'assaig-dades'; $C = Join-Path $Arrel 'assaig-credencials'
$ok = $false
try {
    $r = Corre $X "crea --data `"$D`" --graph projectes --font github:qtorb/9xadn --font github:qtorb/rosmarops-web"
    if ($r.Codi -ne 0) { Atura "crea: $($r.Errors.Trim())" }
    if ($r.Sortida -notmatch '[0-9a-f]{8}-[0-9a-f-]{27}') { Atura 'crea no diu cap identificador' }
    $id = $Matches[0]
    New-Item -ItemType Directory -Force $C | Out-Null
    [IO.File]::WriteAllText((Join-Path $C 'github-token'), (Llegeix 'token'), $Utf8)
    $r = Corre $X "tick --data `"$D`" --xen $id --permet github:qtorb/9xadn --permet github:qtorb/rosmarops-web --mode agenda" '' @{ CREDENTIALS_DIRECTORY = $C }
    Write-Host $r.Sortida.Trim(); Write-Host $r.Errors.Trim()
    $ok = $r.Codi -eq 0 -and $r.Errors -notmatch 'sense_token' -and $r.Sortida -match '(?m)^cicle \d+: ([1-9]\d*) peticions, 0 fallides'
}
finally { foreach ($p in $C, $D) { if (Test-Path $p) { Remove-Item -Recurse -Force $p } } }
if (-not $ok) { Atura 'el cicle d''assaig no ha anat bé' }
Be 'cicle d''assaig fet amb el token, i esborrat'
