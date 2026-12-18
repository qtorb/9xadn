# 9xadn — Autonomous Agent Discovery Network

> **Estado histórico — 18 de diciembre de 2026:** esta etapa de observación local fue sustituida por el posicionamiento de inmunidad colectiva. No es el mandato de implementación vigente. Consulta [VISION.md](VISION.md), [BRIEF_QWEN.md](BRIEF_QWEN.md), [BRIEF_GTM.md](BRIEF_GTM.md) y [BRIEF_CODEX.md](BRIEF_CODEX.md). Se conserva el contenido siguiente para trazabilidad; cualquier reutilización requiere revisión y aprobación del nuevo alcance.
## Especificación de un prototipo funcional y encargo de construcción

**Proyecto:** 9xadn · 9xadn.com  
**Versión de la especificación:** 0.2 · Diciembre de 2026  
**Versión objetivo del software:** v0.1.0-alpha  
**Estado:** revisión de arquitectura y seguridad autorizada por Albert Garcia Pujadas; implementación y pruebas pendientes  
**Destinatario:** equipo técnico o LLM encargado de construir el prototipo  
**Relación con RosmarOps:** proyecto independiente; reutilización opcional de su taxonomía y formatos de exportación.  
**Formato de entrega:** repositorio ejecutable, documentación, pruebas y demostración reproducible.

---

En esta especificación, AADN identifica el concepto y los módulos históricos; 9xadn es el nombre oficial del proyecto. Los contratos y comandos provisionales mantienen el prefijo `aadn` para facilitar la revisión de la propuesta existente.

Cambios respecto a v0.1: arquitectura hexagonal, requisitos de desarrollo seguro, criterios reforzados de CI y una revisión técnica consolidada. La versión v0.2 del documento no implica que exista un binario v0.2.

## 0. Mandato para el constructor

Construye un prototipo real que permita observar información declarada o aportada expresamente por los propietarios de dispositivos sobre los agentes de IA que utilizan, conservar un histórico local y generar estadísticas colectivas a partir de aportaciones voluntarias.

No entregues una presentación conceptual, un diseño de pantallas sin lógica, un simulador ni una maqueta que sustituya todas las operaciones por datos ficticios. El prototipo deberá funcionar con entradas reales en equipos que participen voluntariamente. Los datos sintéticos se utilizarán exclusivamente como fixtures de prueba y como demostración identificada.

La aspiración estratégica de AADN es disponer de una población extensa y diversa de fuentes de observación. **Este prototipo no implementa propagación del ejecutable entre dispositivos, descubrimiento lateral de equipos, instalación remota, persistencia encubierta ni recogida silenciosa de datos.** No diseñes extensiones para introducir estas capacidades. La expansión se consigue mediante instalaciones independientes y contribuciones voluntarias. La disponibilidad de nueva información se mide como resultado, no se presupone.

Si una especificación es ambigua, elige la alternativa más simple y restrictiva respecto a permisos y datos. Documenta cada decisión. No inventes compatibilidades, resultados de ejecución o cifras de rendimiento.

## 1. Contexto y objetivo estratégico

RosmarOps permite auditar localmente configuraciones de agentes de IA. AADN persigue otra unidad de valor: el conocimiento longitudinal sobre el ecosistema en su conjunto.

Preguntas a investigar:

1. ¿Qué familias de agentes están presentes entre los entornos participantes?
2. ¿Cómo cambia la composición de esa población con el tiempo?
3. ¿En qué tipos de entorno coexisten distintos agentes?
4. ¿Qué capacidades declaradas aparecen con mayor frecuencia?
5. ¿Qué parte del universo observado es desconocida, incompleta o no clasificable?
6. ¿Qué información adicional produce un conjunto de observaciones comparables?

La aspiración de observación global no queda demostrada por un prototipo. Evitar cualquier extrapolación estadística al conjunto mundial de usuarios.

### 1.1. Hipótesis verificables

- Una taxonomía común permite comparar información procedente de fuentes diferentes.
- Es posible producir observaciones longitudinales sin recopilar conversaciones, contenidos de archivos o credenciales.
- La combinación de contribuciones voluntarias aporta información adicional respecto a un informe aislado.
- Un sensor local puede producir informes con un coste computacional reducido.
- Se puede distinguir la ausencia declarada de agentes de la ausencia de información.

