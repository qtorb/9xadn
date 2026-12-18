# Xen Lab · ADR 02

Experimento independiente autorizado para medir iniciativa sin intervención. Rama sobre el MVP de #2. Sólo Go y datos sintéticos. Sin servicio persistente, conectores, usuarios, IA generativa, dinero o acciones externas. Se elige un reloj virtual acotado y selección de utilidad de un paso para aislar el efecto de adaptar preferencias. No implementa un planificador GOAP.

## Reproducción

Desde la raíz, con Go actualizado y prefijos nuevos en una carpeta propia:

```sh
go run ./cmd/xen -days 180 -out mitad
go run ./cmd/xen -resume mitad.json -out any
go run ./cmd/xen -out continu
cmp any.json continu.json
go test -v ./cmd/xen
```

Abre any.html y pulsa Reprodueix. El selector permite avanzar por turnos, días o semanas y comparar ambos brazos. Conserva el JSON para reanudar. Sólo se aceptan registros canónicos v1 completos de hasta 365 días y 10 MB. Usa la misma semilla (-seed 1 por defecto). La reanudación reconstruye toda la memoria y compara cada byte antes de continuar. No acredita autoría. El historial y el visor son locales, sin cifrar. No contienen datos personales.

## Reglas v1

Ocho decisiones por día, 100 créditos sin acumulación. En cada turno, lab/year.go calcula costes y utilidades según nueve rasgos y seis impulsos. Los impulsos modelan curiosidad, novedad, sociabilidad, consolidación, resolución y descanso. Las diez opciones son explorar o investigar en cada uno de tres territorios, encuentro simulado, archivar, abandonar una pista de menor interés o descansar. El descanso siempre es viable. −1 indica acción bloqueada. El orden de desempate usa una permutación PCG por semilla y turno. Cada registro incluye estado anterior, costes, puntuaciones y resultado.

El hábitat rota cada 60 días entre rendimientos de 85, 50 y 20 por ciento. El resultado depende del umbral local y de un sorteo común por turno. El Xen acerca su interés a 100 tras un acierto o a 0 tras un fallo, con paso entero determinado por plasticidad. El control mantiene los tres intereses en 50. Ambos conservan impulsos dinámicos. Confirmed cuenta pistas procesadas mediante la acción de investigar, sin verificación científica. Archived cuenta pistas procesadas que también se consolidaron.

## Interpretación

Las temporadas favorecen aprender qué territorio es productivo. La regla de abandono también usa el interés y afecta a la métrica final. Analizar por separado hallazgos, procesamiento y coste. Las semillas varían azar y desempates dentro de un único modelo. No prueban utilidad humana, conciencia, evolución poblacional ni rendimiento en fuentes reales.
