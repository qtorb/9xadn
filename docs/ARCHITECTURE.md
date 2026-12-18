# 9xadn — Arquitectura hexagonal v0.2

> **Estado histórico — 18 de diciembre de 2026:** esta etapa de observación local fue sustituida por el posicionamiento de inmunidad colectiva. No es el mandato de implementación vigente. Consulta [VISION.md](VISION.md), [BRIEF_QWEN.md](BRIEF_QWEN.md), [BRIEF_GTM.md](BRIEF_GTM.md) y [BRIEF_CODEX.md](BRIEF_CODEX.md). Se conserva el contenido siguiente para trazabilidad; cualquier reutilización requiere revisión y aprobación del nuevo alcance.

**Estado:** decisión de diseño. Implementación pendiente.  
**Objetivo de software:** v0.1.0-alpha.  
**Lenguaje:** Go; contratos independientes del lenguaje.

## Alcance

Aplicación local que importa inventarios elegidos por el participante, obtiene una clasificación determinista, guarda y compara instantáneas y permite revisar y exportar agregados. El observatorio recibe archivos aportados explícitamente y produce informes locales. No existe red operativa, descubrimiento lateral, autoarranque, instalación remota ni propagación del ejecutable.

## Regla de dependencias

    cmd/ (composición)
       |
       v
    adapters/ (CLI, archivos seleccionados, informes)
       |
       v
    application/ (casos de uso y puertos)
       |
       v
    domain/ (reglas, tipos, invariantes)

Las dependencias de compilación apuntan hacia el interior. Los casos de uso dependen de los contratos de los puertos; las implementaciones concretas se proporcionan en el ensamblaje. No introducir capas circulares ni interfaces que no tengan una responsabilidad identificable.

## Responsabilidades

| Capa | Responsabilidades |
|---|---|
| Domain | Taxonomía, clasificación, identidad declarada, observaciones, comparación y reglas de agregación. Tipos sin I/O. |
| Application | Casos de uso de importar, observar, comparar, contribuir voluntariamente, importar contribuciones y generar informes. Manejo de errores de negocio y autorización de la acción local. |
| Adapters inbound | CLI interactiva, entrada de inventario seleccionado, validación de formato y tamaño antes de entregar datos. |
| Adapters outbound | Almacenamiento local, exportación de archivos confirmados, lectura de aportaciones y renderizado de informes. |
| Composition | Construcción explícita de dependencias en cmd/aadn y cmd/aadn-observatory. |

## Puertos mínimos

Solo introducir puertos cuando separen una dependencia real de los casos de uso:

- Lectura de inventario elegido por el participante.
- Repositorio de instantáneas local.
- Repositorio local de aportaciones.
- Exportación de una contribución previamente revisada y confirmada.
- Generación de informes agregados.
- Reloj e identificadores de registro cuando sean necesarios para pruebas deterministas.

Cada puerto tiene un contrato explícito de entrada, salida, errores, límites y responsabilidad. No crear puertos de ejecución remota, conexión a dispositivos, copia de binarios ni supervisión exterior.

## Invariantes

- Una ausencia de información no se convierte en una ausencia verificada.
- Los permisos declarados no se presentan como observados.
- Las reglas de taxonomía no contienen código ejecutable.
- La contribución exportada coincide exactamente con la aprobada.
- Los datos de origen y las contribuciones no se mezclan en la salida agregada.
- Una aportación no identifica un dispositivo ni una persona.
- El dominio conserva la semántica de la especificación, independientemente de interfaces y lenguaje.

## Migración de la base DeepSeek

Conservar la lógica útil y los tests, moviendo responsabilidades gradualmente según las dependencias reales. No copiar sin revisión ni reescribir todo por estética. Mantener el contrato de CLI y los datos v1 cuando sean compatibles. Registrar la decisión de cada cambio incompatible.

## Verificación arquitectónica

- Pruebas unitarias del dominio sin sistema de archivos ni red.
- Pruebas de los casos de uso con dependencias de prueba en memoria.
- Pruebas de integración de adaptadores en directorios temporales dedicados.
- Prueba de dependencias que rechace importaciones de infraestructura desde domain/ y ciclos no permitidos.
- Prueba end-to-end con fixtures sintéticos etiquetados.
- Revisar los contratos de datos y su privacidad frente a la especificación.
- Las pruebas obligatorias deben fallar si una invariante se rompe.

## ADR

Crear docs/adr/ al primer cambio arquitectónico significativo. Cada ADR incluye contexto, decisión, alternativas, consecuencias, evidencia (si existe) y estado. Go es una decisión provisional del prototipo; una migración se evalúa tras medir este prototipo en un entorno autorizado.

No confundir una arquitectura satisfactoria con la validación del crecimiento poblacional o de la representatividad.
