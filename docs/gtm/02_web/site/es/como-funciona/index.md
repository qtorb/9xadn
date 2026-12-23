Canonical: https://9xadn.com/es/como-funciona/
Updated: 2026-12-23

# Cómo funciona un organismo por dentro

En el centro hay un núcleo pequeño y previsible que decide. Fuera, todo lo que toca el mundo: las fuentes, la memoria, la copia y, si algún día la hay, la IA. Cada pieza de fuera se puede cambiar o apagar sin que el organismo pierda quién es. Hoy el motor se prueba sobre Wikidata, que es el banco de pruebas. Desde el 21/12, el primer organismo lee proyectos reales de GitHub, solo en lectura.

Arquitectura hexagonal (puertos y adaptadores). El núcleo no sabe de dónde vienen los datos ni dónde se guardan: solo recibe observaciones y devuelve decisiones.

## Un día de un organismo, en siete pasos

Una vez al día el organismo se despierta, mira dónde estaba y elige en qué se fija de los repositorios de GitHub que le has dado. Nadie le dice dónde mirar. Lo que encuentre, o lo que no, queda escrito.

- 1 — ciclo al día, a hora fija — Si el servidor estaba apagado, el ciclo se hace al volver y queda marcado como recuperado.

- 40 — peticiones como máximo por ciclo — Un presupuesto pequeño y fijo: respeta GitHub y obliga al organismo a elegir dónde mira.

- 0 — decisiones tomadas por una IA — Dónde mira y qué propone lo decide el núcleo con reglas escritas. Hoy el organismo funciona sin ningún modelo de IA.

- Se despierta — Un temporizador del sistema lo pone en marcha. El reloj solo lo lee la capa de fuera; el núcleo recibe el día como un dato. — systemd — puerto Reloj

- Recuerda dónde estaba — Lee su registro y lo reproduce desde el principio: qué ha mirado, qué ha propuesto, qué le has respondido y cuánto presupuesto le queda. — puerto Registro — Replay

- Dice qué necesita ver — El núcleo no sale a buscar nada. Dice qué quiere mirar, y la capa de fuera lo lee de la API de GitHub, solo con lecturas: el repositorio, las ejecuciones de CI, los commits, las PR, los issues y las alertas de dependencias. Del texto de los issues solo extrae los nombres de archivos que aparecen. Nunca guarda ese texto, los comentarios ni el código de los cambios. — Need — GitHub API (GET) — puerto Fuente

- Elige dónde mira — Tiene una agenda propia: decide qué vuelve a mirar y qué deja estar. Puntúa los candidatos con unas reglas versionadas que pesan distinto según el criterio inicial de cada organismo. Si hay empate, decide una semilla fija, no el azar del momento. — Step — puerta de calidad — reglas versionadas

- Decide cómo acaba el ciclo — Propuesta — salta uno de los cuatro detectores, con la prueba; como mucho tres por ciclo — Sigue — mira una cosa más, si queda presupuesto — Sin hallazgo — hoy no ha encontrado nada que valga la pena, y lo dice — Fuente fallida — no ha podido consultar la fuente, y lo dice distinto

- Lo escribe en el registro — Añade la decisión y las observaciones que ha usado. Nunca sobrescribe: cada escritura comprueba la versión anterior. Si hay una propuesta, añade qué detector la ha hecho y dónde está, con el enlace a GitHub como prueba. — puerto Registro — puerto Páginas

- Tú das tu opinión — «Sí», «ahora no» o «ruido». La respuesta también va al registro y pesa en los ciclos siguientes. Al día siguiente el organismo vuelve al paso 1.

## Por qué puedes fiarte

La confianza no se pide: se construye con mecanismos que se pueden comprobar. Cada promesa de abajo tiene una pieza de código o una prueba que la vigila.

### Se puede reproducir, byte a byte

Mismo registro, mismas observaciones y misma semilla dan exactamente el mismo recorrido. El registro guarda lo que el organismo vio, así que reproducirlo no necesita red aunque el repositorio haya cambiado.

