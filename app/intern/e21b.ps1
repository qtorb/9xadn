# 9xADN · E21b guiada, part de l'ordinador (Windows). CTO, 22/12/2026.
# L'engeguen els fitxers .cmd de la carpeta del costat; no cal escriure cap ordre.
param([Parameter(Mandatory = $true)][ValidateSet('tot', 'comprova', 'desfes', 'quadres')][string]$Pas)
$ErrorActionPreference = 'Stop'
try { [Console]::OutputEncoding = New-Object System.Text.UTF8Encoding $false } catch { }

$Commit = '700d46724738d89925e20e7ca6be2f7eb0c0c6c7'      # versió revisada i assajada pel CTO (PR 133)
$Empremta = '790de7bfa0239a5e35d34ab4a94bb974d8493ba1d3d6f9868da41771e0a9fd6d'  # SHA-256 de SHA256SUMS, calculat pel CTO en una altra màquina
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

# El tallafoc del VPS (ufw limit) bloqueja 6 connexions en 30 s: mai més de 4 en 35 s.
$script:Connexions = @()
function Torn {
    if ($script:Connexions.Count -ge 4) {
        $falten = 35 - ((Get-Date) - $script:Connexions[-4]).TotalSeconds
        if ($falten -gt 0) { Write-Host '   Un moment...'; Start-Sleep -Seconds ([int][Math]::Ceiling($falten)) }
    }
    $script:Connexions += Get-Date
}

function Prepara {
    Titol 'Preparar el paquet i pujar-lo al VPS'
    Cal git 'Git'; Cal go 'Go'; Cal ssh 'OpenSSH'; Cal scp 'OpenSSH'
    Torn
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
    Torn
    try { Executa 'pujar' { scp -q -r e21b.nou xen: } } finally { Pop-Location }
    Torn
    Executa 'comprovar el paquet al VPS' { ssh xen "cd ~/e21b.nou && echo '$Empremta  SHA256SUMS' | sha256sum --quiet -c && sha256sum --quiet -c SHA256SUMS && rm -rf ~/e21b && mv ~/e21b.nou ~/e21b" }
    Be 'paquet pujat i comprovat'
}

function AlVps([string]$ordre) {
    Torn
    & ssh -t xen "cd ~/e21b && echo '$Empremta  SHA256SUMS' | sha256sum --quiet -c && sha256sum --quiet -c SHA256SUMS && $ordre"
    if ($LASTEXITCODE -ne 0) { Atura 'no ha acabat bé (mira la línia «ATURAT» o «MAL» de més amunt)' }
}

function Reinicia {
    Titol 'Reiniciar el VPS i comprovar que tot torna sol'
    Start-Sleep -Seconds 30 # el tallafoc del VPS (ufw limit) bloqueja 6 connexions en 30 s
    Torn
    $boot = BootId
    Torn
    & ssh xen 'sudo -n systemctl reboot'
    EsperaVps $boot
    Start-Sleep -Seconds 15
    AlVps 'bash e21b-vps.sh comprova'
}

# ---- Quadres de Windows: aquí enganxar funciona. Res del que s'hi escriu es desa.
function Finestra($titol, $alt) {
    Add-Type -AssemblyName System.Windows.Forms, System.Drawing
    [Windows.Forms.Application]::EnableVisualStyles()
    $f = New-Object Windows.Forms.Form
    $f.Text = "9xADN - $titol"
    $f.ClientSize = New-Object Drawing.Size(560, $alt)
    $f.StartPosition = 'CenterScreen'
    $f.FormBorderStyle = 'FixedDialog'
    $f.MaximizeBox = $false; $f.MinimizeBox = $false; $f.TopMost = $true
    $f.Font = New-Object Drawing.Font('Segoe UI', 10)
    $f.AutoScaleMode = 'Font'
    $f
}
function Posa($f, $tipus, $x, $y, $ample, $alt, $text) {
    $c = New-Object "Windows.Forms.$tipus"
    $c.Location = New-Object Drawing.Point($x, $y)
    $c.Size = New-Object Drawing.Size($ample, $alt)
    if ($text) { $c.Text = $text }
    $f.Controls.Add($c)
    $c
}
function Ensenya($f) {
    if ($Pas -ne 'quadres') { return $f.ShowDialog() }
    # Prova sense ningú davant: es pinta, es desa la imatge (dades inventades) i es tanca.
    $f.Show(); [Windows.Forms.Application]::DoEvents()
    $b = New-Object Drawing.Bitmap($f.Width, $f.Height)
    $f.DrawToBitmap($b, (New-Object Drawing.Rectangle(0, 0, $f.Width, $f.Height)))
    $script:Num++
    $b.Save((Join-Path $env:TEMP "9xadn-quadre-$($script:Num).png")); $f.Hide()
    return 'OK'
}

