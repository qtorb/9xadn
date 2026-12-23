# 9xADN · compila els programes del commit revisat, comprova'ls contra SHA256SUMS i puja'ls al VPS (no toca res del servei).
param([switch]$NomesLocal)
$ErrorActionPreference = 'Stop'
. (Join-Path (Split-Path -Parent $MyInvocation.MyCommand.Path) 'comu.ps1')
$Commit = '40289adeb93c3921dacab4f6fd200434b0a5f6e2'
$Src = Join-Path (Join-Path ([Environment]::GetFolderPath('UserProfile')) '9xadn-assaig') 'src'
$Dist = Join-Path (Join-Path ([Environment]::GetFolderPath('UserProfile')) '9xadn-assaig') 'dist'
if ((& git -C $Src rev-parse HEAD) -ne $Commit) { Atura 'el codi no és al commit revisat' }
if (& git -C $Src status --porcelain) { Atura 'el codi té canvis' }
if (Test-Path $Dist) { Remove-Item -Recurse -Force $Dist }
New-Item -ItemType Directory -Force $Dist, $Arrel | Out-Null
$env:GOARCH = 'amd64'; $env:GOAMD64 = 'v1'; $env:CGO_ENABLED = '0'; $env:GOFLAGS = ''; $env:GOEXPERIMENT = ''; $env:GOWORK = 'off'; $env:GOTOOLCHAIN = 'go1.26.12'
Push-Location $Src
try {
    $env:GOOS = 'linux'
    foreach ($c in 'xen-run', 'xen-explica', 'xen-prova-model') { & go build -trimpath -buildvcs=true -o (Join-Path $Dist $c) "./cmd/$c"; if ($LASTEXITCODE -ne 0) { Atura "compilar $c" } }
    $env:GOOS = 'windows'
    & go build -trimpath -buildvcs=false -o (Join-Path $Dist 'xen-run.exe') ./cmd/xen-run; if ($LASTEXITCODE -ne 0) { Atura 'compilar xen-run.exe' }
}
finally { Pop-Location; Remove-Item Env:GOOS }
foreach ($f in 'prova1-vps.sh', 'sonda-model.py', 'prova2-vps.sh', 'guarda.sh') { Copy-Item (Join-Path $Aqui $f) $Dist }
$tot = @{}
foreach ($l in Get-Content (Join-Path $Aqui 'SHA256SUMS')) {
    $h, $n = $l -split '\s+', 2; $tot[$n] = $l
    if ((Get-FileHash -Algorithm SHA256 (Join-Path $Dist $n)).Hash.ToLower() -ne $h) { Atura "$n no és el revisat" }
}
Be 'els vuit fitxers són els revisats'
Copy-Item (Join-Path $Dist 'xen-run.exe') $Arrel
[IO.File]::WriteAllText((Join-Path $Dist 'S1'), ((@('xen-run', 'xen-explica', 'xen-prova-model', 'prova1-vps.sh', 'sonda-model.py') | ForEach-Object { $tot[$_] }) -join "`n") + "`n")
[IO.File]::WriteAllText((Join-Path $Dist 'S2'), ((@('xen-run', 'prova2-vps.sh', 'guarda.sh') | ForEach-Object { $tot[$_] }) -join "`n") + "`n")
if ($NomesLocal) { exit 0 }
$null = Vps 'umask 077; test ! -e ~/prova-1 && test ! -e ~/prova-2 && mkdir -m 700 ~/prova-1 ~/prova-2'
Push-Location $Dist
try {
    & scp -q -o BatchMode=yes xen-run xen-explica xen-prova-model prova1-vps.sh sonda-model.py S1 xen:prova-1/; if ($LASTEXITCODE -ne 0) { Atura 'pujar prova 1' }
    & scp -q -o BatchMode=yes xen-run prova2-vps.sh guarda.sh S2 xen:prova-2/; if ($LASTEXITCODE -ne 0) { Atura 'pujar prova 2' }
}
finally { Pop-Location }
$null = Vps 'cd ~/prova-1 && mv S1 SHA256SUMS && chmod 700 xen-* && cd ../prova-2 && mv S2 SHA256SUMS && chmod 700 xen-run && bash prova2-vps.sh posa && bash ~/prova-1/prova1-vps.sh prepara'
Be 'tot a punt al VPS, i la còpia d''avui guardada'
