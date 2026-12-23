# 9xADN · prova 2, passos 4 a 12 (doc 29 §4) al portàtil, tot seguit. Si un pas diu que no, s'atura i no segueix.
param([string]$Limit = '2026-12-24 19:00 UTC', [string]$Gravacio = '', [int]$DiaGravacio = 0, [string]$Programa = 'xen-run.exe')
$ErrorActionPreference = 'Stop'
. (Join-Path (Split-Path -Parent $MyInvocation.MyCommand.Path) 'comu.ps1')
$X = Join-Path $Arrel $Programa
$Dades = Join-Path $Arrel 'dades'; $Creds = Join-Path $Arrel 'credencials'
$Sortida = Join-Path $Arrel 'sortida.9x'; $Torna = Join-Path $Arrel 'torna.9x'; $Buida = Join-Path $Arrel 'buida'
$frase = (Llegeix 'frase') + "`n"
function Xen([string]$op, [string]$ent = '', [hashtable]$env2 = @{}) {
    $r = Corre $X $op $ent $env2
    if ($r.Codi -ne 0) { Atura "xen-run $(($op -split ' ')[0]): $($r.Errors.Trim())" }
    $r
}
function Camp([string]$text, [string]$nom) { if ($text -match "(?m)^${nom}: (.+?)\r?$") { $Matches[1] } else { Atura "identitat no diu $nom" } }
if ((Test-Path $Dades) -or (Test-Path "$Buida")) { Atura 'ja hi ha dades d''un intent anterior: cal mirar-ho abans' }

