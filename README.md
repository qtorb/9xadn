# 9xadn · Individu

[Laboratorio Xen · Simulación de 365 días](docs/XEN.md)
[Xen · Lectura de publicaciones reales de arXiv](docs/DIGEST.md)

Experimento local para público general, interfaz en catalán. Esta rama implementa el cambio de producto solicitado tras valorar el GTM. La propuesta defensiva previa se conserva abajo para trazabilidad. No hay diseño aprobado de Qwen para ese encargo en main. Esta prueba independiente no lo implementa ni presupone su aprobación. Licencia pendiente, sin distribución pública.

## Probar en local

Con Go actualizado (mínimo 1.26.12), Node 24, npm y Python 3, desde la raíz:

```sh
npm ci
npm run build
python3 -m http.server 8080 --bind 127.0.0.1 --directory dist
```

Abre http://127.0.0.1:8080/ en un perfil propio. Tras completar la primera carga se puede recargar sin conexión. Usa siempre el mismo origen y puerto. Pon un nombre, ajusta los intereses y pulsa «Dona-li vida». Elige «Veure descoberta» y «Guarda». Revisa «Memòria» y compara los intereses en «Evolució». En «Opcions» exporta una copia antes de borrar datos o cambiar de dispositivo. Usa otro perfil para probar la restauración.

[Diseño, límites y amenazas](docs/INDIVIDU.md) · [Pruebas](VERIFICATION.md)

---

## Hipótesis defensiva anterior

# 9xadn

**An open-source collective immune system for AI agents.**

9xadn investiga cómo convertir señales defensivas aportadas voluntariamente en conocimiento colectivo verificable que ayude a los participantes a identificar riesgos de sus agentes de IA.

- Dominio: **9xadn.com**.
- Estado: nueva hipótesis de producto en validación. No hay un MVP de esta nueva etapa verificado.
- Independiente de RosmarOps; RosmarOps puede ser una fuente compatible, no un requisito ni una dependencia obligatoria.

## Principio de producto

Una observación de riesgo debidamente validada puede ayudar a otros participantes expuestos al mismo riesgo. Quien participa debe recibir valor defensivo, no solo contribuir datos a un observatorio.

El código y los contratos se conciben abiertos. La licencia definitiva, gobernanza y condiciones de aportación de datos están pendientes de aprobación. Las contribuciones privadas no pasan a ser públicas por el hecho de que el proyecto sea open source.

## Fuente de verdad de la nueva etapa

- [Visión y propuesta de valor](docs/VISION.md)
- [Brief de diseño técnico — Qwen](docs/BRIEF_QWEN.md)
- [Brief de construcción — Codex](docs/BRIEF_CODEX.md)
- [Brief de GTM — LLM responsable de mercado](docs/BRIEF_GTM.md)
- [AGENTS.md](AGENTS.md)

El diseño y la investigación de mercado deben validarse antes de iniciar la implementación. Los riesgos y alertas son informativos, con evidencia y procedencia, y no deben ejecutar acciones en los dispositivos participantes.

## Antecedentes

La [especificación v0.2](docs/SPECIFICATION.md), [arquitectura anterior](docs/ARCHITECTURE.md) y [revisión técnica](docs/TECHNICAL_REVIEW.md) documentan la etapa de observación de inventarios. No son un mandato de implementación para la nueva visión. Se conservan para trazabilidad y posible reutilización de componentes no incompatibles.

No se contempla instalación o replicación de software entre equipos, exploración de terceros, ocultación, monitorización no consentida ni ejecución remota. Las incorporaciones y aportaciones son voluntarias.

Actualizado: 18 de diciembre de 2026.
