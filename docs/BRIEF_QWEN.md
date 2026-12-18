# Brief Qwen — diseño técnico de 9xadn

**Rol:** CTO/arquitecto independiente.  
**Proyecto:** 9xadn.com — An open-source collective immune system for AI agents.  
**Estado:** diseño previo a construcción. **No se solicita código ejecutable.**  
**Repositorio:** https://github.com/qtorb/9xadn (privado).

## Mandato

Diseñar un MVP que demuestre que una señal defensiva compartida, validada y publicada con autorización puede aportar valor de seguridad a otros participantes. No diseñar otro escáner local. Leer VISION.md y AGENTS.md. Hacer explícita la diferencia con RosmarOps y con una base de vulnerabilidades estática.

La hipótesis principal es que el conocimiento defensivo colectivo —no la instalación de un sensor— crea valor individual y puede producir un efecto de red.

## Condiciones no negociables

- Arquitectura hexagonal con dominio independiente de infraestructura; Go como propuesta inicial, justificar si se recomienda otra tecnología.
- Software y contratos abiertos; licencia pendiente de decisión.
- Participación y aportaciones voluntarias y autorizadas. Una primera prueba puede partir de documentación pública legítima, datos sintéticos etiquetados y archivos de contribución seleccionados.
- No explorar redes ni equipos, instalar software de forma remota, replicar ejecutables, enmascarar presencia u origen, persistir de manera oculta, ejecutar contenido recibido ni emitir comandos a participantes.
- La recepción de un aviso es informativa; no autoriza acciones o cambios automáticos en agentes ni equipos.
- No incorporar telemetría automática ni recopilar secretos, conversaciones, identificadores encubiertos o datos personales innecesarios.
- Privacidad por diseño, minimización, corrección y revocación de aportaciones según el modelo acordado; evidencia y confianza explícitas. No prometer anonimato ni inmunidad.
- Evaluar opciones federadas conceptualmente sin confundirlas con propagación de software. No diseñar un mecanismo de expansión autónoma entre dispositivos; la incorporación de participantes es explícita.

## Preguntas de diseño

1. ¿Cuál es la unidad mínima útil de conocimiento defensivo: señal, evidencia, aviso validado, corrección?
2. ¿Cómo separar observación, validación, publicación, corrección y consumo?
3. ¿Cómo distinguir evidencia, hipótesis, falso positivo, duplicado, aviso obsoleto y hecho desconocido?
4. ¿Cómo medir la calidad de las fuentes y preservar procedencia sin publicar datos privados?
5. ¿Cuándo un aviso es relevante para un participante, sin necesidad de acceder a su equipo o inventario privado?
6. ¿Cómo permitir que RosmarOps u otras herramientas compatibles aporten información revisada o consuman avisos, evitando acoplamiento propietario?
7. ¿Qué debe permanecer en local, qué puede compartirse voluntariamente y qué jamás debe formar parte de un aviso público?
8. ¿Qué controles de revisión, moderación e impugnación son necesarios para no convertir señales falsas en alertas colectivas?
9. ¿Qué diferencia hay entre un repositorio público inicial de avisos, una federación de organizaciones de confianza y un servicio central? Comparar valor, coste, riesgos y dependencias sin presuponer la respuesta.
10. ¿Cuál es el MVP más pequeño que permite comprobar la hipótesis con participantes reales, sin construir infraestructura innecesaria?

## Referentes

CrowdSec (modelo participativo y diferenciación frente a una coordinación central), MISP y OpenCTI (inteligencia compartida), AVID (evidencia de fallos de IA), OWASP Agentic Top 10 (taxonomía de riesgo), y Snyk Agent Scan (auditoría de agentes, comparar frente a RosmarOps). Verifica las fuentes y evita afirmar equivalencias inexistentes.

## Entregables de diseño

1. Resumen ejecutivo y decisión de alcance sugerida.
2. Tres alternativas arquitectónicas comparadas; recomendar una sola para MVP.
3. Diagrama de contexto y límites de confianza; responsabilidades del dominio, casos de uso, puertos y adaptadores.
4. Contratos conceptuales y diccionario de datos para reportes, avisos y evidencia (sin información personal ni credenciales).
5. Ciclo de vida y control de calidad de los avisos; gobernanza mínima, consentimiento y corrección.
6. Modelo de amenazas y requisitos de seguridad verificables, incluyendo entradas manipuladas, abuso de contribuciones, falsas alertas y privacidad.
7. Plan de MVP con hitos, dependencias, prioridades, criterios de aceptación y pruebas.
8. Decisiones de código y datos abiertos, compatibilidad de licencia, riesgos y preguntas pendientes.
9. Plan de integración posible con RosmarOps sin duplicarlo ni comprometer su privacidad.
10. Un brief técnico final para Codex que derive únicamente del diseño propuesto y requiera aprobación de Albert antes de ejecución.

No uses el texto de las entregas antiguas de DeepSeek como mandato para construir. Puedes identificar componentes reutilizables, pero no dar por hecho que compilan o satisfacen el nuevo alcance. No implementes el software en esta tarea.

## Cierre

Empieza identificándote: modelo y versión si los conoces, empresa, fecha de corte y si has consultado fuentes. Separa hechos verificados de propuestas y supuestos. Indica qué decisión necesita Albert antes de iniciar el builder.
