# 9xADN · un sol quadre per a les dues proves. Desa els quatre secrets xifrats i els comprova.
param([switch]$NomesPinta, [switch]$NomesToken)
$ErrorActionPreference = 'Stop'
. (Join-Path (Split-Path -Parent $MyInvocation.MyCommand.Path) 'comu.ps1')
Add-Type -AssemblyName System.Windows.Forms, System.Drawing
$camps = @(
    @('anthropic', 'Clau d''Anthropic (comença per sk-ant-)', '^sk-ant-\S{20,}$'),
    @('mistral', 'Clau de Mistral', '^\S{20,}$'),
    @('token', 'Token temporal de GitHub (github_pat_…). Si encara no el tens, deixa-ho en blanc', '^github_pat_\w{20,}$'),
    @('frase', 'Frase de la còpia (a Proton Pass: «xen-vps frase copia»)', '^.{12,}$'))
if ($NomesToken) { $camps = @(, @('token', 'Token temporal de GitHub, el nou de 7 dies (github_pat_…)', '^github_pat_\w{20,}$')) }
$f = New-Object Windows.Forms.Form
$f.Text = '9xADN · proves del Xen'; $f.TopMost = $true; $f.StartPosition = 'CenterScreen'; $f.FormBorderStyle = 'FixedDialog'
$f.MaximizeBox = $false; $f.MinimizeBox = $false; $f.Font = New-Object Drawing.Font 'Segoe UI', 10
$f.ClientSize = New-Object Drawing.Size 540, (144 + 64 * $camps.Count)
$y = 14; $caixes = @()
foreach ($c in $camps) {
    $l = New-Object Windows.Forms.Label; $l.Text = $c[1]; $l.AutoSize = $true; $l.Location = New-Object Drawing.Point 16, $y
    $t = New-Object Windows.Forms.TextBox; $t.UseSystemPasswordChar = $true; $t.Width = 508; $t.Location = New-Object Drawing.Point 16, ($y + 24)
    $f.Controls.Add($l); $f.Controls.Add($t); $caixes += $t; $y += 64
}
$nota = New-Object Windows.Forms.Label; $nota.Location = New-Object Drawing.Point 16, ($y + 2); $nota.Size = New-Object Drawing.Size 508, 66
$nota.Text = 'Es guarden xifrats per Windows amb el teu usuari i s''esborren quan s''acaben les proves. Enganxa''ls amb Ctrl+V.'
$veure = New-Object Windows.Forms.CheckBox; $veure.Text = 'Ensenya''ls'; $veure.AutoSize = $true; $veure.Location = New-Object Drawing.Point 16, ($y + 76)
$veure.Add_CheckedChanged({ foreach ($t in $caixes) { $t.UseSystemPasswordChar = -not $veure.Checked } })
$b = New-Object Windows.Forms.Button; $b.Text = 'Fet'; $b.Size = New-Object Drawing.Size 110, 34; $b.Location = New-Object Drawing.Point 414, ($y + 70)
$b.Add_Click({
    for ($i = 0; $i -lt $camps.Count; $i++) {
        $v = $caixes[$i].Text.Trim()
        # En blanc: es queda el que ja s'havia desat; el token pot venir en un segon quadre.
        if ($v -eq '' -and (-not $NomesToken) -and ($camps[$i][0] -eq 'token' -or (Test-Path (Join-Path $Secrets $camps[$i][0])))) { continue }
        if ($v -notmatch $camps[$i][2]) {
            [void][Windows.Forms.MessageBox]::Show($f, "Aquest camp no té la forma esperada:`n$($camps[$i][1])", $f.Text); $caixes[$i].Focus(); return
        }
    }
    $f.DialogResult = 'OK'
})
$f.Controls.AddRange(@($nota, $veure, $b)); $f.AcceptButton = $b
if ($NomesPinta) {
    $f.Show(); $f.Refresh(); $m = New-Object Drawing.Bitmap $f.Width, $f.Height
    $f.DrawToBitmap($m, (New-Object Drawing.Rectangle 0, 0, $f.Width, $f.Height)); $m.Save("$env:TEMP\9xadn-quadre-proves.png"); $f.Close()
    Write-Host "pintat a $env:TEMP\9xadn-quadre-proves.png"; exit 0
}
if ($f.ShowDialog() -ne 'OK') { Atura 'quadre tancat sense omplir; no s''ha desat res' }
New-Item -ItemType Directory -Force $Secrets | Out-Null
for ($i = 0; $i -lt $camps.Count; $i++) { $v = $caixes[$i].Text.Trim(); if ($v) { Desa $camps[$i][0] $v } }
$v = $null
$f.Dispose()
Be 'secrets desats i xifrats'
& (Join-Path $Aqui 'comprova-secrets.ps1')