function QuadreCompte([string]$correu, [string]$avis) {
    $f = Finestra 'El teu compte de l''app' 330
    $null = Posa $f Label 20 15 520 42 "Amb aquest correu i aquesta contrasenya entraràs a l'app. Pots enganxar amb Ctrl+V."
    $null = Posa $f Label 20 65 180 24 'Correu'
    $tc = Posa $f TextBox 200 62 340 26 $correu
    $null = Posa $f Label 20 103 180 24 'Contrasenya nova'
    $t1 = Posa $f TextBox 200 100 340 26 ''
    $null = Posa $f Label 20 141 180 24 'Un altre cop'
    $t2 = Posa $f TextBox 200 138 340 26 ''
    $t1.UseSystemPasswordChar = $true; $t2.UseSystemPasswordChar = $true
    $veu = Posa $f CheckBox 200 172 340 26 'Ensenya la contrasenya'
    $veu.Add_CheckedChanged({ $t1.UseSystemPasswordChar = -not $veu.Checked; $t2.UseSystemPasswordChar = -not $veu.Checked }.GetNewClosure())
    $e = Posa $f Label 20 205 520 62 $avis
    $e.ForeColor = [Drawing.Color]::Firebrick
    $ok = Posa $f Button 300 280 115 34 'Continua'
    $no = Posa $f Button 425 280 115 34 'Cancel·la'
    $no.DialogResult = 'Cancel'
    $f.AcceptButton = $ok; $f.CancelButton = $no
    $ok.Add_Click({
            $tc.Text = $tc.Text.Trim()
            if ($tc.Text -notmatch '^[^@\s]+@[^@\s]+\.[^@\s]+$') { $e.Text = 'El correu no sembla una adreça.' }
            elseif ($t1.Text.Length -lt 12) { $e.Text = "La contrasenya ha de tenir 12 caràcters o més. Ara en té $($t1.Text.Length)." }
            elseif ($t1.Text -cne $t2.Text) { $e.Text = 'Les dues contrasenyes no són iguals.' }
            else { $f.DialogResult = 'OK' }
        }.GetNewClosure())
    if ($correu) { $f.ActiveControl = $t1 } else { $f.ActiveControl = $tc }
    $r = Ensenya $f
    $d = @($tc.Text, $t1.Text)
    $f.Dispose()
    if ("$r" -ne 'OK') { Atura 'has cancel·lat. Encara no hi ha cap compte; pots tornar a fer doble clic a 1-APP' }
    return $d
}

function Tancable($f, $desat, $ok) {
    # Només es pot continuar quan es marca que ja és desat, i no es tanca per error.
    $f.ActiveControl = $desat
    $ok.Enabled = $false; $ok.DialogResult = 'OK'
    $desat.Add_CheckedChanged({ $ok.Enabled = $desat.Checked }.GetNewClosure())
    $f.Add_FormClosing({ param($s, $a) if ($s.Visible -and -not $desat.Checked) { $a.Cancel = $true } }.GetNewClosure())
}
function BotoCopia($f, $x, $y, $caixa) {
    $b = Posa $f Button $x $y 90 30 'Copia'
    $b.Add_Click({ [Windows.Forms.Clipboard]::SetText($caixa.Text); $b.Text = 'Copiat' }.GetNewClosure())
}

