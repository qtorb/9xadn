# Verificació · B2 (primera part) · Índex de testimonis

23/12/2026 · branca `claude/b2-molts-comptes` · Linux, Go 1.26.12. Tots els comptes de les proves són sintètics (`example.org`).

| Estat | Ordre o prova | Evidència |
|---|---|---|
| passed | `gofmt -l identitat adapter cmd`, `go vet ./...` | Nets |
| passed | `go test -race -count=1 . ./identitat/... ./adapter/comptes/... ./cmd/xen-id` | Tots `ok` |
| passed | Amb 200 comptes, tres sessions es troben amb 3 consultes a l'índex, sense llegir cap llista ni cap compte per adreça | `Test200Comptes` |
| passed | Amb 200 comptes, dues altes llegeixen 2 comptes i cap llista | `Test200Comptes` |
| passed | A SQLite, la consulta fa servir la clau de l'índex i no recorre cap taula | `TestIndexAmb200Comptes` (`EXPLAIN QUERY PLAN`) |
| passed | Tots els tipus de testimoni es troben; un que surt del compte surt de l'índex al mateix pas | `TestIndexTestimonis` |
| passed | Un `Desa` refusat per versió no canvia l'índex | `TestIndexTestimonis` |
| passed | Un hash que ja té un altre compte: `Desa` falla, el compte no es desa i la sessió continua apuntant al seu compte | `TestIndexTestimonis` |
| passed | Base sense índex, o amb files falses: en obrir-la queda bé | `TestIndexTestimonis` |
| passed | Una sessió no val com a enllaç de restabliment ni com a repte; un enllaç de restabliment no val com a sessió ni per aturar una recuperació | `TestTestimoniDUnaAltraMena` |
| passed | L'alta refusa una adreça que ja té compte, escrita de qualsevol manera | `TestAlta` |
| passed | Mutacions: 10 regles trencades una a una | Totes fan fallar alguna prova. Una va sobreviure al primer intent (esborrar l'índex vell en reobrir) i la prova s'ha reforçat |
| not_run | Temps de `GET /api/estat` amb entrades en curs, abans i després | És de la BUILDER213, a la PR següent |
| not_run | La base de dades real del VPS | No hi tinc accés ni l'he de tenir. L'obertura d'una base sense índex està provada amb una de sintètica |
