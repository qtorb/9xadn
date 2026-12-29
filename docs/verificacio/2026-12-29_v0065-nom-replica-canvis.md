# v0.06.5: nom localitzat de Memoria compartida, una fila per dispositiu i text del canvi pendent

- Branca: `v0065-mac-i-errors` (des de `main` `95b7dcf`, v0.06.4)
- Abast:
  1. La plantilla «Memoria compartida» (`multi-llm-context`) crea l'organisme amb el nom en l'idioma triat: EN «Shared memory», CA «Memòria compartida», ES «Memoria compartida». L'identificador continua sent `multi-llm-context`, perquè la rèplica només actualitza organismes amb el mateix identificador. Les altres plantilles ja portaven el nom localitzat.
  2. Ajustes > Réplica: aquest ordinador es desava com a autoritzat en triar la carpeta i sortia a la llista al costat de l'ordinador aparellat (una fila amb el nom i una amb l'identificador). Ara la llista no inclou aquest ordinador i cada identificador hi surt un sol cop. La configuració no canvia.
  3. Un canvi pendent de la rèplica es mostrava com «regla: rh-…». Ara mostra el text de la regla o de la nota (remot, o local si no n'hi ha), amb nodes de text.

| Comprovació | Estat | Com |
|---|---|---|
| Nom localitzat a la primera vegada i a + Nou organisme, en EN/CA/ES, amb id `multi-llm-context` | passed | `TestV0065MemoriaCompartidaNomLocalitzatOnboarding`, `TestV0065MemoriaCompartidaNomLocalitzatNouOrganisme`, `e2e_v0065.py` |
| Altres plantilles amb nom localitzat | passed | `TestV0065AltresPlantillesNomLocalitzat` |
| Una fila per dispositiu, sense aquest ordinador | passed | `TestV0065ReplicaUnaFilaPerDispositiu`, `e2e_v0065.py` |
| Canvi pendent amb el text de la regla | passed | `TestV0065ConflictePortaElTextDeLaRegla`, `e2e_v0065.py` |
| `go test ./...` | passed | local |
| `go test -race ./cmd/xen-node` | passed | local |
| `CGO_ENABLED=0` linux/amd64, linux/arm64, darwin/amd64, darwin/arm64, windows/amd64 | passed | local |
| Playwright `e2e_v0050`, `e2e_v0051`, `e2e_v0052`, `e2e_v0061`, `e2e_v0062`, `e2e_v0064`, `e2e_v0065` | passed | local; a v0051, v0052 i v0061 l'espera `h1:has-text('Memory'/'Memoria')` passa a `h1:text-is(...)`, perquè el nom nou «Shared memory» / «Memoria compartida» també coincidia amb el títol de l'organisme a Inici |
| Playwright `e2e_execucio.py` i `e2e_nou.js` | failed | fallen igual a `main` v0.06.4 en aquest entorn (cerquen la interfície antiga); no és una regressió |
| Ports 18790/18809, 8787/8788/8790 rebutjats, 18787 intacte, GET d'activació només confirma, comprovacions Host/Origin/Sec-Fetch-Site, xifratge de la rèplica | passed | cap canvi en aquests camins al diff |
