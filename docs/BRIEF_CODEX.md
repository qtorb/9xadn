# Encargo a Codex — construcción y validación de 9xadn v0.1.0-alpha

**Repositorio:** https://github.com/qtorb/9xadn (privado)  
**Propietario:** Albert Garcia Pujadas  
**Rama propuesta:** v0.1.0-alpha-draft  
**Documentación vigente:** especificación v0.2.

## Mandato

Materializa la base de código de las dos últimas entregas de DeepSeek, que son complementarias. El propietario facilitará ambas entregas si no están disponibles en tu entorno. No reconstruyas el proyecto solo a partir de resúmenes ni afirmes disponer de archivos que no tienes. No publiques los textos completos de la triangulación ni datos privados en el repositorio.

Antes de implementar, lee README.md, AGENTS.md, VISION.md, SPECIFICATION.md, ARCHITECTURE.md, THREAT_MODEL.md, SECURITY.md y TECHNICAL_REVIEW.md. Si hay contradicciones, aplica el alcance restrictivo y documenta la decisión.

La primera versión es un observador local consentido y un observatorio de agregados voluntarios sin red. No implementes mecanismos de propagación, instalación remota, ejecución persistente, exploración lateral, recopilación silenciosa o transmisión automática. La visión estratégica de expansión poblacional no constituye una instrucción técnica de autorreplicación en esta entrega.

## Decisiones

Go, arquitectura hexagonal, contratos versionados, CLI y almacenamiento local, sin dependencias externas innecesarias. Mantener la independencia del dominio respecto a adaptadores. No crear interfaces o paquetes vacíos por cumplir un diagrama.

## Orden de trabajo

1. Verificar el estado de main y crear una rama de desarrollo; preservar documentos y no publicar cambios directos a main.
2. Consolidar las dos entregas de DeepSeek en archivos completos, identificar los deltas y los faltantes, revisar los contenidos y evitar incorporar cualquier código fuera de alcance.
3. Reorganizar según ARCHITECTURE.md sin perder pruebas ni semántica; documentar desviaciones y decisiones.
4. Corregir R01–R15 de TECHNICAL_REVIEW.md en orden de criticidad. Confirmar privacidad en todos los formatos y que los fallos de E2E bloquean CI.
5. Compilar, ejecutar análisis estático y tests unitarios/integración/fuzzing relevantes, incluyendo detección de carreras donde sea soportada. Usar fixtures sintéticos y directorios de prueba autorizados.
6. Medir consumo y funcionamiento reproducible. Registrar condiciones y pruebas fallidas, omitidas o bloqueadas.
7. Actualizar VERIFICATION.md, documentación de uso y decisiones. Adjuntar evidencia al PR.
8. Solicitar revisión del propietario antes de fusionar. T21 se mantiene blocked si no hay tres participantes reales voluntarios. No favorecer una etiqueta de versión sobre resultados verificables.

## Criterios de aceptación

- Domain no importa adaptadores, red, CLI ni persistencia.
- El observador clasifica inventarios seleccionados y permite comparar instantáneas, corregir y excluir entradas.
- La contribución es una copia agregada del contenido aprobado y no se escribe al cancelar.
- El observatorio importa archivos aportados expresamente, distingue operaciones de aportaciones, gestiona conflictos y produce informes con supresión efectiva de datos no publicables.
- No hay conexiones salientes, privilegios elevados, servicios permanentes, ejecución remota ni propagación.
- Build y pruebas obligatorias pasan realmente en CI; errores no se ocultan.
- VERIFICATION.md enumera resultados y evidencias reales; ningún hito funcional se declara verificado sin evidencia.
- Licencia pendiente, no publicar binarios ni hacer público el repositorio sin decisión de Albert.

## Entrega

PR a main con resumen de cambios, archivos, decisiones, resultados de tests, mediciones reproducibles, riesgos residuales, estado de cada R01–R15, datos de plataformas probadas y siguiente paso. No declarar probada la hipótesis estratégica de crecimiento ni una cobertura mundial.