if (-not $Gravacio) { $null = Llegeix 'token'; $global:LASTEXITCODE = 0; & (Join-Path $Aqui 'comprova-secrets.ps1'); if ($LASTEXITCODE) { exit 1 } }
$null = Vps 'bash ~/prova-2/prova2-vps.sh estat servei'                                             # pas 4
$sort = Vps 'cat ~/prova-2/sortida'
$id = Camp $sort 'XenID'; $h0 = Camp $sort 'registre'; $cap0 = Camp $sort 'capçalera'
& scp -q -o BatchMode=yes 'xen:prova-2/sortida.9x' $Sortida   # pas 5
if ($LASTEXITCODE -ne 0) { Atura 'no s''ha pogut baixar la còpia' }
$null = Xen "importa --data `"$Dades`" --in `"$Sortida`"" $frase
$i = (Xen "identitat --data `"$Dades`" --xen $id").Sortida
if ((Camp $i 'registre') -ne $h0) { Atura 'M1: el hash no és el de la sortida' }
Be 'M1: anada byte a byte'
$null = Xen "verify --data `"$Dades`" --xen $id"
Be 'M3: es reprodueix de zero al portàtil'

$n0 = [int](Camp $i 'cicles')                                                                        # pas 6
$null = Xen "resume --data `"$Dades`" --xen $id"
if ($Gravacio) { $r = Xen "cycle --data `"$Dades`" --xen $id --day $DiaGravacio --gravacio `"$Gravacio`" --mode agenda" }
else {
    New-Item -ItemType Directory -Force $Creds | Out-Null
    [IO.File]::WriteAllText((Join-Path $Creds 'github-token'), (Llegeix 'token'), $Utf8)
    try {
        $r = Corre $X "tick --data `"$Dades`" --xen $id --permet github:qtorb/9xadn --permet github:qtorb/rosmarops-web --mode agenda" '' @{ CREDENTIALS_DIRECTORY = $Creds }
    }
    finally { Remove-Item -Recurse -Force $Creds }
    if ($r.Codi -ne 0) { Atura "M0: el cicle ha fallat: $($r.Errors.Trim())" }
}
if ($r.Errors -match 'sense_token') { Atura 'M0: lectura anònima' }
if ($r.Sortida -notmatch '(?m)^cicle \d+: (\d+) peticions, (\d+) fallides') { Atura 'M0: no s''ha fet cap cicle nou' }
$pet = [int]$Matches[1]
if ($Matches[2] -ne '0' -or $pet -gt 40 -or ($pet -lt 1 -and -not $Gravacio)) { Atura "M0: $pet peticions, $($Matches[2]) fallides" }
$i = (Xen "identitat --data `"$Dades`" --xen $id").Sortida
if ([int](Camp $i 'cicles') -ne $n0 + 1) { Atura 'M0: no és un sol cicle' }
Be "M0: un cicle nou al portàtil, $pet peticions, 0 fallides"

$null = Xen "verify --data `"$Dades`" --xen $id"                                                     # pas 7
$null = Xen "pause --data `"$Dades`" --xen $id"
$null = Xen "exporta --data `"$Dades`" --xen $id --out `"$Torna`"" $frase
$i = (Xen "identitat --data `"$Dades`" --xen $id").Sortida
$h1 = Camp $i 'registre'
if ((Camp $i 'capçalera') -ne $cap0) { Atura 'M4: capçalera diferent' }
$null = Xen "importa --data `"$Buida`" --in `"$Torna`"" $frase
if ((Camp (Xen "identitat --data `"$Buida`" --xen $id").Sortida 'registre') -ne $h1) { Atura 'M3: la còpia de tornada no dona el mateix hash' }
Be 'M3: la còpia de tornada es refà al portàtil'
# El tallafoc del VPS bloqueja 6 connexions en 30 s, i aquí el Xen ja és fora: s'espera i es torna a provar.
for ($k = 1; $k -le 4; $k++) {
    if (-not $Gravacio) { Start-Sleep -Seconds 40 }
    & scp -q -o BatchMode=yes -o ConnectTimeout=20 $Torna 'xen:prova-2/torna.9x'
    if ($LASTEXITCODE -eq 0) { break }
}
if ($LASTEXITCODE -ne 0) { Atura 'no s''ha pogut pujar la còpia' }
$null = Vps "LIMIT='$Limit' bash ~/prova-2/prova2-vps.sh torna $h1" $frase                            # passos 8 a 10
$resum = Join-Path ([Environment]::GetFolderPath('UserProfile')) '9xadn-prova2-resultat.txt'
"sortida_servidor $h0`nimportacio_portatil $h0`nsortida_portatil $h1`nimportacio_servidor $h1`npeticions $pet" | Set-Content -Encoding ascii $resum
Be 'el Xen ha tornat al VPS'

if (-not $Gravacio) {                                                                                # pas 12, abans d'esborrar el token
    [Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12
    $t = Llegeix 'token'
    try { $null = Invoke-WebRequest -UseBasicParsing -Method Post -Uri 'https://api.github.com/credentials/revoke' -ContentType 'application/json' -Headers @{ 'User-Agent' = 'xen-prova' } -Body (@{ credentials = @($t) } | ConvertTo-Json) }
    catch { Write-Host 'AVÍS: la petició de revocar el token ha fallat' }
    $viu = $true
    for ($k = 0; $k -lt 10 -and $viu; $k++) {
        Start-Sleep -Seconds 6
        try { $null = Invoke-WebRequest -UseBasicParsing -Headers @{ Authorization = "Bearer $t"; 'User-Agent' = 'xen-prova' } -Uri 'https://api.github.com/repos/qtorb/9xadn' }
        catch { if ([int]$_.Exception.Response.StatusCode -eq 401) { $viu = $false } }
    }
    $t = $null
    if ($viu) { Write-Host 'AVÍS: el token encara respon; Albert l''ha de revocar a GitHub' } else { Be 'token revocat (GitHub respon 401)' }
}
$frase = $null                                                                                       # pas 11
Remove-Item -Recurse -Force $Arrel
if (Test-Path $Arrel) { Atura 'M10: la carpeta encara hi és' }
Be 'carpeta de la prova esborrada, sense paperera'
Write-Host "XEN $id"
Write-Host 'PASSOS 4 A 12 FETS. Falta la cerca de restes (M10).'
