# Icones de marca per als paquets macOS i Linux

- Branca: `cursor/icona-marca-macos-linux-cd0b` (des de `main` `78fb49a`, v0.06.3)
- Abast: `assets/macos/AppIcon.icns` i `assets/linux/9xadn.svg` passen del 9x antic (negre i blanc sobre turquesa) a la icona de marca v0.06.3: glif **9x** turquesa `#00A39A` sobre blanc, el mateix traç que `cmd/xen-node/panell/nou/favicon.svg` i `assets/windows/9xadn.ico`. El SVG és vectorial. L’icns porta mides 16, 32, 64, 128, 256, 512 i 1024, incloses les ranures @2x. Aquesta PR no empaqueta `9xADN.app` ni el `.deb`; deixa els fitxers que els paquets de release han de copiar.

| Comprovació | Estat | Com |
|---|---|---|
| SVG Linux vectorial, sense PNG incrustat, traç igual al favicon | passed | `go test ./tools/icns` |
| `AppIcon.icns` amb mides PNG 16–1024 i ranures @2x | passed | `go test ./tools/icns` |
| Render abans/després | passed | icones extretes dels paquets v0.06.3 i dels fitxers nous |
| Empaquetat real d’un `.app` o `.deb` nou | not_run | el repositori encara no genera aquests paquets |
