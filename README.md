# 9xadn

**Autonomous Agent Discovery Network** es el concepto de investigación que inspira 9xadn: un observatorio del ecosistema de agentes de IA basado en información aportada voluntariamente.

- Dominio del proyecto: **9xadn.com**.
- Estado: experimental · pre-alpha · sin versión ejecutable validada.
- Proyecto independiente de RosmarOps.

## Propósito

Obtener conocimiento longitudinal sobre la diversidad, clasificación y evolución de los agentes de IA mediante inventarios explícitos, observaciones locales comparables y agregación de contribuciones revisadas por sus participantes.

## Primera versión — v0.1.0-alpha (especificación v0.2)

La v0.1 es un prototipo local sin red. Importa inventarios elegidos por el usuario, aplica una taxonomía determinista, conserva instantáneas y permite exportar contribuciones agregadas con confirmación expresa. Un observatorio local agrega las aportaciones que recibe voluntariamente.

No instala software en otros equipos, no explora dispositivos o redes, no se ejecuta en segundo plano y no transmite información automáticamente.

## Arquitectura y seguridad

Arquitectura hexagonal en Go, con dominio independiente de infraestructura, contratos versionados, desarrollo seguro y verificación reproducible. El alcance del ejecutable sigue siendo local, explícito y sin red; la aspiración de crecimiento poblacional de 9xadn no está demostrada por esta entrega.

## Documentación

- [Visión](docs/VISION.md)
- [Especificación técnica v0.2](docs/SPECIFICATION.md)
- [Arquitectura hexagonal](docs/ARCHITECTURE.md)
- [Modelo de amenazas](docs/THREAT_MODEL.md)
- [Política de seguridad](SECURITY.md)
- [Revisión técnica consolidada](docs/TECHNICAL_REVIEW.md)
- [Encargo de construcción a Codex](docs/BRIEF_CODEX.md)
- [Instrucciones para colaboradores y agentes](AGENTS.md)

## Estado de desarrollo

La especificación y la identidad del proyecto están definidas. Las propuestas H0–H3 de DeepSeek y la auditoría de Qwen se han revisado estáticamente. El código todavía no está incorporado ni compilado en este repositorio. La siguiente fase es materializarlo en una rama de desarrollo, adaptarlo a la arquitectura v0.2 y validar los resultados mediante pruebas reproducibles.

No se atribuyen al proyecto capacidades que todavía no se han probado. La licencia definitiva está pendiente de aprobación.
