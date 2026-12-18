# Revisión técnica consolidada — DeepSeek, Qwen y ChatGPT

**Estado:** revisión estática, sin binarios ni pruebas verificadas. Base propuesta: segunda y tercera entregas H0–H3 de DeepSeek. Qwen: aprobado con condiciones. La tercera entrega es un delta respecto de la segunda, no un repositorio autocontenido. Integrar ambas, revisar la corrección realmente aplicada y no dar por superada ninguna prueba no ejecutada.

## Prioridades de corrección

| ID | Prioridad | Hallazgo y criterio de cierre |
|---|---|---|
| R01 | Crítica | CI permite un falso verde por tolerancia al fallo en E2E. Eliminar tolerancia y comprobar que el pipeline falla ante un test fallido. |
| R02 | Crítica | El JSON conserva números de celdas que marca como suprimidas. Los valores suprimidos no deben aparecer en ninguna salida destinada a publicación; probar JSON y HTML. Aplicar el criterio a todos los desgloses relevantes y documentar las inferencias residuales. |
| R03 | Alta | El registro de importaciones ignora errores de escritura. Evitar éxito silencioso y documentar reconciliación; importaciones, duplicados, conflictos, rechazos y exclusiones deben tener semántica consistente. |
| R04 | Alta | Los logs pueden conservar rutas y datos no necesarios. Eliminar de logs y reportes la información privada no prevista. Prueba de minimización. |
| R05 | Alta | ExportedAt con precisión de segundos aumenta la exposición; compartir solo el periodo aprobado por el contrato de contribución, a menos que una revisión de alcance autorice otro campo. Mantener la fecha detallada local si es necesaria. Actualizar contratos y fixtures de forma coherente. |
| R06 | Alta | La vista previa entre ejecuciones distintas puede cambiar identificador o momento. La confirmación debe referirse al mismo objeto mostrado y la cancelación no escribe nada. Prueba de integración, sin modos de omisión de confirmación. |
| R07 | Alta | Se declaran tests no incluidos o no ejecutados. Verificar los cuerpos reales, añadir faltantes y registrar evidencia. |
| R08 | Alta | Los lectores de archivos deben limitar entradas antes de leerlas por completo, incluidos snapshots y aportaciones. Aplicar validación coherente de contratos en fronteras. |
| R09 | Media | SortEntries serializa dentro de un comparador. Medir y, si conviene, calcular claves completas una sola vez: incluir versiones y capacidades para mantener determinismo incluso con múltiples instancias. La propuesta de Qwen basada solo en ID y Product es insuficiente. No afirmar incumplimiento de rendimiento sin medir. |
| R10 | Media | E2E infiere IDs mediante el orden de ls. Recuperar IDs explícitos de salida de forma reproducible y probar los resultados esperados de duplicado y conflicto. |
| R11 | Media | Pruebas de permisos pueden ser inválidas con privilegios elevados. Ejecutar como usuario sin privilegios; registrar omisiones justificadas. |
| R12 | Media | Diferenciar errores de datos corruptos/incompatibles de errores de I/O y guiar al usuario. |
| R13 | Media | Asegurar la reproducibilidad de la ordenación y de los conteos de agregación mediante pruebas de diferentes órdenes de entrada. |
| R14 | Media | Medir tamaño, RAM y tiempo sobre un fixture sintético de 1.000 entradas. No publicar estimaciones como garantías. |
| R15 | Alta | La transición a arquitectura hexagonal debe preservar contratos, privacidad, invariantes y funcionalidad, con tests de dependencias y adaptadores. |

## Verificación y límites

- H0–H3: código propuesto; no considerarlos cerrados hasta compilar y verificar.
- H4/T21: tres equipos participantes reales con inventarios elegidos voluntariamente; continúa blocked si no están disponibles. No sustituir por fixtures.
- La validación no demuestra observación automática universal, autoreplicabilidad ni representatividad mundial.
- La licencia está pendiente de aprobación de Albert; no publicar.
- No se solicita otra reescritura completa a los LLM. Codex integra y corrige, verifica y presenta el PR.
