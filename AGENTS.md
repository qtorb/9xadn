# AGENTS.md — 9xadn

## Autoridad, posición y roles

Albert Garcia Pujadas dirige el producto y aprueba prioridades, alcance, privacidad, licencia y lanzamiento. 9xadn es un proyecto open-source de inmunidad colectiva para agentes de IA, en validación.

Leer README.md, docs/VISION.md, docs/BRIEF_QWEN.md, docs/BRIEF_GTM.md y docs/BRIEF_CODEX.md. La especificación v0.2 y la arquitectura anterior son antecedentes, no requisitos para empezar a construir el nuevo producto.

- CTO (Claude, proyecto «CTO», D14; antes Qwen): diseñador técnico, propone alternativas y contratos, revisa las PR del builder; no se autoaprueba la implementación. Ver docs/rols/CTO.md.
- GTM (Claude, proyecto «9xADN GTM», propuesto 19/12/2026; antes Grok): construye y mide canales de distribución; prepara textos, Albert publica. Decisiones GTM1… Ver docs/rols/GTM.md.
- Marca, UX/UI y diseño (Claude, proyecto «9xADN_Brand_UX/UI»): posicionamiento, voz, identidad, wireframes, UX/UI y telemetría. Decisiones MARCA1… Ver docs/rols/Marca.md.
- Builder (Claude, proyecto «9xADN Builder», D14; antes Codex): constructor y verificador; inicia implementación solo con alcance escrito y diseño aprobado por Albert. Ver docs/rols/Builder.md.
- Advisor (Claude, proyecto «9xADN · Project Advisor»; antes ChatGPT): estrategia de conjunto, ayuda a Albert a decidir y prepara instrucciones para cada rol. Ver docs/rols/Advisor.md. Mapa completo: docs/rols/README.md.

## Límites no negociables

- Open source como objetivo de distribución; esperar aprobación de la licencia antes de distribución pública.
- Participación explícita de personas u organizaciones autorizadas.
- Fuentes públicas legítimas y aportaciones voluntarias, minimizadas y expresamente revisadas. No escanear equipos de terceros ni acceder a sus archivos o redes.
- No replicar binarios entre equipos, no instalar remotamente, no ocultar la ejecución, no eludir protección, no crear canales de mando o ejecución remota.
- No recoger credenciales, conversaciones, información personal innecesaria ni identificadores ocultos.
- No ejecutar las señales recibidas como código ni automatizar acciones en agentes o dispositivos de participantes. Los avisos son información defensiva; el propietario decide.
- El consentimiento auténtico del participante no puede sustituirse por un simple handshake entre programas.
- No presentar una hipótesis de red o una metáfora de inmunidad como protección demostrada.

## Arquitectura y seguridad

Mantener Go como propuesta inicial, arquitectura hexagonal, dominio independiente y desarrollo seguro. Evitar microservicios e infraestructura prematura. Cambios de alcance y conectividad requieren aprobación y modelo de amenazas actualizado. No introducir red en un prototipo sin definición y revisión del diseño aprobado; una primera prueba puede realizarse con archivos seleccionados y publicación explícita.

## Construcción

Trabajar en ramas, PR, revisión y CI bloqueante. Probar con fixtures sintéticos etiquetados y colaboraciones reales voluntarias; no añadir datos privados a Git ni logs. Mantener registros de decisiones y de verificación con estados passed, failed, blocked o not_run: cada PR escribe el suyo en un archivo propio en docs/verificacio/ y no añade nada a VERIFICATION.md, que queda como histórico (Albert, 23/12/2026). No afirmar rendimientos o seguridad que no hayan sido medidos y revisados.

El encargo anterior de construir v0.1.0-alpha a partir de DeepSeek queda aparcado. Sus entregas son material de referencia no verificado, no un mandato para importar automáticamente código.
