# Encargo a DeepSeek — 9xadn v0.1-alpha

**Proyecto:** 9xadn (concepto AADN) · 9xadn.com  
**Repositorio:** https://github.com/qtorb/9xadn (privado)  
**Objetivo de esta iteración:** pasar de código propuesto en texto a un repositorio funcional y verificable.

## Contexto

Tu segunda entrega H0–H3 es la base seleccionada. No rehagas el proyecto desde cero y no des por demostradas las afirmaciones que todavía no se han probado. La marca oficial es 9xadn; conserva provisionalmente los prefijos técnicos `aadn` y los contratos v1 para evitar una migración innecesaria.

Lee README.md, AGENTS.md, docs/VISION.md y docs/SPECIFICATION.md. Si no tienes acceso al repositorio privado, pide que se te faciliten esos archivos o utiliza la especificación v0.1 ya entregada en la conversación. No solicites credenciales.

## Mandato

Materializa la segunda entrega H0–H3 en archivos completos, integrados y reproducibles. Trabaja sobre una rama de desarrollo si dispones de acceso autorizado al repositorio. Entrega un pull request, no cambios directos a main. Si no tienes acceso a GitHub o a una consola, devuelve un paquete de repositorio transferible con las rutas y contenidos completos, y explicita qué no has ejecutado.

Mantén el alcance de observación local iniciada por el participante, inventarios explícitos, contribuciones agregadas revisadas y análisis fuera de línea. No agregues propagación, instalación remota, exploración de red o equipo, servicios ocultos, ejecución persistente ni transmisión automática.

## Correcciones prioritarias de la revisión

1. Vincula el periodo de la contribución a la observación a la que corresponde y documenta cualquier discrepancia.
2. Garantiza que los informes reflejan duplicados, rechazos y exclusiones de forma consistente. Diferencia aportaciones de participantes o dispositivos únicos.
3. Revisa el umbral de publicación de cohortes pequeñas tanto en totales como en desgloses; no lo presentes como garantía de anonimato.
4. Aplica límites y validación de formatos a todas las entradas. Asegura que las operaciones de archivos se mantienen en el ámbito elegido por el usuario.
5. Completa la corrección manual de clasificaciones y la exclusión de entradas. Conserva la distinción entre declarado, importado, reconocido, ambiguo y desconocido.
6. Garantiza que la vista previa y la aportación guardada corresponden al mismo contenido confirmado. No guardes si se cancela.
7. No atribuyas autenticidad o inmutabilidad absoluta a un checksum local.
8. Completa las pruebas de aceptación que faltan: cancelación, coherencia de exportación, entradas inválidas, duplicados, conflictos, separación de cohortes pequeñas, informes y errores de escritura.
9. Revisa esquemas y documentación para que coincidan con el código. Mantén la licencia como pendiente de aprobación.

## Entregables

- Repositorio completo y lista de archivos.
- Binarios locales si has podido compilarlos; en otro caso marca not_run.
- Pruebas unitarias e integración y un flujo end-to-end con fixtures sintéticos etiquetados.
- Configuración de CI para compilar y probar Go sin credenciales ni datos de participantes.
- VERIFICATION.md con estados passed, failed, blocked o not_run y evidencias reales de ejecución.
- Datos de rendimiento únicamente si han sido medidos; incluye sistema, versión de Go y condiciones.
- Registro de decisiones, defectos pendientes, limitaciones y próxima tarea.

## Criterio de aceptación

La aplicación permite importar un inventario real aportado expresamente, clasificarlo, guardar una instantánea, compararla, revisar y confirmar una contribución agregada y generar un informe a partir de aportaciones voluntarias. No requiere red ni privilegios elevados.

No sustituyas la prueba de tres dispositivos participantes por fixtures. Separa el estado de compilación de la evidencia de funcionamiento y de la validez de la hipótesis estratégica. Albert aprobará el primer hito funcional tras una revisión independiente.
