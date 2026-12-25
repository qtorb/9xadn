# B8: anotar i avisar una obertura · 23/12/2026

Dades sintètiques.

| Comprovació | Estat |
|---|---|
| `show`, `vista` i `fitxer` amb el `xen-obre`, el `xen-id` i el `xen-run` de veritat: cada un deixa una obertura i un correu (`TestXenObre`) | passed |
| Sense nom, cognom, motiu o frase bons, sense compte, sense organisme o fora de la plaça: no s'obre, ni s'anota, ni s'avisa | passed |
| Si la cua no accepta el correu, no s'obre res i l'app no en diu res (`TestXenObre`, `TestOberturaSenseCorreu`) | passed |
| El nom i la frase no surten a cap línia d'ordre ni al registre encadenat, i la cadena es verifica | passed |
| «Entesos» no marca una obertura que ha arribat després (`TestOberturesVistes`) | passed |
| `xen-ordres` refusa les places (`TestNomesXen1`) | passed |
| `systemd-run`, credencials i `setpriv` reals en una màquina virtual | not_run |
| Un correu real que falla i es torna a enviar | not_run (la cua ja en té les seves proves) |
| Pantalles | not_run (pendents que l'Albert les vegi) |
