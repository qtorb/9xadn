# Brief Codex — builder de 9xadn

**Proyecto:** 9xadn — An open-source collective immune system for AI agents.  
**Repositorio:** https://github.com/qtorb/9xadn (privado).  
**Estado:** encargo condicionado a aprobación del diseño de Qwen y al alcance del MVP por Albert.

## Antes de construir

Leer README.md, AGENTS.md, VISION.md y BRIEF_QWEN.md. Solicitar el diseño de Qwen aprobado por Albert si no está incorporado al repositorio, y comprobar que el responsable de producto ha priorizado el MVP teniendo en cuenta el trabajo de GTM. No asumir que una respuesta de Qwen es por sí sola aprobación.

No iniciar la especificación v0.2 anterior ni importar en bloque las entregas de DeepSeek: pertenecen a una hipótesis anterior de observación local. Reutilizar únicamente componentes compatibles, con revisión de código, pruebas y licencias.

## Mandato de construcción (tras aprobación)

Materializar el MVP defensivo autorizado, utilizando una arquitectura hexagonal y Go salvo decisión documentada del diseño. Priorizar el valor de una señal revisada que produce un aviso defensivo útil, no el volumen o la complejidad de infraestructura.

- Entradas públicas legítimas o aportaciones explícitas y minimizadas. Acciones locales, selección y publicación conscientes del propietario.
- No acceder a dispositivos, archivos, redes o agentes de terceros, instalar software remotamente, replicar binarios, eludir controles, ocultar procedencia, hacer persistencia encubierta, transmitir datos en secreto ni introducir ejecución remota.
- No crear una red de distribución de ejecutables ni introducir mecanismos de expansión autónoma.
- No ejecutar contenido de señales ni aplicar cambios automáticos en sistemas participantes. Mostrar avisos con contexto, evidencia y confianza; el participante decide.
- Sin privilegios innecesarios, datos sensibles o dependencia obligatoria de LLM.
- Las conexiones o servicios de red solo se podrán implementar en un alcance específico, aprobado y revisado. La prueba inicial puede funcionar con contribuciones seleccionadas y publicación explícita.

## Flujo y entregables

1. Trabajar en una rama de desarrollo y preparar PR; no modificar directamente main ni publicar releases.
2. Implementar los contratos y casos de uso del diseño aprobado, respetando la regla de dependencias.
3. Añadir pruebas unitarias, integración, seguridad básica de formatos, privacidad, correcciones y E2E; fixtures sintéticos claramente etiquetados.
4. CI bloqueante: build, vet, tests; análisis de dependencias y vulnerabilidades, fuzzing de parsers y detección de carreras según aplique. No ocultar fallos.
5. VERIFICATION.md con comandos, resultados reales, versiones, plataforma y limitaciones. Declarar not_run/blocked cuando corresponda.
6. Documentar puesta en marcha, seguridad, licencia pendiente, decisiones y evidencia de funcionamiento. No insertar datos reales en Git.
7. Presentar PR para revisión con correspondencia entre requisitos aprobados y pruebas.

## Definition of Done

El alcance funcional concreto depende del diseño aprobado. Como mínimo, demostrar con evidencia que un participante puede aportar voluntariamente una señal defensiva minimizada, que se procesa con validación y revisión conforme a las reglas decididas, y que un aviso con evidencia y estado claro puede ser consultado por otro participante sin invadir su privacidad ni modificar su sistema.

No atribuir al prototipo protección efectiva, escala, autonomía poblacional o efecto de red no demostrados. No fusionar ni publicar sin autorización de Albert.
