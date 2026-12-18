# ADR 001 · Integración del prototipo local

Propuesta para revisión de Albert. La especificación v0.2 prevalece ante diferencias con el borrador.

## Procedencia y límites

El consolidado recibido (SHA-256 `d8f4d20870110cf1e226a9c12b2121fd55ff6230da7df489b96bbf2ecf6ad3f0`) incluye ambos comandos, paquetes y pruebas hasta aggregate. Termina en la plantilla HTML, dentro de ContributionsActive. Los dos adjuntos posteriores repiten fragmentos de report y snapshot. No se dispone de las dos entregas históricas separadas para atribuir cada delta. Se aprovecharon los bloques completos, incluida la comparación multiconjunto, el sellado, el mes de observación y los tests. Se completó la plantilla y se crearon reglas nominales, esquemas, fixtures, E2E y guías con la especificación. No se incorporó código de RosmarOps.

## Dependencias

Los paquetes originales mezclaban lectura, reglas y persistencia. Se conservaron los tipos y algoritmos en domain, con validación JSON pura. Application coordina clasificación, corrección, aprobación y observatorio mediante funciones y un repositorio. Los adaptadores leen, persisten y renderizan. cmd compone y aloja también el análisis de argumentos para evitar otra interfaz sin uso. Se mantiene Go y la biblioteca estándar. El control de dependencias de CI permite net/url y net/netip transitivos para html/template, que procesan texto sin abrir sockets.

## Contrato y revisión

Se conserva v1 según la especificación, sin compatibilidad con propuestas sin publicar que incluyeran exported_at o --yes para contribuir. Recrear desde el original y volver a revisar. No editar copias aprobadas. El mes procede de captured_at UTC. El entorno omitido en la CLI se materializa como unknown. Se admiten listas vacías expresas. Cada categoría aparece una sola vez, ordenada, con suma máxima 1.000. Los esquemas describen estructura. Go comprueba además totales, orden, integridad, límites, Unicode y claves repetidas. La vista aprobada y la escritura usan la misma serialización. El ID aleatorio identifica un archivo. Reexportar puede contar otra vez.

## Persistencia y recuperación

El registro separado podía perder operaciones y guardar rutas. Se eligió una transacción de archivo por lote con aportaciones, exclusiones y contadores en contributions/state.json. No se almacenan rutas ni motivos libres. Un conflicto cuenta entre rechazos. Duplicados y conflictos nunca sustituyen la primera versión aceptada. El estado se reescribe completo bajo bloqueo exclusivo, con temporal sincronizado y renombrado. Coste lineal, límite 16 MiB. Si se alcanza, conservar el almacén y detener la importación. No combinar informes para evitar deduplicación incorrecta.

Usar directorios privados sin escritores ajenos. Ante interrupción, comprobar que ningún operador escribe, respaldar el directorio, validar con report y retirar solo un directorio state.json.lock vacío y obsoleto. Si hay corrupción, restaurar la última copia íntegra y reconciliar los lotes posteriores con los originales consentidos. Reimportar sin historial altera contadores. El checksum de instantáneas no acredita autenticidad. No se garantiza durabilidad ante pérdida de energía, cambios concurrentes maliciosos de rutas ni compatibilidad con sistemas sin enlaces duros. Límites de lectura de inventario y reglas 1 MiB, instantánea 8 MiB y aportación 64 KiB.

## Publicación

Se filtra antes de serializar o renderizar. Se omiten etiquetas y cifras con menos de diez aportaciones activas distintas por celda. Solo los recuentos positivos respaldan categorías. Si hay una categoría reservada, se reservan también totales de observaciones, porcentajes y observaciones mensuales. Los totales administrativos siguen visibles. El umbral no impide inferencias por diferencias entre informes, complementos de cobertura, conocimiento externo o múltiples envíos. No publicar automáticamente. La revisión de privacidad y la licencia corresponden al propietario.
