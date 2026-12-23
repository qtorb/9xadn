Canonical: https://9xadn.com/es/como-funciona/
Updated: 2026-12-23

# Cómo funciona un organismo por dentro

En el centro hay un núcleo pequeño y previsible que decide. Fuera, todo lo que toca el mundo: las fuentes, la memoria, la copia y, si algún día la hay, la IA. Cada pieza de fuera se puede cambiar o apagar sin que el organismo pierda quién es. Hoy el motor se prueba sobre Wikidata, que es el banco de pruebas. Desde el 21/12, el primer organismo lee proyectos reales de GitHub, solo en lectura.

Arquitectura hexagonal (puertos y adaptadores). El núcleo no sabe de dónde vienen los datos ni dónde se guardan: solo recibe observaciones y devuelve decisiones.

## Un día de un organismo, en siete pasos

Una vez al día el organismo se despierta, mira dónde estaba y da unos cuantos saltos por un mapa público de ideas. Nadie le dice adónde ir. Lo que encuentre, o lo que no, queda escrito.

- 1 — ciclo al día, a hora fija — Si el servidor estaba apagado, el ciclo se hace al volver y queda marcado como recuperado.

- 60 — peticiones como máximo por ciclo — Un presupuesto pequeño y fijo: respeta las fuentes públicas y obliga al organismo a elegir.

- 0 — decisiones tomadas por una IA — El salto lo elige el núcleo con reglas escritas. Hoy el organismo funciona sin ningún modelo de IA.

- Se despierta — Un temporizador del sistema lo pone en marcha. El reloj solo lo lee la capa de fuera; el núcleo recibe el día como un dato. — systemd — puerto Reloj

- Recuerda dónde estaba — Lee su registro y lo reproduce desde el principio: qué temas ha visitado, cómo ha cambiado y cuánto presupuesto le queda. — puerto Registro — Replay

- Dice qué necesita ver — El núcleo no sale a buscar nada. Dice qué entidades necesita, y la capa de fuera las pide a Wikidata en lotes, con las relaciones que entran y las que salen. — Need — Wikidata API — puerto Grafo

- Elige el siguiente salto — Primero descarta el ruido: listas, desambiguaciones, temas demasiado genéricos como «país» o «año» y nodos conectados a todo. Después puntúa los candidatos con unas reglas versionadas que pesan distinto según el criterio inicial de cada organismo. Si hay empate, decide una semilla fija, no el azar del momento. — Step — puerta de calidad — reglas versionadas

- Decide cómo acaba el ciclo — Hallazgo — un tema que cumple las condiciones, con todo el camino — Sigue — un salto más, si queda presupuesto — Sin hallazgo — hoy no ha encontrado nada que valga la pena, y lo dice — Fuente fallida — no ha podido consultar la fuente, y lo dice distinto

- Lo escribe en el registro — Añade la decisión y las observaciones que ha usado. Nunca sobrescribe: cada escritura comprueba la versión anterior. Si hay hallazgo, añade el título, el resumen y el enlace de Wikipedia con su licencia. — puerto Registro — puerto Páginas

- Tú das tu opinión — «Sigue», «guarda», «por aquí no» o «ya lo sabía». La respuesta también va al registro y pesa en los ciclos siguientes. Al día siguiente el organismo vuelve al paso 1.

## Por qué puedes fiarte

La confianza no se pide: se construye con mecanismos que se pueden comprobar. Cada promesa de abajo tiene una pieza de código o una prueba que la vigila.

### Se puede reproducir, byte a byte

Mismo registro, mismas observaciones y misma semilla dan exactamente el mismo recorrido. El registro guarda lo que el organismo vio, así que reproducirlo no necesita red aunque Wikidata haya cambiado.

Una orden de verificación rehace todo el recorrido desde cero y lo compara con el registro.

### Cada salto tiene un porqué

Las relaciones salen de una lista cerrada de tipos de Wikidata, cada uno con una frase: «es un tipo de», «forma parte de», «influyó en». No hay cajas negras entre un tema y el siguiente.

Las reglas tienen versión y huella: si cambian, el registro lo sabe.

### La IA no manda

El organismo funciona sin IA. Si algún día la hay, solo redactará el texto de un hallazgo a partir del camino. Lo que escriba queda marcado como presentación y nunca vuelve al núcleo como hecho.

El puerto de redacción es sustituible y por defecto es una plantilla sin IA.

### La memoria es tuya

En la beta con cuenta, el organismo vivirá en el servidor de 9xADN y podremos leer su registro. Podrás llevártelo en un archivo cuando quieras: aún lo estamos construyendo, y no abriremos sin eso.

El alta con cuenta aún no está abierta. Cuando abra: cuentas con verificación en dos pasos (2FA) y recuperación de la contraseña desde el primer día.

### Fuentes públicas, tratadas con respeto

El organismo solo consultará Wikidata y Wikipedia. Dirá quién es en cada petición, con un contacto del proyecto, y nunca pasará de 60 peticiones por ciclo. Cada hallazgo lleva la fuente y la licencia.

El conector, en construcción, se negará a conectar con cualquier otro servidor, y una prueba lo comprobará.

### La arquitectura se vigila sola

Si alguien hace que el núcleo importe red, disco o reloj, una prueba automática falla. Cada cambio pasa por pruebas con detección de carreras, pruebas con datos aleatorios, un navegador real y revisión de vulnerabilidades de dependencias.

arch_test.go, go test -race, fuzzing, Playwright y govulncheck en cada cambio.

## El stack, de arriba abajo

El mismo núcleo en Go corre en tres sitios: en el móvil (compilado a WebAssembly), en el servidor de pruebas y en el laboratorio de simulación. Pocos componentes, y ninguno que no tenga un uso hoy.

### Dónde vive el organismo

Las tres puertas de entrada al mismo núcleo

App web instalable (PWA)React 19 + TypeScriptService worker, funciona sin conexiónServidor diario (CLI)Lab de simulación

### Núcleo y casos de uso

Go puro, sin red, disco ni reloj

GoGo → WebAssemblyreglas versionadasdesempate con semilla (PCG)reproducción del registro

### Memoria y copia

En el servidor de 9xADN o, en la beta sin cuenta, en tu navegador

IndexedDB (navegador)ficheros locales (servidor)WebCrypto AES-256-GCMcopia .9x.9x v2 por bloques

### Fuentes del mundo

Datos públicos y abiertos

Wikidata (CC0)Wikipedia (CC BY-SA)grafo sintético de pruebasIA opcional y sustituible

### Servidor de la prueba

Para el primer organismo real, durante la prueba de diciembre

VPS en la UE (Estrasburgo)Ubuntu 26.04 LTSsystemd aisladosolo SSH con clavecortafuegos cerrado de entrada

Las piezas con borde discontinuo están en construcción o previstas. Desde el 21/12, el primer organismo lee GitHub desde este servidor, solo en lectura. El servidor también publica la app, en app.9xadn.com.

Basado en el código y los documentos técnicos del repositorio de 9xADN (motor de exploración, arquitectura hexagonal, despliegue en el servidor y diseño de la app), en diciembre de 2026. Las cifras del Lab son de datos sintéticos y muestran capacidad técnica, no valor para las personas.

---
Beta con cuenta: te aviso cuando abra https://9xadn.com/es/como-funciona/#llista · hola@9xadn.com
