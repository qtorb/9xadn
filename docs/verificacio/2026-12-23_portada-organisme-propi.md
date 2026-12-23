# Verificació · Primera pantalla de 9xadn.com (MARCA53)

23/12/2026 · Claude. Es basa en la branca de la PR 191. Cap canvi al motor ni als serveis.

| Prova | Estat |
|---|---|
| `generar.py` sobre la PR 191, sense canvis: reprodueix `site/` byte a byte | passed |
| Chromium a 320, 390 i 1280 px, en ca, es i en: sense desplaçament horitzontal. A 390 px, en fosc, només es | passed |
| El botó obre `/beta/` en l'idioma de la pàgina (ca, es, en) | passed |
| A 390 × 844 i 1280 × 800 el botó es veu sense desplaçar-se; a 320 × 640 no | passed (320: no) |
| Telèfon real i lector de pantalla | not_run |
