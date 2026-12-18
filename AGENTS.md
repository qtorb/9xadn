# AGENTS.md — 9xadn

## Autoridad y objetivo

Albert Garcia Pujadas dirige el producto y aprueba cambios de alcance, prioridades, privacidad, lanzamiento y licencia. La fuente de verdad técnica reside en el repositorio. Consulta primero README.md, docs/VISION.md y docs/SPECIFICATION.md. Si detectas contradicciones, registra la decisión pendiente y no amplíes el alcance unilateralmente.

## Alcance obligatorio

La implementación v0.1 es un observador local de inventarios elegidos expresamente por el participante, con clasificación determinista, instantáneas, exportación voluntaria revisada y agregación fuera de línea.

- No escanear dispositivos, procesos, redes o archivos ajenos a la entrada seleccionada.
- No introducir propagación entre equipos, instalaciones remotas, autoarranque, servicios ocultos, técnicas de elusión ni ejecución remota.
- No incorporar conexiones a red, telemetría silenciosa ni transmisiones automáticas.
- Nunca solicitar, recoger o incluir secretos, credenciales, conversaciones o contenidos personales.
- No ejecutar archivos de inventario, contribución o taxonomía como código.
- Mantener la revisión y confirmación de las aportaciones; no crear flags o modos que las eludan.
- No reutilizar código externo de RosmarOps hasta comprobar permiso y compatibilidad de licencia.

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