### 1.2. Resultado mínimo

Una persona puede descargar o compilar el prototipo, seleccionar un inventario propio, ver los agentes reconocidos, corregir la clasificación, guardar una instantánea, inspeccionar exactamente qué resumen compartiría y exportarlo. Un segundo componente puede incorporar esos resúmenes de distintas fuentes y calcular estadísticas, sin acceder a sus dispositivos.

## 2. Alcance y límites del prototipo

| Dentro de alcance | Fuera de alcance |
|---|---|
| Ejecución local iniciada expresamente por el participante | Instalación automática, remota o entre pares |
| Importación de inventarios seleccionados por el usuario | Exploración de equipos, redes, procesos o archivos ajenos |
| Clasificación de agentes declarados | Lectura automática de configuraciones privadas no seleccionadas |
| Historial de instantáneas de la sesión | Servicio oculto, autoarranque o mecanismos de permanencia |
| Exportación revisada y voluntaria de resúmenes | Telemetría encubierta o transmisión automática periódica |
| Agregación de contribuciones | Canal de mando remoto o ejecución de instrucciones |
| Taxonomía versionada | Actualización de código desde fuentes externas |
| Funcionamiento con entradas reales | Autoreplicación de ejecutables o mecanismos para eludir controles |

El usuario conserva el control del dispositivo y de cada aportación. La única escritura autorizada es la necesaria para almacenar datos propios de la aplicación o generar los archivos que el usuario solicita. No se modifican las aplicaciones observadas.

## 3. Arquitectura del prototipo

Tres módulos separables, sin dependencias de servicios externos:

    Inventario explícito del participante
                    |
                    v
          [ AADN Local Observer ]
             normalización
             clasificación
             histórico local
                    |
                    v
           Vista de contribución
          revisión + confirmación
                    |
             exportación JSON
                    |
          incorporación voluntaria
                    v
          [ AADN Observatory ]
         validación + agregación
            consultas + informe

    [ AADN Taxonomy ]
       recurso local versionado utilizado por ambos módulos

- Observer: aplicación local. No requiere acceso a Internet ni permisos administrativos.
- Taxonomy: reglas de normalización y clasificación incluidas en la distribución.
- Observatory: aplicación de análisis que lee contribuciones entregadas de forma explícita. No se conecta a los dispositivos.
- No hay comunicación directa entre observadores ni descubrimiento de nodos.
- No hay servicio de recepción permanente en esta versión.

La red es conceptual y de aportaciones: una federación de contribuciones explícitas, no una red ejecutora sobre los equipos. La evaluación del prototipo debe medir esta diferencia de alcance.

### 3.1. Arquitectura hexagonal obligatoria

El dominio (tipos, reglas e invariantes) no importa el sistema operativo, archivos, bibliotecas de infraestructura, CLI ni red. La aplicación orquesta casos de uso y define puertos estrechos para persistencia, entrada y exportación cuando corresponde. Los adaptadores implementan esos puertos y validan datos en la frontera; la composición reside en cmd/. Evitar abstracciones vacías.

El diseño completo y la regla de dependencias se documentan en [ARCHITECTURE.md](ARCHITECTURE.md). Los requisitos de seguridad se documentan en [THREAT_MODEL.md](THREAT_MODEL.md) y [SECURITY.md](../SECURITY.md), y los hallazgos de la triangulación en [TECHNICAL_REVIEW.md](TECHNICAL_REVIEW.md).

La aplicación se mantiene sin red, sin autoarranque, sin exploración del equipo y sin despliegue o réplica entre equipos. No se introducirán puertos para operaciones remotas en esta versión. La aspiración estratégica de autoreplicabilidad de la visión permanece pendiente de evaluación; este prototipo no la implementa ni valida.

## 4. Decisiones tecnológicas propuestas

