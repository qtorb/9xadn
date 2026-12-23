# Política de seguridad — 9xadn

## Estado

Proyecto privado y experimental. No hay versión ejecutable validada ni canal público de distribución. Las pruebas y revisiones deben realizarse dentro de un entorno autorizado y limitado.

## Límites

El software debe ejecutar sus casos de uso solo por acción explícita del participante, sin privilegios elevados, sin red y sin exploración de dispositivos o redes. La observación se limita a inventarios y aportaciones elegidos. No almacena credenciales, conversaciones ni información personal innecesaria.

## Desarrollo seguro

Adoptar prácticas coherentes con NIST Secure Software Development Framework (SP 800-218) y las guías de seguridad de Go: https://csrc.nist.gov/pubs/sp/800/218/final y https://go.dev/doc/security/best-practices. No se afirma conformidad certificada con estos documentos.

- Revisar cambios mediante PR y limitar permisos de CI. No publicar secretos ni datos reales.
- Usar dependencias mínimas y versionadas; registrar licencias.
- Ejecutar build, vet, pruebas unitarias e integración, pruebas del detector de carreras en plataformas soportadas y análisis estático razonable.
- Incluir pruebas con entradas inválidas y fuzzing de los parsers. Ejecutar análisis de vulnerabilidades de dependencias y análisis de secretos antes de una publicación.
- No añadir tolerancia silenciosa a fallos de CI. Un test omitido justificado se registra como blocked/not_run, no passed.
- Preparar inventario de componentes (SBOM) y procedencia/checksums de artefactos antes de distribuir binarios.
- Registrar resultados, plataforma, versión de Go y limitaciones en un archivo por PR en docs/verificacio/ (VERIFICATION.md es el histórico).

## Comunicación de defectos

Reportar defectos al propietario mediante un canal privado acordado. Incluir versión/commit, impacto, evidencia mínima y corrección propuesta; evitar datos personales o pruebas sobre sistemas ajenos. No publicar detalles sensibles sin autorización y coordinación.

## Evolución

Cualquier modificación de permisos, datos, conectividad o operación requiere revisar la especificación y el modelo de amenazas antes de implementarla. No se permite realizar despliegue o propagación no consentidos.
