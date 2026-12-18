# Brief GTM — Estrategia de mercado y lanzamiento de 9xadn

**Rol:** CMO / responsable de Go-To-Market independiente.  
**Marca:** 9xadn · 9xadn.com.  
**Posicionamiento provisional:** **An open-source collective immune system for AI agents.**  
**Estado:** hipótesis de producto en validación, sin MVP funcional demostrado.  
**Propietario:** Albert Garcia Pujadas.  
**Entregable:** recomendación estratégica accionable, en castellano, no un plan genérico ni una campaña de producto inexistente.

## 0. Encargo

Evalúa si 9xadn tiene un espacio competitivo propio, una propuesta de valor individual suficientemente fuerte y una estrategia viable de adopción open source. No valides acríticamente el proyecto. El objetivo es determinar si merece existir como iniciativa independiente de RosmarOps, para quién y con qué mecanismo de adopción voluntaria.

Conserva la ambición del concepto de inmunidad colectiva, pero no propongas instalación no autorizada, propagación de software, monitorización encubierta, adquisición de datos sin consentimiento o atribuciones engañosas de protección. El crecimiento procede de la utilidad, la participación explícita y la interoperabilidad.

Antes de responder identifícate: versión exacta del modelo si la conoces, empresa, fecha de corte de conocimiento y si has consultado fuentes actuales; no inventes esos datos.

## 1. Contexto de producto

RosmarOps es una herramienta independiente de auditoría de configuraciones de agentes, centrada en el control local y la privacidad. El conocimiento técnico existente puede ser útil, pero 9xadn no debe obligar al usuario a instalar otro auditor para obtener beneficios equivalentes.

9xadn persigue una memoria defensiva colectiva: una observación validada que pueda ayudar preventivamente a otros participantes. La metáfora de inmunidad colectiva describe el objetivo, no una garantía de inmunidad ni una capacidad ya implementada.

Open source es un principio estratégico: código revisable, protocolos y taxonomía abiertos y gobernanza transparente. Datos privados de participantes no son abiertos. La licencia concreta está por decidir. Evitar confundir una edición comunitaria de software con acceso abierto a todas las capas del servicio o a los datos.

En esta etapa, Qwen diseña el MVP y Codex construye tras aprobación del alcance. Tu papel es aportar evidencia de demanda, alternativas de posicionamiento y métricas que orienten ese diseño antes de gastar esfuerzo en funciones.

## 2. Investigación de tendencias

Realiza una revisión actual, con fechas y enlaces a fuentes verificables. Prioriza señales que puedan afectar a demanda, distribución y barreras de entrada:

- Adopción de agentes de programación, orquestadores y herramientas agentivas.
- Aumento de superficie de exposición por permisos, herramientas, MCP y dependencias de terceros.
- Evolución de estándares y marcos de seguridad de agentes de IA.
- Transición de auditoría estática a seguridad continua y gestionada.
- Inteligencia de amenazas participativa, comunidades open source y mecanismos de confianza.
- Consolidación competitiva, soluciones integradas y dependencia de plataformas.

Distingue evidencia de opinión, datos primarios de estimaciones comerciales y tendencia observada de hipótesis. No inventes tamaño de mercado, ritmo de crecimiento, clientes, ingresos o cifras de adopción. Marca los vacíos de información.

## 3. Contexto competitivo — mapa inicial a verificar

Puntos de partida, no lista exhaustiva:

| Referente | Pregunta a investigar |
|---|---|
| CrowdSec — https://github.com/crowdsecurity/crowdsec | ¿Qué mecanismo de contribución e incentivo hace posible protección participativa? ¿Qué es abierto y qué depende de coordinación central? |
| MISP — https://www.misp-project.org/ | ¿Cómo gestionan el intercambio de inteligencia y comunidades de confianza? |
| OpenCTI — https://github.com/OpenCTI-Platform/opencti | ¿Cómo se estructura conocimiento compartido y qué limita su utilidad para equipos pequeños? |
| AVID — https://avidml.org/ | ¿Hasta qué punto una base de fallos de IA ya cubre la memoria colectiva? |
| OWASP Agentic Top 10 — https://genai.owasp.org/top-10-for-agentic-applications-2026/ | ¿Qué taxonomía de riesgos puede dar lenguaje común, sin confundir un marco con un producto? |
| Snyk Agent Scan — https://github.com/snyk/agent-scan | ¿Qué problema de auditoría local cubre y dónde compite directamente con RosmarOps? |
| CyberAgents Exchange — https://www.tenable.com/press-releases/tenable-launches-industrys-first-open-source-ai-agent-exchange | ¿Qué relación hay entre compartir componentes defensivos y compartir observaciones de riesgo? |
| RosmarOps — https://rosmarops.com/ | ¿Qué funcionalidades y promesas actuales se solapan con 9xadn? |

Busca competidores adicionales específicos de seguridad agentiva, inteligencia colectiva, feeds de vulnerabilidades y gobernanza. Para cada uno documenta usuario, problema, propuesta, caso de uso, modelo open source/licencia si verificable, canal de adopción, gobernanza de datos, huella de integración, pricing público si existe y evidencia de tracción. Diferencia cliente de socio, complemento de competidor y antecedente conceptual de alternativa funcional. No afirmar que no hay competencia sin evidencia.

## 4. Segmentos y trabajos que necesitan resolver

Investiga y prioriza, no asumas:

- Constructores individuales que usan múltiples agentes.
- Equipos de ingeniería y responsables de plataformas agentivas.
- Responsables de seguridad y equipos DevSecOps.
- Desarrolladores de herramientas de auditoría, orquestadores o conectores.
- Investigadores y comunidades de seguridad de IA.