| Elemento | Decisión inicial |
|---|---|
| Lenguaje | Go, versión estable disponible en el entorno de construcción |
| Distribución | Binario de consola para cada sistema operativo soportado |
| Interfaz principal | CLI interactiva y páginas HTML estáticas exportables |
| Datos | JSON UTF-8 y almacenamiento local en archivos JSON |
| Dependencias | Preferir biblioteca estándar; justificar cualquier dependencia adicional |
| Taxonomía | JSON versionado |
| Pruebas | Unitarias, integración y aceptación |
| Ejecución | Sin privilegios elevados; sin red |
| Plataformas | Windows, macOS y Linux; verificar cada build y declarar lo no probado |

Se propone Go por la sencillez de construir herramientas autónomas y portables; esta elección no es definitiva. No implantar una arquitectura de microservicios, base de datos remota, framework de frontend pesado o infraestructura cloud en v0.1.

## 5. Experiencia del participante

### Flujo 1 — Primera ejecución

1. Mostrar la finalidad del programa y una política de datos legible.
2. Explicar que no se escanea el dispositivo ni se conecta a la red.
3. Solicitar una ubicación de trabajo elegida por la persona.
4. Mostrar el origen de la información disponible: inventario declarado o archivo de exportación explícitamente seleccionado.
5. Permitir continuar sin aceptar ninguna contribución colectiva.

### Flujo 2 — Capturar una observación real

1. Seleccionar el inventario.
2. Validar formato, tamaño y campos.
3. Normalizar y clasificar las entradas según la taxonomía.
4. Mostrar una tabla con producto canónico, versión declarada, procedencia, estado de clasificación y confianza.
5. Permitir aceptar, corregir manualmente o excluir entradas.
6. Guardar una instantánea local mediante una acción explícita.
7. Emitir el informe en JSON y, opcionalmente, HTML estático.

No denominar «detectado» aquello que solo ha sido declarado o importado. Mostrar claramente su procedencia.

### Flujo 3 — Comparar observaciones

1. Seleccionar dos instantáneas.
2. Mostrar altas, bajas, versiones modificadas, cambios de clasificación y cobertura incompleta.
3. Identificar cuándo una baja significa «ya no figura en el inventario» y no una desinstalación demostrada.
4. No incluir identificadores externos del dispositivo.

### Flujo 4 — Contribuir al observatorio

1. Generar en memoria el resumen que se propone compartir.
2. Mostrar cada campo y explicar su finalidad.
3. Permitir excluir cualquier categoría no deseada.
4. Confirmar la exportación.
5. Guardar un JSON de contribución en una ubicación elegida.

Nada se envía por la red. La persona decide si y cómo entrega el archivo al operador del observatorio.

### Flujo 5 — Operar el observatorio

1. Seleccionar archivos de contribución entregados voluntariamente.
2. Validar formatos, versión, tamaños y coherencia.
3. Clasificarlos como aceptados, repetidos o rechazados.
4. Calcular agregados de la cohorte disponible.
5. Mostrar exclusiones, datos faltantes y criterios de denominador.
6. Exportar informe HTML/JSON.

## 6. Taxonomía inicial

Identidad canónica (cuando el participante declara una identidad que coincide con la regla):

- Agente de programación: terminal, IDE o entorno de desarrollo.
- Orquestador de agentes.
- Agente de propósito general.
- Agente especializado.
- Agente alojado externamente, declarado por el usuario.
- Herramienta relacionada, no necesariamente agente.
- Desconocido.

Ejemplos de nombres para un conjunto inicial de reglas y pruebas: Claude Code, Codex, Cursor, Gemini CLI, Cline, Continue. Esta lista es ilustrativa, no una afirmación de detección automática ni de cobertura de versiones.

Cada regla tiene: identificador canónico, etiquetas de nombre declarado, categoría, versión de regla, notas de alcance y procedencia de la definición. No incluir rutas privadas, secretos, comandos de inspección ni acciones ejecutables en la taxonomía.

### 6.1. Confianza

- recognized: coincidencia inequívoca con una regla.
- ambiguous: más de una regla plausible.
- unclassified: ninguna regla.
- user_corrected: corrección explícita de la persona.

Nunca inferir permisos reales, actividad o autonomía a partir únicamente del nombre comercial.

### 6.2. Capacidades declaradas

Campos opcionales para lectura, escritura, ejecución, conectores, supervisión y alojamiento. Cada valor debe ser uno de: yes, no, unknown. Si no existe una declaración explícita fiable, utilizar unknown. No transformar unknown en no.

