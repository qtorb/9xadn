# ADR 01 · Identidad independiente del modelo

Decisión para la rama experimental. Tras la recomendación de GTM de explorar un feed dirigido a integradores, el propietario priorizó la experiencia personal para público general y autorizó construir el MVP descrito en la conversación. La validación pendiente es si la persona vuelve por las propuestas y reconoce una trayectoria propia. Mantener el trabajo del observador y la hipótesis de avisos separados. No se ha incorporado código de DeepSeek.

## Contrato v1

Se elige reconstruir el estado desde el diario frente a guardar sólo el último perfil. Permite explicar cambios y exige mantener estables el orden del catálogo y las reglas por versión. Go puro recibe JSON y día UTC explícito, sin reloj ni almacenamiento. cmd/web expone replay mediante WASM. React coordina reloj, generación inicial, IndexedDB y criptografía del navegador. La generación inicial usa un UUID v4 y permite aleatorizar rasgos. Una vez registrados, los mismos datos y día producen el mismo estado.

Life contiene Version 1, ID visible, Name, Born (días UTC desde epoch), DNA (nueve enteros de 0 a 100 en orden de pantalla), Interests (naturaleza, cosmos, mente), Events (Day, Card de 0 a 11 y Action). Máximo 1 MB y 10.000 eventos. No se trunca el diario. Exportar antes de alcanzar el límite. Las acciones registran preferencias declaradas, sin acreditar que el contenido se leyó.

La plasticidad determina el paso de afinidad, de 1 a 5. Explora suma un paso y aumenta curiosidad. Aprofundeix suma dos y aumenta especialización. Guarda suma uno y marca la ficha. Descarta resta un paso y aumenta prudencia. Canvia resta un punto y favorece cambiar de tema. La conservación atenúa el retorno a la afinidad inicial por días transcurridos. La memoria explícita sigue intacta. La prioridad pondera afinidad y especialización, penaliza repeticiones según curiosidad y prudencia y favorece continuidad según persistencia. El día desempata. La eficiencia fija entre 6 y 11 decisiones diarias, una cuota simulada, sin medir CPU. Autonomía cero oculta la sugerencia de portada. Sociabilidad latente.

## Amenazas y límites

- Una identidad por origen. Escritura transaccional con comprobación del estado anterior para evitar pérdidas entre pestañas. El reloj local puede alterar la cuota. No es un control de seguridad.
- El perfil del navegador puede leer el historial en claro. Usar origen dedicado y dispositivo de confianza. El navegador puede desalojar datos. Borrar no elimina copias descargadas.
- Copia binaria 9X01 (ASCII), sal de 16 bytes, IV de 12, texto JSON UTF-8 cifrado con AES-256-GCM y etiqueta final de 16 bytes. Clave derivada con PBKDF2 SHA-256, 600.000 iteraciones. No hay recuperación de frase. Validación y confirmación antes de sustituir. El cifrado no acredita autoría.
- Sólo recursos estáticos propios. Sin API, IA, sensores, ejecución de contenido, cuentas ni sincronización. El service worker almacena la aplicación. Cambiar la clave de caché al cambiar recursos. Métricas opcionales derivadas del diario completo, desactivables, descarga manual agregada. Los retornos D1/D7/D30 indican acciones y null indica día aún no alcanzado. El archivo puede revelar patrones de uso.
- Catálogo editorial de demostración, 12 fichas repetibles. Pendientes revisión de fuentes, ampliación para 30 días, validación de accesibilidad y piloto. Sin conclusiones de utilidad o retención.

## Explicabilidad

«Per què aquesta descoberta?» desglosa el cálculo ganador del núcleo en puntos de afinidad ponderada, continuidad y penalizaciones. El desempate sigue la rotación diaria del catálogo. «Evolució» muestra las decisiones por tema del día UTC actual y los seis anteriores. Las barras se normalizan al tema más frecuente. Son recuentos de actividad que incluyen rechazos. Se reconstruyen desde el diario, sin cambiar el formato de copia ni activar exportaciones.