Una orden de verificación rehace todo el recorrido desde cero y lo compara con el registro.

### Cada propuesta tiene un porqué

Las propuestas salen de cuatro detectores fijos: la CI de la rama principal en rojo un día o más, una alerta de dependencia alta o crítica abierta dos días o más, una PR sin movimiento siete días o más y un issue que cita un fichero que ha cambiado después. Si no salta ninguno, lo dice. La beta en el navegador no puede leer las alertas: hace falta permiso del propietario.

Las reglas y los detectores tienen versión y huella: si cambian, el registro lo sabe.

### La IA no manda

El organismo funciona sin IA. Si algún día la hay, solo redactará el texto de una propuesta a partir de la prueba. Lo que escriba queda marcado como presentación y nunca vuelve al núcleo como hecho.

El puerto de redacción es sustituible y por defecto es una plantilla sin IA.

### La memoria es tuya

En la beta con cuenta, el organismo vivirá en el servidor de 9xADN y podremos leer su registro. Podrás llevártelo en un archivo cuando quieras: aún lo estamos construyendo, y no abriremos sin eso.

El alta con cuenta aún no está abierta. Cuando abra: cuentas con verificación en dos pasos (2FA) y recuperación de la contraseña desde el primer día.

### Solo lee lo que tú le das

El organismo solo lee los repositorios de GitHub de su lista, y solo con lecturas: no escribe, no comenta y no ejecuta nada. Nunca pasa de 40 peticiones por ciclo, y cada propuesta lleva el enlace a su fuente.

Si una fuente no está en la lista de permitidas, el ciclo no la lee.

### La arquitectura se vigila sola

Si alguien hace que el núcleo importe red, disco o reloj, una prueba automática falla. Cada cambio pasa por pruebas con detección de carreras, pruebas con datos aleatorios, un navegador real y revisión de vulnerabilidades de dependencias.

arch_test.go, go test -race, fuzzing, Playwright y govulncheck en cada cambio.

## El stack, de arriba abajo

El mismo núcleo en Go corre en tres sitios: en el navegador (compilado a WebAssembly, es lo que usa la beta), en el servidor de pruebas y en el laboratorio de simulación. Pocos componentes, y ninguno que no tenga un uso hoy.

### Dónde vive el organismo

Las tres puertas de entrada al mismo núcleo

App web instalable (PWA)React 19 + TypeScriptService worker, funciona sin conexiónServidor diario (CLI)Lab de simulación

### Núcleo y casos de uso

Go puro, sin red, disco ni reloj

GoGo → WebAssemblyreglas versionadasdesempate con semilla (PCG)reproducción del registro

### Memoria y copia

En el servidor de 9xADN o, en la beta sin cuenta, en tu navegador

IndexedDB (navegador)ficheros locales (servidor)WebCrypto AES-256-GCMcopia .9x.9x v2 por bloques

### Fuentes

Los repositorios que tú eliges

GitHub, solo lecturabanco de Wikidata (laboratorio)grafo sintético de pruebasIA opcional y sustituible

### Servidor de la prueba

Para el primer organismo real, durante la prueba de diciembre

VPS en la UE (Estrasburgo)Ubuntu 26.04 LTSsystemd aisladosolo SSH con clavecortafuegos cerrado de entrada

Las piezas con borde discontinuo están en construcción o previstas. Desde el 21/12, el primer organismo lee GitHub desde este servidor, solo en lectura. El servidor también publica la app, en app.9xadn.com.

Basado en el código y los documentos técnicos del repositorio de 9xADN (motor de exploración, arquitectura hexagonal, despliegue en el servidor y diseño de la app), en diciembre de 2026. Las cifras del Lab son de datos sintéticos y muestran capacidad técnica, no valor para las personas.

---
Beta con cuenta: te aviso cuando abra https://9xadn.com/es/como-funciona/#llista · hola@9xadn.com