function QuadreClau([string]$clau) {
    $f = Finestra 'Clau de la còpia dels comptes' 250
    $null = Posa $f Label 20 15 520 48 "Desa aquesta clau a Proton Pass amb el nom «9xadn clau copia comptes». Sense ella no es pot obrir la còpia dels comptes. No l'enviïs a ningú."
    $t = Posa $f TextBox 20 72 420 78 $clau
    $t.Multiline = $true; $t.ReadOnly = $true
    BotoCopia $f 450 72 $t
    $desat = Posa $f CheckBox 20 165 520 26 'Ja l''he desada a Proton Pass'
    $ok = Posa $f Button 425 202 115 34 'Continua'
    Tancable $f $desat $ok
    $null = Ensenya $f
    $f.Dispose()
}

function QuadreCodis([string]$clau, [string[]]$codis, [string]$png) {
    $f = Finestra 'Codi del mòbil i codis de recuperació' 565
    $null = Posa $f Label 20 12 520 24 '1. Escaneja aquest codi amb l''app d''autenticació del mòbil:'
    $im = Posa $f PictureBox 20 38 210 210 ''
    $im.SizeMode = 'Zoom'; $im.BackColor = [Drawing.Color]::White
    $im.Image = [Drawing.Image]::FromStream((New-Object IO.MemoryStream(, [Convert]::FromBase64String($png))))
    $null = Posa $f Label 285 40 255 44 'Si no el pots escanejar, copia-hi aquesta clau:'
    $t = Posa $f TextBox 285 88 255 50 $clau
    $t.Multiline = $true; $t.ReadOnly = $true
    BotoCopia $f 285 145 $t
    $null = Posa $f Label 20 256 520 24 '2. Desa aquests 10 codis de recuperació a Proton Pass:'
    $t2 = Posa $f TextBox 20 282 420 200 ''
    $t2.Multiline = $true; $t2.ReadOnly = $true; $t2.ScrollBars = 'Vertical'
    $t2.Text = $codis -join "`r`n"
    BotoCopia $f 450 282 $t2
    $desat = Posa $f CheckBox 20 490 520 26 'Ja he fet els dos passos. Això només surt una vegada'
    $ok = Posa $f Button 425 522 115 34 'Continua'
    Tancable $f $desat $ok
    $null = Ensenya $f
    $f.Dispose()
}

function ClauCopia {
    # La còpia diària dels comptes surt xifrada amb aquesta clau. La privada no va mai al VPS.
    Titol 'Clau de la còpia dels comptes'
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
    QuadreClau $Matches[1]
    return $publica
}

function Sudo([string]$que) {
    Torn
    $r = @(& ssh xen "cd ~/e21b && sudo -n bash e21b-vps.sh $que")
    if ($LASTEXITCODE -ne 0) { Atura "el VPS no ha respost bé ($que)" }
    return $r
}

