# 9xADN · prova 1, part del portàtil: passa els secrets xifrats per l'SSH a l'entrada del guió del VPS.
$ErrorActionPreference = 'Stop'
. (Join-Path (Split-Path -Parent $MyInvocation.MyCommand.Path) 'comu.ps1')
$cos = (@('anthropic', 'mistral', 'frase') | ForEach-Object { [Convert]::ToBase64String($Utf8.GetBytes((Llegeix $_))) }) -join "`n"
$r = Corre $SshExe '-o BatchMode=yes -o ConnectTimeout=20 -o ServerAliveInterval=30 xen "bash ~/prova-1/prova1-vps.sh corre"' ($cos + "`n")
$cos = $null
Write-Host $r.Sortida; Write-Host $r.Errors; Write-Host "FINAL: codi $($r.Codi)"
exit $r.Codi