La fuente de cada capacidad será self_declared o imported_report. El informe aclarará que el prototipo no ha probado dichos permisos.

## 7. Contratos de datos

Todos los contratos se versionan por separado. Utilizar tipos explícitos y rechazar campos desconocidos en contribuciones colectivas.

### 7.1. Inventario local (aadn-inventory/1)

Ejemplo ilustrativo:

    {
      "schema": "aadn-inventory/1",
      "coverage": "partial",
      "entries": [
        {
          "product": "ExampleAgent",
          "version_declared": "1.0",
          "category_declared": "coding_agent",
          "capabilities_declared": {
            "read": "unknown",
            "write": "unknown",
            "execute": "unknown"
          }
        }
      ]
    }

- coverage: complete_declared | partial | unknown. Complete_declared describe únicamente lo que afirma el participante.
- entries: lista explícita de productos.
- product: cadena de hasta 128 caracteres, tratada exclusivamente como texto.
- version_declared: cadena opcional de hasta 64 caracteres.
- category_declared: opcional, de enumeración cerrada.
- capabilities_declared: opcional, de enumeraciones cerradas.
- Prohibir nombres de usuario, rutas, IP, tokens, credenciales, correos y texto arbitrario en campos destinados a capacidades.
- Límite inicial: 1 MiB y 1.000 entradas; valores configurables únicamente mediante decisión posterior revisada.

### 7.2. Instantánea local (aadn-snapshot/1)

Campos mínimos: schema, captured_at, local_snapshot_id, taxonomy_version, inventory_coverage, entries.

Cada entrada: canonical_id opcional, classification_state, category, version_declared opcional, capabilities_declared opcional.

local_snapshot_id es un identificador de registro, no una huella del equipo. captured_at puede conservarse con precisión local y no se exporta como tal.

Los datos brutos importados no se conservan automáticamente. No copiar archivos de origen a ninguna ubicación adicional.

### 7.3. Contribución agregada (aadn-contribution/1)

    {
      "schema": "aadn-contribution/1",
      "contribution_id": "id-aleatorio-de-la-aportacion",
      "period": "2026-12",
      "taxonomy_version": "0.1",
      "coverage": "partial",
      "environment": "desktop",
      "categories": [
        {"category": "coding_agent", "count": 2},
        {"category": "unknown", "count": 1}
      ]
    }

- contribution_id: identificador aleatorio de cada aportación guardada, sin relación con hardware, usuarios o ubicaciones. Se conserva al reimportar el mismo archivo.
- period: mes UTC (YYYY-MM).
- environment: desktop | server | cloud_declared | other | unknown. Declaración opcional del participante.
- count: entero no negativo. Límite de 1.000 por aportación, con validación de totales.
- taxonomy_version: versión reconocida por el observatorio.
- No se exportan identificadores locales, nombres de agentes infrecuentes, versiones, nombres de máquina, rutas, contenidos, secretos, dirección IP ni huellas de dispositivo.
- La agregación por categoría es intencionadamente menos detallada que el inventario local.
- Un mismo participante puede producir varias contribuciones: nunca equiparar contribution_id a persona o dispositivo único.

### 7.4. Informe de observatorio (aadn-report/1)

Contiene: schema, generated_at, dataset_scope, contributions_accepted, contributions_duplicate, contributions_rejected, category_counts, coverage_breakdown, period_breakdown, caveats.

Incluir siempre el texto «Datos procedentes de aportaciones voluntarias; no representan una estimación de la población mundial de agentes».

## 8. Persistencia y control de datos

Estructura lógica dentro de la ubicación seleccionada:

    workspace/
      consent-notice.txt
      snapshots/
      contributions/
      reports/

No crear archivos fuera de esta ubicación salvo los que el usuario seleccione de forma explícita para la exportación. No registrar cargas completas ni datos sensibles en logs. Desactivar telemetría de diagnóstico de terceros y dependencias que contacten con servidores.

