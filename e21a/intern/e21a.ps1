# 9xADN · E21a guiada, part de l'ordinador (Windows). CTO, 21/12/2026.
# L'engeguen els fitxers .cmd de la carpeta del costat; no cal escriure cap ordre.
param([Parameter(Mandatory = $true)][ValidateSet('tot', 'comprova', 'correu', 'desfes')][string]$Pas)
$ErrorActionPreference = 'Stop'
try { [Console]::OutputEncoding = New-Object System.Text.UTF8Encoding $false } catch { }

$Commit = '5199d28d4a22248b62f0aacf83cbc51c30ff9e64'      # main revisat i assajat pel CTO
$Empremta = '0317d7fb70995c766d8d5d28d6865aaeb00bce51f1c39c97f94ba5d9138eb283'  # SHA-256 de SHA256SUMS, calculat pel CTO en una altra màquina
$Repo = 'https://github.com/qtorb/9xadn'
$Aqui = Split-Path -Parent $MyInvocation.MyCommand.Path
$Feina = Join-Path ([Environment]::GetFolderPath('UserProfile')) '9xadn-e21a'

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
    & ssh -o ConnectTimeout=15 xen 'sudo -n true && rm -rf ~/e21.nou'
    if ($LASTEXITCODE -ne 0) { Atura 'no puc entrar al VPS amb «ssh xen», o sudo encara demana contrasenya' }
    Be 'el VPS respon i sudo no demana contrasenya'
    New-Item -ItemType Directory -Force $Feina | Out-Null
    $codi = Join-Path $Feina 'codi'
    $dist = Join-Path $Feina 'e21.nou'
    if (-not (Test-Path (Join-Path $codi '.git'))) {
        Executa 'baixar el codi' { git -c core.autocrlf=false clone --quiet --config core.autocrlf=false $Repo $codi }
    }
    Executa 'actualitzar el codi' { git -C $codi fetch --quiet origin main }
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
        Copy-Item (Join-Path $Aqui 'e21a-vps.sh'), (Join-Path $Aqui 'SHA256SUMS') $dist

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
    try { Executa 'pujar' { scp -q -r e21.nou xen: } } finally { Pop-Location }
    Executa 'comprovar el paquet al VPS' { ssh xen "cd ~/e21.nou && echo '$Empremta  SHA256SUMS' | sha256sum --quiet -c && sha256sum --quiet -c SHA256SUMS && rm -rf ~/e21 && mv ~/e21.nou ~/e21" }
    Be 'paquet pujat i comprovat'
}

function AlVps([string]$ordre) {
    & ssh -t xen "cd ~/e21 && echo '$Empremta  SHA256SUMS' | sha256sum --quiet -c && sha256sum --quiet -c SHA256SUMS && $ordre"
    if ($LASTEXITCODE -ne 0) { Atura 'no ha acabat bé (mira la línia «ATURAT» o «MAL» de més amunt)' }
}

function Reinicia {
    Titol 'Reiniciar el VPS i comprovar que tot torna sol'
    Start-Sleep -Seconds 30 # el tallafoc del VPS (ufw limit) bloqueja 6 connexions en 30 s
    $boot = BootId
    & ssh xen 'sudo -n systemctl reboot'
    EsperaVps $boot
    Start-Sleep -Seconds 15
    AlVps 'bash e21a-vps.sh comprova'
}

switch ($Pas) {
    'tot' {
        Prepara
        Titol 'Instal·lar l''E21a al VPS'
        AlVps 'sudo -n bash e21a-vps.sh installa'
        Reinicia
        Be 'E21a FETA. Demà, després de les 5.15, fes 2-COMPROVA'
    }
    'comprova' { AlVps 'bash e21a-vps.sh comprova' }
    'correu' {
        Titol 'Posar la bústia dels avisos'
        AlVps 'sudo -n bash e21a-vps.sh correu'
    }
    'desfes' {
        Titol 'Desfer l''E21a'
        AlVps 'sudo -n bash e21a-vps.sh desfes'
    }
}
