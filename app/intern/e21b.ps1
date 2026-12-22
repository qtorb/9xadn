# 9xADN · E21b guiada, part de l'ordinador (Windows). CTO, 22/12/2026.
# L'engeguen els fitxers .cmd de la carpeta del costat; no cal escriure cap ordre.
param([Parameter(Mandatory = $true)][ValidateSet('tot', 'comprova', 'desfes')][string]$Pas)
$ErrorActionPreference = 'Stop'
try { [Console]::OutputEncoding = New-Object System.Text.UTF8Encoding $false } catch { }

$Commit = '700d46724738d89925e20e7ca6be2f7eb0c0c6c7'      # versió revisada i assajada pel CTO (PR 133)
$Empremta = '4a2a435d95a69587a00aea0c153ccfc326798fd6def7ad83620d5445e7140df4'  # SHA-256 de SHA256SUMS, calculat pel CTO en una altra màquina
$Repo = 'https://github.com/qtorb/9xadn'
$Aqui = Split-Path -Parent $MyInvocation.MyCommand.Path
$Feina = Join-Path ([Environment]::GetFolderPath('UserProfile')) '9xadn-e21b'

function Titol($t) { Write-Host ''; Write-Host "== $t" -ForegroundColor Cyan }
function Be($t) { Write-Host "   BÉ   $t" -ForegroundColor Green }
function Atura($t) {
    Write-Host ''
    Write-Host "   ATURAT: $t" -ForegroundColor Red
    Write-Host '   Copia el que surt en aquesta finestra i enganxa-ho al fil del CTO.'
    exit 1
}
function Cal($nom, $que) { if (-not (Get-Command $nom -ErrorAction SilentlyContinue)) { Atura "falta $que en aquest ordinador" } }
function Sha($f) { (Get-FileHash -Algorithm SHA256 -LiteralPath $f).Hash.ToLower() }
function Executa($que, [scriptblock]$ordre) { & $ordre; if ($LASTEXITCODE -ne 0) { Atura "$que ha fallat (codi $LASTEXITCODE)" } }

function EsperaVps([string]$bootAbans) {
    # Amb «Stop», el PowerShell 5.1 s'atura quan ssh escriu a la sortida d'errors.
    $ErrorActionPreference = 'Continue'
    Write-Host '   Espero que el VPS torni (normalment, 1 o 2 minuts)...'
    for ($i = 0; $i -lt 24; $i++) {
        Start-Sleep -Seconds 12 # el tallafoc del VPS (ufw limit) bloqueja 6 connexions en 30 s
        $b = & ssh -o BatchMode=yes -o ConnectTimeout=5 xen 'cat /proc/sys/kernel/random/boot_id' 2>$null
        if ($LASTEXITCODE -eq 0 -and "$b".Trim() -ne '' -and "$b".Trim() -ne $bootAbans) { Be 'el VPS ha tornat'; return }
    }
    Atura 'el VPS no respon després de 5 minuts. Mira la consola KVM al panell d''OVHcloud'
}
function BootId {
    $b = & ssh -o ConnectTimeout=10 xen 'cat /proc/sys/kernel/random/boot_id'
    if ($LASTEXITCODE -ne 0) { Atura 'no puc entrar al VPS amb «ssh xen»' }
    "$b".Trim()
}

function Prepara {
    Titol 'Preparar el paquet i pujar-lo al VPS'
    Cal git 'Git'; Cal go 'Go'; Cal ssh 'OpenSSH'; Cal scp 'OpenSSH'
    & ssh -o ConnectTimeout=15 xen 'sudo -n true && rm -rf ~/e21b.nou'
    if ($LASTEXITCODE -ne 0) { Atura 'no puc entrar al VPS amb «ssh xen», o sudo encara demana contrasenya' }
    Be 'el VPS respon i sudo no demana contrasenya'
    New-Item -ItemType Directory -Force $Feina | Out-Null
    $codi = Join-Path $Feina 'codi'
    $dist = Join-Path $Feina 'e21b.nou'
    if (-not (Test-Path (Join-Path $codi '.git'))) {
        Executa 'baixar el codi' { git -c core.autocrlf=false clone --quiet --config core.autocrlf=false $Repo $codi }
    }
    Executa 'actualitzar el codi' { git -C $codi fetch --quiet origin main }
    $ErrorActionPreference = 'Continue'
    & git -C $codi merge-base --is-ancestor $Commit origin/main 2>$null
    if ($LASTEXITCODE -ne 0) { Atura 'la PR 133 encara no és fusionada: fusiona-la a GitHub i torna a fer doble clic. No s''ha tocat res' }
    $ErrorActionPreference = 'Stop'
    Executa 'triar la versió revisada' { git -C $codi checkout --quiet --force --detach $Commit }
    Executa 'netejar' { git -C $codi clean -fdxq }
    if (Test-Path $dist) { Remove-Item -Recurse -Force $dist }
    New-Item -ItemType Directory $dist | Out-Null

    $env:GOOS = 'linux'; $env:GOARCH = 'amd64'; $env:GOAMD64 = 'v1'; $env:CGO_ENABLED = '0'
    $env:GOFLAGS = ''; $env:GOEXPERIMENT = ''; $env:GOWORK = 'off'; $env:GOTOOLCHAIN = 'go1.26.12'
    Push-Location $codi
    try {
        foreach ($c in 'xen-motor', 'xen-id', 'xen-api') {
            Write-Host "   Compilo $c..."
            Executa "compilar $c" { go build -trimpath -buildvcs=false -o (Join-Path $dist $c) "./cmd/$c" }
        }
        Copy-Item -Recurse (Join-Path $codi 'deploy/e21') (Join-Path $dist 'deploy')
        Copy-Item -Recurse (Join-Path $codi 'web/xen') (Join-Path $dist 'web-xen')
        Copy-Item (Join-Path $Aqui 'e21b-vps.sh'), (Join-Path $Aqui 'SHA256SUMS') $dist

        # Tot ha de ser idèntic al que el CTO ha compilat i provat a part.
        $sums = Join-Path $dist 'SHA256SUMS'
        if ((Sha $sums) -ne $Empremta) { Atura 'el fitxer SHA256SUMS no és el del CTO' }
        $n = 0
        foreach ($l in [IO.File]::ReadAllLines($sums)) {
            $h, $f = $l -split '  ', 2
            if ((Sha (Join-Path $dist $f)) -ne $h) { Atura "$f no surt igual que el del CTO. No s'ha pujat res" }
            $n++
        }
        Be "$n fitxers idèntics als que ha provat el CTO"
    }
    finally { Pop-Location }

    Write-Host '   Pujo el paquet al VPS...'
    Push-Location $Feina
    try { Executa 'pujar' { scp -q -r e21b.nou xen: } } finally { Pop-Location }
    Executa 'comprovar el paquet al VPS' { ssh xen "cd ~/e21b.nou && echo '$Empremta  SHA256SUMS' | sha256sum --quiet -c && sha256sum --quiet -c SHA256SUMS && rm -rf ~/e21b && mv ~/e21b.nou ~/e21b" }
    Be 'paquet pujat i comprovat'
}