function CreaCompte($d) {
    while ($true) {
        # Va xifrat per l'SSH i per l'entrada del programa: ni a la línia d'ordres ni a cap fitxer.
        $b = [Convert]::ToBase64String([Text.Encoding]::UTF8.GetBytes("$($d[0])`n$($d[1])"))
        Torn
        $r = @($b | & ssh xen 'cd ~/e21b && sudo -n bash e21b-vps.sh alta')
        $b = $null
        if ($LASTEXITCODE -ne 0 -or $r.Count -eq 0) { Atura 'el VPS no ha respost en crear el compte' }
        if ($r[0] -eq 'FET') { break }
        if ($r[0] -notmatch '^REFUSAT (.*)') { Atura "no s'ha pogut crear el compte: $($r[0])" }
        $d = QuadreCompte $d[0] "No s'ha acceptat: $($Matches[1])."
    }
    $clau = ''; $png = ''; $codis = @()
    foreach ($l in $r) {
        if ($l -match '^CLAU (.+)') { $clau = $Matches[1] }
        elseif ($l -match '^CODI (.+)') { $codis += $Matches[1] }
        elseif ($l -match '^QR (.+)') { $png = $Matches[1] }
    }
    QuadreCodis $clau $codis $png
    Be 'compte creat'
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
        $estat = Sudo 'estat'
        $clau = ''
        if ($estat -contains 'AGE_NO') { $clau = ClauCopia }
        $dades = $null
        if ($estat -contains 'COMPTE_NO') {
            Titol 'El teu compte de l''app'
            Write-Host '   Omple el quadre que s''ha obert (potser és darrere d''una altra finestra).'
            $dades = QuadreCompte '' ''
        }
        Titol 'Instal·lar l''app al VPS'
        AlVps "sudo -n bash e21b-vps.sh posa $clau"
        if ($dades) { CreaCompte $dades; $dades = $null }
        AlVps 'sudo -n bash e21b-vps.sh acaba'
        Reinicia
        DesDeFora
        Be 'APP FETA. Obre https://app.9xadn.com al mòbil'
    }
    'quadres' {
        # Prova dels quadres amb dades inventades: no es connecta enlloc.
        $script:Num = 0
        $null = QuadreCompte 'prova@prova.test' 'No s''ha acceptat: la contrasenya és massa curta (mínim 12 caràcters).'
        QuadreClau ('AGE-SECRET-KEY-1' + ('Q' * 58))
        # QR d'un compte inventat.
        $png = 'iVBORw0KGgoAAAANSUhEUgAAANQAAADUAQAAAADMpTC1AAAB+ElEQVR42u2YMY4kMQwDy4vJyz+Y/z+rf0C/gBd4NjlgQwF3wDpqtANCMilKWuWnc774+fze/TN3a63NXovDYrFhr7X2DB6trYFGgraprc0E3gtY8g6H573LWgSW07kWOWHFsMff9ryXR/YG3nuQLy+gbOiiZrm7yy5DfFllgX+XFjBnKL5eypyys/B5319zegBjTEGjFuyMHmiVEJTENAlNHMMjUqhWTDEmc/FRamhNL2gCc/EZkDQfqNIwmU9pk+bzaWkG44uQUEGDVegoP9umCDEhps7FV2qCxBgSIx3Ek4JqYzSVDOo9YKg2ImlTB/N52YGxLYGmMsiXgvSaRL1eMfV+XwD2eHyu4EktmzH/29mQRTccghs4nemv79PdLH4KtlicrS+XnKC92IP1hdBYINC2tZmsL1Fjeo3hY4Bz8bVNE1QouZqY08PZawMNj1ml+4kZ7Jds06itNcZ20v9u/cxtlW6n1tH6aayhaduYkkE91HpFAE2oGeWnEtomRcMV4qD+qqSkIRCbOJXPF5ztg7ssuwKc7ej8kDsxIJjbbM/ms+XWtF5k6xTeZ/7LMiw5FIb9z1YTEnvdz47OY3ibwDv29U4rHexf4EBCfA7njWYP7ntQuCYP9FuAmdwvFdNvdycO4t1lTz62lFwz6pgefvet//HdH2TsJ2FtzRzxAAAAAElFTkSuQmCC'
        QuadreCodis ('A' * 32) @(1..10 | ForEach-Object { 'AAAA-BBBB-CCCC-DDDD' }) $png
        Be "3 quadres pintats a $env:TEMP\9xadn-quadre-1..3.png"
    }
    'comprova' { AlVps 'bash e21b-vps.sh comprova'; DesDeFora }
    'desfes' {
        Titol 'Tancar l''app'
        AlVps 'sudo -n bash e21b-vps.sh desfes'
    }
}
