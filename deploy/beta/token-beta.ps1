# 9xADN - demana el token de GitHub de la beta en una finestra i el desa al
# servidor com a credencial xifrada de systemd (runbook docs/ops/05_beta.md).
# El token no es desa a l'ordinador, no surt a cap argument ni a l'historial.
#
#   powershell -ExecutionPolicy Bypass -File token-beta.ps1 -Servidor xen
param([Parameter(Mandatory = $true)][ValidatePattern('^[A-Za-z0-9._-]+$')][string]$Servidor)
$ErrorActionPreference = 'Stop'
$c = Get-Credential -UserName 'token-beta' -Message 'Enganxa a la contrasenya el token NOU de GitHub, de nomes repos publics. Mai el del Xen #1.'
if ($null -eq $c) { Write-Host 'Cancel.lat: no s''ha desat res.'; exit 1 }
$t = $c.GetNetworkCredential().Password.Trim()
if ($t -notmatch '^github_pat_[A-Za-z0-9_]{20,}$') {
    Write-Host 'Aixo no te la forma d''un token fine-grained (github_pat_...). No s''ha desat res.'
    exit 1
}
# tr treu el final de linia que hi afegeix PowerShell.
$t | ssh $Servidor "tr -d '\r\n' | sudo systemd-creds encrypt --name=github-token - /etc/credstore.encrypted/xen-beta-github"
$codi = $LASTEXITCODE
Remove-Variable t, c
if ($codi -ne 0) { Write-Host 'NO s''ha desat: el servidor ha respost amb un error.'; exit 1 }
Write-Host 'Desat al servidor, xifrat.'