Para cada segmento: usuario, comprador o decisor, problema urgente, solución actual, momento de activación, evidencia de necesidad, confianza, fricción de incorporación, sensibilidad de datos y disposición a contribuir. Distingue quien consume avisos de quien genera evidencia. Selecciona un ICP inicial y un segmento descartado, con motivos.

## 5. Propuesta de valor y arranque en frío

Responde de forma especialmente concreta:

1. ¿Qué obtiene un usuario en el primer día, antes de que exista una comunidad grande?
2. ¿Qué puede obtener de 9xadn que no consigue con RosmarOps, Snyk Agent Scan, AVID o una lista de avisos públicos?
3. ¿Qué aportación legítima, mínima y voluntaria tendría sentido a cambio de recibir valor? ¿Por qué participaría de nuevo?
4. ¿Cómo se demuestra que un aviso es relevante y útil, sin pedir acceso a datos privados ni actuar sobre el dispositivo?
5. ¿Qué haría que un mantenedor de herramienta, orquestador o comunidad quisiera integrar el protocolo?
6. ¿Se justifica una aplicación propia o sería mejor una infraestructura consumida a través de herramientas compatibles?

Diseña dos propuestas de valor alternativas y elige una. Incluye la promesa, razón para creer, evidencia que falta y lo que no debe prometerse. Si no encuentras valor diferencial, recomiéndalo explícitamente.

## 6. Marca y posicionamiento

Mantén 9xadn y el dominio 9xadn.com como decisiones tomadas. El descriptor en inglés es provisional y puede evaluarse. Analiza:

- Comprensión y credibilidad de “collective immune system for AI agents”.
- Diferencia entre categoría, nombre, eslogan y beneficio concreto.
- Narrativa para público técnico y para responsables no técnicos.
- Riesgo de que “immune system” sugiera protección garantizada, antivirus autónomo o control de equipos; proponer formulaciones precisas.
- Identidad independiente y relación no confusa con RosmarOps.
- Tres variantes de titular de homepage (inglés y castellano) y subtítulo explicativo; CTA realista para etapa pre-MVP.
- Mensaje de confianza sobre open source, evidencia, contribuciones voluntarias y control de datos.

No crear una identidad basada en invisibilidad, difusión encubierta, miedo, afiliaciones no verificadas ni claims falsos de inmunidad.

## 7. Estrategia de distribución y comunidad

Diseña un mecanismo de adopción voluntaria que no dependa únicamente de anuncios o de captar usuario a usuario. Explora comunidades técnicas, integraciones autorizadas, mantenedores, estándares, contenido verificable y colaboración con fuentes existentes. No confundas adopción de un protocolo con instalación de un binario y no involucres mecanismos de propagación automática.

Propón:
- Entrada inicial y la razón para compartir el proyecto.
- Primeros tipos de aliados y por qué les aporta valor; no afirmes que ya son socios.
- Incentivos recíprocos que no exijan exponer datos privados.
- Gobernanza y protección frente a señales falsas. Distinguir acceso público a avisos validados de contribuciones privadas.
- Modelos de sostenibilidad posibles (patrocinio, servicios, soporte, ofertas empresariales) sin asumir monetización desde el primer día ni hacer previsiones sin base.
- Licencias alternativas con implicaciones generales verificadas y cuestiones que requieren revisión jurídica: código, protocolo y datos son decisiones distintas.

## 8. Plan de validación de demanda — 30 / 60 / 90 días

Antes de priorizar el builder, define experimentos que validen la necesidad, la confianza y la conversación de valor. No inventes resultados.

| Horizonte | Qué validar |
|---|---|
| 30 días | Entrevistas, comparación de alternativas, test de mensajes, consentimiento y valor del primer aviso. |
| 60 días | Participantes piloto voluntarios, relevancia de avisos, contribución recurrente y verificación de evidencia. |
| 90 días | Retención, utilidad de la inteligencia, integraciones aceptadas y señal de efecto de red; decisión de continuar, pivotar o detener. |

Proponer métricas con denominadores y criterios de éxito/fracaso: entrevistas cualificadas, interés explícito en piloto, avisos útiles y confirmados, recurrencia, contribuciones voluntarias, correcciones/falsos positivos y tiempo hasta valor. Diferenciar estimación, meta y resultado. No medir el éxito únicamente por estrellas de GitHub, visitas o contribuciones brutas.

Incluye responsables, costes orientativos, dependencias y acciones concretas por semana. Si recomiendas una lista de posibles organizaciones o comunidades, aporta fuentes, priorización y justificación; no uses tácticas de contacto no consentido ni prometas acuerdos existentes.

## 9. Entregable obligatorio

1. Conclusión de una página: oportunidad, riesgo principal y recomendación (go / pivot / no-go).
2. Tendencias con fuentes y fechas.
3. Matriz competitiva y complementariedad con RosmarOps.
4. Segmento de entrada y trabajo a resolver.
5. Propuesta de valor y arranque en frío.
6. Posicionamiento y mensajes de marca.
7. Modelo de adopción open source, comunidad y sostenibilidad.
8. Plan de experimentos 30/60/90 con umbrales de decisión.
9. Qué condiciona el diseño de Qwen y qué no debería construir Codex todavía.
10. Preguntas concretas que debe decidir Albert.

Responde en castellano, con lenguaje directo y pragmático. Mantén un apéndice de fuentes; distingue hipótesis de evidencia. Evita jerga de consultoría, lugares comunes y falsas precisiones. El criterio final es si 9xadn tiene una razón diferencial de existir, no si somos capaces de escribir código.
