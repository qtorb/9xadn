# AGENTS.md — 9xadn

## Autoridad y objetivo

Albert Garcia Pujadas dirige el producto y aprueba cambios de alcance, prioridades, privacidad, lanzamiento y licencia. La fuente de verdad técnica reside en el repositorio. Consulta primero README.md, docs/VISION.md, docs/SPECIFICATION.md, docs/ARCHITECTURE.md, docs/THREAT_MODEL.md y SECURITY.md. Para la incorporación de código, consulta también docs/TECHNICAL_REVIEW.md y docs/BRIEF_CODEX.md. Si detectas contradicciones, registra la decisión pendiente y no amplíes el alcance unilateralmente.

## Alcance obligatorio

La implementación v0.1.0-alpha (especificación v0.2) es un observador local de inventarios elegidos expresamente por el participante, con clasificación determinista, instantáneas, exportación voluntaria revisada y agregación fuera de línea.

- No escanear dispositivos, procesos, redes o archivos ajenos a la entrada seleccionada.
- No introducir propagación entre equipos, instalaciones remotas, autoarranque, servicios ocultos, técnicas de elusión ni ejecución remota.
- No incorporar conexiones a red, telemetría silenciosa ni transmisiones automáticas.
- Nunca solicitar, recoger o incluir secretos, credenciales, conversaciones o contenidos personales.
- No ejecutar archivos de inventario, contribución o taxonomía como código.
- Mantener la revisión y confirmación de las aportaciones; no crear flags o modos que las eludan.
- No reutilizar código externo de RosmarOps hasta comprobar permiso y compatibilidad de licencia.

## Requisitos arquitectónicos y de seguridad

- Adoptar arquitectura hexagonal: el dominio no importa infraestructura, adaptadores, CLI, sistema de archivos ni red. Los casos de uso dependen de interfaces pequeñas cuando son necesarias; los adaptadores implementan los puertos. El ensamblaje reside en cmd/.
- Mantener la clasificación, comparación y agregación como lógica determinista comprobable. No construir marcos genéricos innecesarios.
- Aplicar validación estricta, límites de entrada y mínimo privilegio; tratar las entradas como datos no confiables.
- La CI debe fallar ante cualquier fallo obligatorio; prohibido ocultar errores con `|| true`, resultados ficticios o excepciones no justificadas. Registrar las omisiones.
- Proteger el repositorio y las credenciales de CI; no utilizar datos privados como fixtures. Revisar dependencias y analizar secretos y vulnerabilidades antes de publicación.
- Cada decisión de arquitectura significativa debe quedar en un ADR, con contexto, alternativas y consecuencias.
- La hipótesis de autoreplicabilidad permanece estratégica y fuera del alcance de implementación de esta versión. No convertirla en tareas de propagación, exploración lateral o instalación sin autorización.

## Flujo de construcción

1. Crear ramas de trabajo pequeñas y utilizar pull requests para cambios de implementación.
2. Mantener el contrato de datos versionado. Documentar cambios incompatibles.
3. Probar primero con fixtures sintéticos etiquetados; las aportaciones reales requieren participantes voluntarios.
4. Ejecutar compilación, análisis estático, pruebas unitarias e integración en un entorno autorizado y aislado.
5. Registrar cada prueba como passed, failed, blocked o not_run, con evidencia y condiciones.
6. No presentar estimaciones de memoria, rendimiento o tamaño como mediciones.
7. No incorporar datos reales de participantes al historial de Git ni a logs.
8. No realizar acciones irreversibles o publicaciones sin la autorización del propietario.

## Prioridad de ingeniería

Materializar el código H0–H3 propuesto y revisarlo frente a la especificación. No considerar completo un hito hasta que sus criterios se hayan verificado. Mantener Go y un conjunto de dependencias mínimo salvo justificación registrada.

## Entregables de cada iteración

- Cambios y motivos.
- Evidencia reproducible de pruebas.
- Defectos, limitaciones y decisiones no explícitas.
- Estado de los hitos y próximos pasos.
- Instrucciones de construcción y operación actualizadas.

La expansión global y la representatividad de la población no se consideran demostradas por la ejecución de la v0.1.
