# 9xADN · comprova la frase contra la del VPS i el token contra els dos repos, sense ensenyar-los.
$ErrorActionPreference = 'Stop'
. (Join-Path (Split-Path -Parent $MyInvocation.MyCommand.Path) 'comu.ps1')
$null = Vps 'bash ~/prova-2/prova2-vps.sh frase' ((Llegeix 'frase') + "`n")
if (-not (Test-Path (Join-Path $Secrets 'token'))) { Write-Host 'FALTA el token temporal de GitHub (la prova 1 no el necessita)'; exit 0 }
[Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12
$cap = @{ Authorization = "Bearer $(Llegeix 'token')"; 'User-Agent' = 'xen-prova'; Accept = 'application/vnd.github+json' }
foreach ($r in 'qtorb/9xadn', 'qtorb/rosmarops-web') {
    foreach ($q in '', '/actions/runs?per_page=1', '/pulls?per_page=1', '/issues?per_page=1', '/commits?per_page=1', '/dependabot/alerts?per_page=1') {
        try { $x = Invoke-WebRequest -UseBasicParsing -Headers $cap -Uri "https://api.github.com/repos/$r$q" }
        catch { Atura "el token no pot llegir $r$q ($([int]$_.Exception.Response.StatusCode))" }
        $c = @($x.Headers['github-authentication-token-expiration'])[0]
    }
    Be "el token llegeix $r"
}
Write-Host "caducitat del token: $c"
# El token es revoca en acabar la prova: ha de ser el temporal de 7 dies, mai el del servei del Xen.
$d = [DateTime]::MaxValue
if ("$c" -match '^(\d{4}-\d\d-\d\d)') { $d = [DateTime]::ParseExact($Matches[1], 'yyyy-MM-dd', [Globalization.CultureInfo]::InvariantCulture) }
if ($d -gt (Get-Date).ToUniversalTime().AddDays(8)) {
    Remove-Item -Force (Join-Path $Secrets 'token')
    Atura 'aquest token no és el temporal de 7 dies: potser és el del Xen. L''he esborrat del portàtil'
}
Be 'el token és el temporal'
