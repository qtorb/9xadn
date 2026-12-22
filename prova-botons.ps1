# Prova automàtica dels quadres d'app/intern/e21b.ps1 amb dades inventades. No es connecta enlloc.
$ErrorActionPreference = 'Stop'
$aqui = Split-Path -Parent $MyInvocation.MyCommand.Path
$src = [IO.File]::ReadAllText((Join-Path $aqui 'app\intern\e21b.ps1'))
$src = $src.Substring(0, $src.IndexOf('switch ($Pas) {'))
$prova = @'
function Ensenya($f) {
    $script:Pasos = 0
    $caixes = @($f.Controls | Where-Object { $_ -is [Windows.Forms.TextBox] })
    $botons = @($f.Controls | Where-Object { $_ -is [Windows.Forms.Button] })
    $marca = @($f.Controls | Where-Object { $_ -is [Windows.Forms.CheckBox] })[0]
    $err = @($f.Controls | Where-Object { $_ -is [Windows.Forms.Label] })[-1]
    $seg = @($botons | Where-Object { $_.Text -eq 'Continua' })[0]
    $t = New-Object Windows.Forms.Timer
    $t.Interval = 400
    $estat = @{ n = 0 }
    $t.Add_Tick({
            $estat.n++
            if ($caixes.Count -eq 3) {
                switch ($estat.n) {
                    1 { $caixes[0].Text = 'dolent'; $seg.PerformClick(); Write-Host "1 correu dolent: $($err.Text)" }
                    2 { $caixes[0].Text = ' prova@prova.test '; $caixes[1].Text = 'curta'; $seg.PerformClick(); Write-Host "2 curta: $($err.Text)" }
                    3 { $caixes[1].Text = 'contrasenya-llarga'; $caixes[2].Text = 'una-altra'; $seg.PerformClick(); Write-Host "3 diferents: $($err.Text)" }
                    4 {
                        [Windows.Forms.Clipboard]::SetText('Prova Teuladà ñ $x 88'); $caixes[1].Clear(); $caixes[2].Clear(); $caixes[1].Paste(); $caixes[2].Paste()
                        $marca.Checked = $true; Write-Host "4 ensenya: $(-not $caixes[1].UseSystemPasswordChar)"; $marca.Checked = $false; $seg.PerformClick()
                    }
                    6 { Write-Host 'MAL no es tanca'; $f.Dispose() }
                }
            }
            else {
                switch ($estat.n) {
                    1 { Write-Host "1 continua apagat: $(-not $seg.Enabled)"; $f.Close(); Write-Host "2 no es tanca sense marcar: $($f.Visible)" }
                    2 { foreach ($b in $botons) { if ($b.Text -eq 'Copia') { $b.PerformClick(); Write-Host "3 copia: $([Windows.Forms.Clipboard]::GetText().Length) caràcters, botó «$($b.Text)»" } } }
                    3 { $marca.Checked = $true; Write-Host "4 continua encès: $($seg.Enabled)"; $seg.PerformClick() }
                    5 { Write-Host 'MAL no es tanca'; $f.Dispose() }
                }
            }
        }.GetNewClosure())
    $t.Start(); $r = $f.ShowDialog(); $t.Stop(); Write-Host "tancat amb $r"
    return $r
}
$d = QuadreCompte '' ''
Write-Host "retorna $($d.Count) valors, correu «$($d[0])», contrasenya igual: $($d[1] -ceq 'Prova Teuladà ñ $x 88')"
QuadreClau ('AGE-SECRET-KEY-1' + ('Q' * 58))
$b = New-Object Drawing.Bitmap(50, 50); $m = New-Object IO.MemoryStream; $b.Save($m, [Drawing.Imaging.ImageFormat]::Png)
QuadreCodis ('A' * 32) @(1..10 | ForEach-Object { 'AAAA-BBBB-CCCC-DDDD' }) ([Convert]::ToBase64String($m.ToArray()))
[Windows.Forms.Clipboard]::Clear()
Write-Host 'PROVA ACABADA'
'@
$fitxer = Join-Path $aqui 'app\intern\prova-botons.tmp.ps1'
[IO.File]::WriteAllText($fitxer, $src + $prova, (New-Object Text.UTF8Encoding $true))
& powershell -NoProfile -ExecutionPolicy Bypass -File $fitxer -Pas tot