Cada instantánea es inmutable; una corrección crea otra instantánea. Las escrituras deben ser completas o no aparecer como válidas después de un error. No ejecutar archivos importados. Los informes HTML deben escapar todo texto procedente de entradas externas y no cargar scripts, imágenes, fuentes ni servicios remotos.

La interfaz permite listar, consultar y borrar observaciones locales. Debe informar de que borrar una copia local no retira automáticamente archivos compartidos previamente. En v0.1 el operador del observatorio puede excluir una aportación por su identificador.

## 9. Contrato de CLI

Propuesta de comandos (interfaz funcional, no código de implementación):

| Comando | Resultado esperado |
|---|---|
| aadn version | Versiones del binario y taxonomía |
| aadn init | Solicita y valida directorio de trabajo |
| aadn observe | Selección explícita de inventario y revisión |
| aadn history | Lista instantáneas locales |
| aadn compare | Contrasta dos instantáneas elegidas |
| aadn report | Exportación de informe local seleccionado |
| aadn contribute | Vista previa y confirmación de resumen |
| aadn delete | Eliminación confirmada de registro propio |
| aadn-observatory import | Selecciona y valida contribuciones |
| aadn-observatory report | Genera informe de cohorte |
| aadn-observatory exclude | Excluye contribución determinada |

No implementar flags para instalación remota, exploraciones de red, elevación de privilegios, inicio automático ni transmisión silenciosa. No introducir un modo alternativo que eluda las confirmaciones de contribución. Todos los binarios terminan al completar la acción solicitada.

Códigos de salida: 0 éxito, 2 entrada inválida, 3 error de acceso a archivo, 4 incompatibilidad de versión, 5 cancelación explícita, 1 error inesperado. Mensajes breves y accionables, sin imprimir contenido sensible.

## 10. Cálculo de métricas e informe

El informe deberá responder:

| Indicador | Definición |
|---|---|
| Aportaciones válidas | Archivos únicos aceptados por identificador |
| Observaciones declaradas | Suma de categorías declaradas |
| Distribución por categoría | Cuenta de categoría / suma de observaciones con categoría |
| Desconocidos | Cuenta unknown / total de observaciones |
| Cobertura declarada | Distribución de estados complete_declared, partial y unknown |
| Evolución mensual | Comparación de totales por periodo, sin inferir crecimiento de dispositivos |
| Diversidad de entornos | Categorías con aportaciones válidas |
| Duplicados | Archivos rechazados por repetición de contribution_id |
| Rechazos | Entradas inválidas o no compatibles |

Si el denominador es cero, presentar «sin datos», no 0%. Mostrar el tamaño de muestra junto a cada porcentaje. No producir clasificaciones de personas, empresas o dispositivos. No inferir causalidad ni representar datos de contribuciones como instalaciones verificadas.

La exportación de observatorio conserva únicamente los agregados necesarios para el análisis. No publicar desgloses de cohortes pequeñas ni categorías individualizables; el umbral inicial de publicación es 10 aportaciones distintas. No presentar el umbral como garantía matemática de anonimato.

## 11. Requisitos no funcionales

- Funciona sin conectividad y no intenta establecer conexiones.
- Sin permisos especiales ni dependencia de un LLM.
- Operaciones locales reproducibles para una misma entrada y versión de taxonomía, salvo valores de tiempo e identificadores nuevos.
- Soporte consistente de UTF-8, idiomas y separadores de rutas del sistema.
- Error de acceso, formato o almacenamiento no debe provocar la pérdida de instantáneas previas.
- Objetivo orientativo de binario por plataforma: menos de 15 MB.
- Objetivo orientativo de memoria: menos de 50 MB para 1.000 entradas.
- Objetivo orientativo de clasificación: menos de 2 segundos para 1.000 entradas en un equipo de referencia acordado.
- Sin ejecución de código desde documentos, dependencias de datos o taxonomías.
- Entrega de inventario de dependencias y licencias.
- Medir y publicar resultados reales, sin afirmar garantías que no estén verificadas.

## 12. Estrategia de pruebas

Las pruebas unitarias serán deterministas. Usar fixtures sintéticos etiquetados. La demostración funcional final utilizará inventarios reales aportados voluntariamente por personal de prueba.

