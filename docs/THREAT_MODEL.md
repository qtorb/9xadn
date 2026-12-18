# 9xadn — Modelo de amenazas v0.2

**Alcance:** prototipo local v0.1.0-alpha y observatorio de aportaciones voluntarias fuera de línea. Documento inicial, no certificación de seguridad.

## Activos

- Inventarios elegidos, observaciones privadas y contribuciones revisadas.
- Integridad de los datos, reglas de clasificación y resultados estadísticos.
- Control del usuario sobre lectura, escritura, exportación, exclusión y eliminación.
- Integridad del repositorio, dependencias, CI y futuros artefactos publicados.

## Límites de confianza

1. Archivo seleccionado por el participante → adaptador de entrada.
2. Adaptador → caso de uso y dominio.
3. Caso de uso → almacenamiento local.
4. Vista de contribución → confirmación explícita → archivo de exportación.
5. Contribución voluntaria → importador del observatorio → informe local.
6. Cambio de código → revisión → CI → artefactos.

No hay canal entre dispositivos ni servicio remoto en el producto de esta versión.

## Amenazas y controles

| Amenaza | Control y prueba |
|---|---|
| Entradas inválidas o excesivas | Límites previos a lectura completa, formatos y enumeraciones estrictos, pruebas de errores y fuzzing. |
| Escritura fuera del ámbito elegido | Validación de identificadores y destinos, límites de filesystem, confirmación de acciones destructivas; pruebas en directorios dedicados. |
| Corrupción o interrupción de escritura | Escrituras seguras, detección de corrupción accidental y recuperación sin perder instantáneas previas. Un checksum no prueba autenticidad. |
| Manipulación del contenido | Tratar datos como declaraciones no verificadas, detectar incoherencias y preservar procedencia; no ejecutar datos como código. |
| Exposición por informes | Minimización, agregados, supresión real de números y etiquetas sensibles en todas las exportaciones publicables; no afirmar anonimato garantizado. |
| Repetición o conflicto de aportaciones | Diferenciar importaciones de aportaciones distintas; rechazar conflictos y explicar límites de deduplicación. |
| Fuga en registros | No guardar rutas privadas, contenidos, secretos ni identificadores personales en logs o Git. |
| Control del usuario insuficiente | Revisión previa y confirmación de exportación, cancelación sin escritura, exclusión y eliminación explícitas. |
| Dependencias o CI comprometidas | Mínimo privilegio en CI, revisión de cambios y dependencias, escaneo de secretos y vulnerabilidades, artefactos trazables. |
| Falsa verificación | Pruebas de integración bloqueantes, evidencia real, ausencia de datos personales en fixtures, prohibición de ocultar fallos. |

## Supuestos y riesgos residuales

Los archivos aportados no acreditan el estado real de un dispositivo. Los conteos de contribuciones no representan dispositivos únicos. El simple hecho de omitir identificadores no implica anonimato. Un host comprometido puede alterar archivos locales. El umbral de publicación no protege por sí solo contra todas las inferencias. Documentar lo no demostrado en VERIFICATION.md.

## Límites de evaluación

Las pruebas de seguridad se realizan solo con fixtures sintéticos y directorios temporales o equipos de prueba autorizados. No explorar redes ni equipos ajenos; no introducir persistencia, replicación de ejecutables, elusión de seguridad, captura de credenciales o transmisión automática. La aspiración de crecimiento poblacional de la visión no justifica ampliar este perímetro.

## Puerta de salida

No solicitar la fusión a main mientras haya fallos críticos de control de archivos, privacidad de contribuciones, CI o pruebas obligatorias. Para ampliar posteriormente el alcance a conectividad se exige autorización explícita, nueva especificación y revisión del modelo de amenazas.
