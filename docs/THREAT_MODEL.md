# 9xadn — Modelo de amenazas v0.2

**Alcance:** prototipo local v0.1.0-alpha y observatorio de aportaciones voluntarias fuera de línea. Documento inicial, no certificación de seguridad. El producto actual (9xADN / xen-node) añade, a partir de v0.04.4 PR 1, una conectividad de salida de **solo lectura** y opt-in; véase la sección final.

## Activos

- Inventarios elegidos, observaciones privadas y contribuciones revisadas.
- Integridad de los datos, reglas de clasificación y resultados estadísticos.
- Control del usuario sobre lectura, escritura, exportación, exclusión y eliminación.
- Integridad del repositorio, dependencias, CI y futuros artefactos publicados.

## Límites de confianza

1. Archivo seleccionado por el participante → adaptador de entrada.
2. Adaptador → caso de uso y dominio.
3. Caso de uso → almacenamiento local.
4. Vista de contribución → confirmación explícita → archivo de exportación.
5. Contribución voluntaria → importador del observatorio → informe local.
6. Cambio de código → revisión → CI → artefactos.

No hay canal entre dispositivos ni servicio remoto en el producto de esta versión.

## Amenazas y controles

| Amenaza | Control y prueba |
|---|---|
| Entradas inválidas o excesivas | Límites previos a lectura completa, formatos y enumeraciones estrictos, pruebas de errores y fuzzing. |
| Escritura fuera del ámbito elegido | Validación de identificadores y destinos, límites de filesystem, confirmación de acciones destructivas; pruebas en directorios dedicados. |
| Corrupción o interrupción de escritura | Escrituras seguras, detección de corrupción accidental y recuperación sin perder instantáneas previas. Un checksum no prueba autenticidad. |
| Manipulación del contenido | Tratar datos como declaraciones no verificadas, detectar incoherencias y preservar procedencia; no ejecutar datos como código. |
| Exposición por informes | Minimización, agregados, supresión real de números y etiquetas sensibles en todas las exportaciones publicables; no afirmar anonimato garantizado. |
| Repetición o conflicto de aportaciones | Diferenciar importaciones de aportaciones distintas; rechazar conflictos y explicar límites de deduplicación. |
| Fuga en registros | No guardar rutas privadas, contenidos, secretos ni identificadores personales en logs o Git. |
| Control del usuario insuficiente | Revisión previa y confirmación de exportación, cancelación sin escritura, exclusión y eliminación explícitas. |
| Dependencias o CI comprometidas | Mínimo privilegio en CI, revisión de cambios y dependencias, escaneo de secretos y vulnerabilidades, artefactos trazables. |
| Falsa verificación | Pruebas de integración bloqueantes, evidencia real, ausencia de datos personales en fixtures, prohibición de ocultar fallos. |

## Supuestos y riesgos residuales

Los archivos aportados no acreditan el estado real de un dispositivo. Los conteos de contribuciones no representan dispositivos únicos. El simple hecho de omitir identificadores no implica anonimato. Un host comprometido puede alterar archivos locales. El umbral de publicación no protege por sí solo contra todas las inferencias. Documentar lo no demostrado en VERIFICATION.md.

## Límites de evaluación

Las pruebas de seguridad se realizan solo con fixtures sintéticos y directorios temporales o equipos de prueba autorizados. No explorar redes ni equipos ajenos; no introducir persistencia, replicación de ejecutables, elusión de seguridad, captura de credenciales o transmisión automática. La aspiración de crecimiento poblacional de la visión no justifica ampliar este perímetro.

## Puerta de salida

No solicitar la fusión a main mientras haya fallos críticos de control de archivos, privacidad de contribuciones, CI o pruebas obligatorias. Para ampliar posteriormente el alcance a conectividad se exige autorización explícita, nueva especificación y revisión del modelo de amenazas.

## Conectividad de solo lectura (v0.04.4 PR 1)

**Qué cambia.** Un organismo puede declarar un bloque opcional `execucio` (dominios autorizados, comprobaciones `http_audit` y acciones reservadas para un PR posterior). Sin ese bloque, el comportamiento es el de v0.04.3: cero red y cero capacidades. El modelo solo propone el identificador de una comprobación; el harness decide si se ejecuta.

**Qué no cambia.** No hay webhooks, no hay escritura remota, no hay Tier B (`aplica_nota` / `exporta_artefacte`) en este PR, y `versioApp` sigue en 0.04.3. Importar una plantilla o un paquete **nunca** activa las capacidades: el estado `actives` es local por dispositivo (`execucio-actives.json`), no se sincroniza E2E y no se exporta.

### Amenazas nuevas y controles

| Amenaza | Control y prueba |
|---|---|
| SSRF hacia loopback, RFC1918, CGNAT, link-local (incluido `169.254.169.254`), ULA, multicast, documentación, IPv4-mapped IPv6, NAT64, `192.0.0.0/24`, IPv4-compatible `::/96`, IPv4-translated `::ffff:0:0:0/96`, 6to4 `2002::/16`, Teredo `2001::/32`, discard-only `100::/64`, site-local `fec0::/10` o documentación `3fff::/20` | `DialContext` propio: resuelve DNS, exige que **todas** las IP sean públicas y marca la IP verificada (mitiga DNS rebinding). TLS conserva `ServerName`. Si alguna IP no es pública, se cierra en fallo. Pruebas con resolvedor falso. |
| Redirección a IP privada o a un dominio no autorizado | Como máximo 3 saltos; en cada uno se revalidan esquema, puerto 80/443, `dominis_autoritzats` e IP pública. |
| Proxy, cookies o credenciales implícitas | `Transport{Proxy: nil}`, `Jar: nil`, sin cabeceras de autenticación, `User-Agent: 9xADN/0.04.4 (+https://9xadn.com)`. |
| Cuerpos enormes o bomba gzip | Tope de 2 MiB con `io.LimitReader` y descompresión gzip acotada. Timeouts: 5 s dial, 5 s TLS, 10 s por comprobación. |
| El contenido remoto se interpreta como instrucciones | Se recortan campos, se eliminan caracteres de control y la salida se etiqueta `[EVIDÈNCIA]` con una nota de datos-no-instrucciones. |
| Activación accidental o por importación | API local del panel (`POST /api/organismes/execucio`) protegida por loopback, Host, Origin, Sec-Fetch-Site y JSON. MCP `9x_comprova_executa` se niega si las capacidades están inactivas, el organismo está pausado/hibernado o Atura tot está activo. |
| Abuso o saturación | 30 ejecuciones/hora por organismo y como máximo 2 concurrentes. Cada ejecución se anota en `harness-decisions.json` con dominio, estado y duración, nunca el cuerpo. |
| Fuga hacia un asistente con acceso mínimo | La redacción `acces_assistents` se aplica a la respuesta y a la evidencia guardada. |
| Plantilla o paquete hostil | Validación fail-closed (`DisallowUnknownFields`), filtro de secretos, listas cerradas, tope de 64 KiB en plantillas. Campos desconocidos o tipos fuera de lista se rechazan. |

### Riesgos residuales

Un dominio autorizado cuyo DNS sea controlado por un atacante solo puede alcanzar IP públicas: el harness no abre la red local. El propietario que activa las capacidades acepta lecturas HTTP de solo lectura hacia esos dominios. El contenido observado puede ser engañoso; 9xADN no lo trata como verdad ni como orden.