| ID | Prueba | Criterio de aceptación |
|---|---|---|
| T01 | Ejecución sin Internet | Todas las funciones locales operativas |
| T02 | Inventario reconocido | Identidad canónica y estado correctos |
| T03 | Producto desconocido | Estado unclassified visible, sin falso positivo |
| T04 | Coincidencia ambigua | No elige sin informar |
| T05 | Propiedad ausente | Valor unknown preservado |
| T06 | Entrada inválida | Rechazo comprensible sin modificar datos |
| T07 | Archivo excesivo | Rechazo antes de procesar contenido completo |
| T08 | Comparación temporal | Diferencias correctas y lenguaje no engañoso |
| T09 | Cancelar contribución | No se crea una nueva aportación |
| T10 | Revisar contribución | Vista previa coincide con el contenido exportado |
| T11 | Importar duplicado | No incrementa los totales |
| T12 | Conflicto de mismo ID | Rechazo explícito si cambia el contenido |
| T13 | Categoría desconocida | Validación segura y mensaje |
| T14 | Sin observaciones | Denominador vacío correctamente representado |
| T15 | HTML con caracteres especiales | Se presenta como texto, nunca como código |
| T16 | Error de escritura | No aparecen registros parciales válidos |
| T17 | Eliminación de registro | Solo afecta al registro confirmado |
| T18 | Inspección de conectividad | Ninguna conexión saliente en la ejecución |
| T19 | Privilegios | Ejecución sin elevación |
| T20 | Cohortes pequeñas | Se ocultan desgloses no publicables |
| T21 | Aportaciones reales | Importar aportaciones de tres equipos participantes |
| T22 | Reproducibilidad | Mismos conteos para mismos datos y versión |

Realizar pruebas de creación, lectura y eliminación dentro de un directorio temporal dedicado. No utilizar datos privados del constructor ni explorar su equipo. Probar como mínimo una plataforma de forma real, y completar la compilación para las otras objetivo; distinguir claramente compilado de ejecutado y verificado.

## 13. Repositorio y entregables

    9xadn/
      README.md
      AGENTS.md
      SECURITY.md
      CHANGELOG.md
      VERIFICATION.md
      go.mod
      cmd/
        aadn/
        aadn-observatory/
      internal/
        domain/
          agent/
          taxonomy/
          observation/
          contribution/
        application/
          usecases/
          ports/
        adapters/
          inbound/
            cli/
            inventory/
          outbound/
            persistence/
            export/
            reporting/
      taxonomy/
      schemas/
      testdata/synthetic/
      tests/
        integration/
        acceptance/
        security/
        benchmarks/
      docs/
        ARCHITECTURE.md
        THREAT_MODEL.md
        TECHNICAL_REVIEW.md
        BRIEF_CODEX.md
        adr/
      .github/workflows/

La estructura es una guía, no una obligación de crear paquetes vacíos; las pruebas unitarias y de fuzzing de Go se colocan junto a su código cuando proceda. Los nombres de contratos v1 se mantienen mientras no cambie su semántica. Cualquier cambio incompatible exige versionado explícito o una migración documentada.

Entregar código fuente, binarios cuando el entorno lo permita, instrucciones de compilación, ejecución y pruebas, guía de participación, ejemplos sintéticos claramente marcados y muestra de informes locales y agregados. No incluir datos reales de participantes en el repositorio.

La licencia se mantiene pendiente de aprobación. Si se plantea reutilizar código de RosmarOps, revisar previamente los permisos y las obligaciones de su licencia; hasta entonces no se copiará dicho código.

## 14. Plan de ejecución por hitos

### H0 — Preparación

- Crear repositorio y contratos.
- Registrar supuestos y decisiones.
- Definir límites de datos, taxonomía y pruebas.
- Construir un ejemplo sintético válido y uno inválido.

### H1 — Observador local

- Validar inventarios.
- Clasificar mediante reglas.
- Crear instantáneas y consultar histórico.
- Comparar dos observaciones.

**Puerta de salida:** T01–T08 satisfactorias.

### H2 — Publicación controlada

- Vista previa de aportación agregada.
- Confirmación explícita y exportación.
- Excluir datos que no pertenecen al contrato.

**Puerta de salida:** T09, T10 y revisión de privacidad.