function AlVps([string]$ordre) {
    & ssh -t xen "cd ~/e21b && echo '$Empremta  SHA256SUMS' | sha256sum --quiet -c && sha256sum --quiet -c SHA256SUMS && $ordre"
    if ($LASTEXITCODE -ne 0) { Atura 'no ha acabat bé (mira la línia «ATURAT» o «MAL» de més amunt)' }
}

function Reinicia {
    Titol 'Reiniciar el VPS i comprovar que tot torna sol'
    Start-Sleep -Seconds 30 # el tallafoc del VPS (ufw limit) bloqueja 6 connexions en 30 s
    $boot = BootId
    & ssh xen 'sudo -n systemctl reboot'
    EsperaVps $boot
    Start-Sleep -Seconds 15
    AlVps 'bash e21b-vps.sh comprova'
}

function ClauCopia {
    # La còpia diària dels comptes surt xifrada amb aquesta clau. La privada no va mai al VPS.
    $ja = & ssh xen 'grep -c ^AGE_DESTINATARI=age1 /etc/xen-run/e21.env'
    if ("$ja".Trim() -eq '1') { return '' }
    Write-Host ''
    Write-Host '== Clau de la còpia dels comptes' -ForegroundColor Cyan
    Write-Host '   La preparo (fins a un minut)...'
    foreach ($v in 'GOOS', 'GOARCH', 'GOAMD64') { Remove-Item "Env:$v" -ErrorAction SilentlyContinue }
    $exe = Join-Path $Feina 'age-keygen.exe'
    $env:GOBIN = $Feina
    Push-Location $Feina
    # Go i age-keygen escriuen per la sortida d'errors encara que tot vagi bé.
    $ErrorActionPreference = 'Continue'
    try {
        & go install 'filippo.io/age/cmd/age-keygen@v1.2.1' 2>$null | Out-Null
        if ($LASTEXITCODE -ne 0) { Atura 'no s''ha pogut preparar age-keygen' }
        if (-not (Test-Path $exe)) { $exe = Join-Path $Feina 'age-keygen' }
        $k = (& $exe 2>$null) -join "`n"
    }
    finally { Pop-Location }
    if ($k -notmatch 'public key: (age1[a-z0-9]{58})') { Atura 'age-keygen no ha donat cap clau' }
    $publica = $Matches[1]
    if ($k -notmatch '(AGE-SECRET-KEY-1[A-Z0-9]{58})') { Atura 'age-keygen no ha donat cap clau' }
    Write-Host '   Desa aquesta clau a Proton Pass amb el nom «9xadn clau copia comptes».'
    Write-Host '   Sense ella no es pot obrir la còpia dels comptes. No l''enganxis al fil.'
    Write-Host ''
    Write-Host "   $($Matches[1])"
    Write-Host ''
    while ((Read-Host '   Quan la tinguis desada, escriu FET i prem Intro').Trim() -ne 'fet') { }
    try { Clear-Host } catch { }
    return $publica
}

function DesDeFora {
    # Només si s'hi arriba: el certificat ja l'ha comprovat el VPS.
    $c = New-Object Net.Sockets.TcpClient
    try { $ok = $c.ConnectAsync('app.9xadn.com', 443).Wait(8000) } catch { $ok = $false } finally { $c.Close() }
    if ($ok) { Be 'des d''aquest ordinador s''arriba a app.9xadn.com' }
    else { Write-Host '   NOTA des d''aquest ordinador encara no s''hi arriba. Prova-ho al mòbil; si tampoc, digues-ho al fil.' -ForegroundColor Yellow }
}

switch ($Pas) {
    'tot' {
        Prepara
        AlVps 'bash e21b-vps.sh abans'
        $clau = ClauCopia
        Titol 'Instal·lar l''app al VPS'
        AlVps "sudo -n bash e21b-vps.sh installa $clau"
        Reinicia
        DesDeFora
        Be 'APP FETA. Obre https://app.9xadn.com al mòbil'
    }
    'comprova' { AlVps 'bash e21b-vps.sh comprova'; DesDeFora }
    'desfes' {
        Titol 'Tancar l''app'
        AlVps 'sudo -n bash e21b-vps.sh desfes'
    }
}