### H3 — Observatorio

- Importación, deduplicación, validación y agregación.
- Informes con denominadores y limitaciones.
- Exclusión voluntaria y umbral de publicación.

**Puerta de salida:** T11–T17, T20.

### H4 — Entrega funcional

- Prueba de funcionamiento real con tres equipos participantes, sin simulación de su aportación.
- Verificación de conectividad nula y privilegios.
- Compilación multiplataforma, pruebas efectivamente disponibles y mediciones.

**Puerta de salida:** T18–T22 y entrega del repositorio.

Las dependencias reales de participación externa pueden impedir completar T21. En ese caso, declarar explícitamente el bloqueo; no sustituir la evidencia real por fixtures y marcar la prueba como superada.

## 15. Definition of Done

Además de los objetivos funcionales siguientes, aplicar las puertas de salida de seguridad y arquitectura de SECURITY.md y ARCHITECTURE.md. Las pruebas obligatorias deben bloquear la CI si fallan; no se aceptan falsos verdes. Los defectos de TECHNICAL_REVIEW.md deben cerrarse o quedar explícitamente bloqueados con justificación antes de solicitar revisión de la rama.

- Se puede construir el prototipo siguiendo el README.
- Las pruebas automatizadas se ejecutan sin acceso a datos particulares.
- Los participantes pueden aportar inventarios reales y revisar cada resumen.
- Las instantáneas locales son comparables y los conteos de observatorio se reproducen.
- No se requieren permisos elevados, servicios permanentes ni conexiones a Internet.
- Los contratos se encuentran documentados y se aplican.
- Las limitaciones de cobertura se reflejan en cada informe.
- Cada prueba tiene resultado: passed, failed, blocked o not_run, con evidencia.
- No se han añadido capacidades fuera de alcance.
- Las cifras de consumo y compatibilidad se basan en mediciones realizadas y se identifican sus condiciones.

## 16. Decisiones pendientes del propietario del proyecto

1. Confirmar si el objetivo de esta primera versión es demostrar el valor de una taxonomía y observación colectiva, dado que no incluye la replicación autónoma del ejecutable.
2. Elegir los primeros entornos participantes y conseguir aportaciones reales voluntarias.
3. Aprobar el modelo de aportación, los campos compartidos y las expectativas realistas de cobertura.
4. Autorizar o descartar la reutilización de RosmarOps y confirmar las licencias.
5. Decidir qué métricas son suficientemente útiles para justificar continuar.
6. Aprobar una revisión de seguridad y privacidad antes de cualquier evolución que incorpore conectividad.

## 17. Instrucción final al LLM constructor

Usa BRIEF_CODEX.md y TECHNICAL_REVIEW.md como encargo y registro de correcciones. Consolida H0–H3 de DeepSeek en una rama de desarrollo, adapta las responsabilidades a la arquitectura hexagonal y trabaja hasta la entrega si las pruebas lo permiten. No solicites aprobación para decisiones triviales de ingeniería. Sí detente ante decisiones de alcance, acceso a información no prevista, permisos, incorporación de terceros o cambios de privacidad.

Evalúa tu implementación frente a esta especificación. Al finalizar, presenta:

- Qué has construido.
- Cómo ejecutarlo exactamente.
- Qué pruebas has realizado y sus resultados.
- Qué objetivos de recursos has medido y en qué entorno.
- Qué queda pendiente y por qué.
- Qué decisiones técnicas has tomado sin indicación explícita.
- Qué elementos de la visión AADN no están demostrados.

No atribuyas a la herramienta capacidades que no hayan sido implementadas y comprobadas. La entrega de un prototipo funcional local y colectivo no demuestra la viabilidad de una población mundial de sensores ni del comportamiento autoreplicativo.

---

**Nota del autor de la especificación:** este documento operacionaliza un alcance distinto y más restringido que la aspiración original de AADN. Se propone un prototipo real de observación consentida, con aportación explícita y agregación fuera de línea. No constituye una especificación de un sistema autorreplicativo ni de telemetría permanente sobre dispositivos de terceros. Las tecnologías, límites de recursos, formatos, umbrales y hitos son propuestas de diseño, pendientes de validación, no resultados experimentales.
