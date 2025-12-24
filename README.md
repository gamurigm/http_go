# HTTP Go Project

Este proyecto es parte de un curso para entender las bases de HTTP, TCP y UDP utilizando Go.

## Logros y Funcionalidades Implementadas

### 1. Lectura de Mensajes en Chunks
Se implementó una lógica para leer archivos (y posteriormente conexiones) en trozos de 8 bytes, acumulando los datos hasta completar líneas completas.

### 2. Paquete `reader`
Se creó un paquete reutilizable para manejar la lectura de líneas a través de canales:
- `GetLinesChannel(f io.ReadCloser) <-chan string`: Lee de un `io.ReadCloser` en goroutines y envía líneas completas por un canal.
- `StreamMessages(r io.Reader, w io.Writer) error`: Utilidad para imprimir mensajes con el prefijo `read: `.

### 3. TCP Listener (`cmd/tcplistener`)
Un servidor TCP que escucha en el puerto `:42069`.
- Acepta conexiones.
- Utiliza el paquete `reader` para procesar la entrada línea por línea.
- Imprime las líneas recibidas en la consola.
- Se utilizó con éxito para capturar peticiones HTTP crudas de `curl`.

### 4. UDP Sender (`cmd/udpsender`)
Un cliente UDP que envía mensajes a `localhost:42069`.
- Permite al usuario escribir mensajes en la consola y enviarlos vía UDP.
- Demuestra la naturaleza "sin conexión" de UDP (no falla si el receptor no está escuchando).

### 6. Captura de Peticiones HTTP POST
Se capturó con éxito una petición HTTP POST con cuerpo JSON:
```http
POST /coffee HTTP/1.1
Host: localhost:42069
User-Agent: curl/7.81.0
Accept: */*
Content-Type: application/json
Content-Length: 22

{"flavor":"dark mode"}
```
Se observó que el cuerpo de la petición se recibe y muestra correctamente una vez que la conexión se cierra o se recibe suficiente data, ya que no necesariamente termina en un salto de línea.

### 7. Estructura de un Mensaje HTTP
A través de las capturas, se identificaron las cuatro partes fundamentales de un mensaje HTTP (tanto para peticiones como para respuestas):

1.  **start-line CRLF**: La línea de solicitud (ej. `GET /coffee HTTP/1.1`).
2.  **\*( field-line CRLF )**: Cero o más líneas de cabeceras (Headers) como pares clave-valor.
3.  **CRLF**: Una línea en blanco que separa las cabeceras del cuerpo.
4.  **[ message-body ]**: El cuerpo del mensaje (opcional), como el JSON enviado en la petición POST.

### 8. Paquete `request` y Pruebas con `testify`
Se ha iniciado la creación del paquete `internal/request` para parsear peticiones HTTP.
- Se adoptó una estrategia de pruebas procedimentales y declarativas utilizando la librería `testify`.
- Se configuró el entorno de pruebas para evitar la complejidad de los "table-driven tests" en favor de una mayor legibilidad y simplicidad.
- Dependencia añadida: `github.com/stretchr/testify/assert`.

### 9. Parser de la Línea de Solicitud (Request-Line)
Se implementó el primer componente del parser HTTP: la línea de solicitud.
- **Estructuras**: Se definieron `Request` y `RequestLine` para almacenar los datos estructurados.
- **Lógica de Parsing**:
    - `RequestFromReader(io.Reader)`: Lee el contenido completo y extrae la primera línea.
    - `parseRequestLine(string)`: Valida y divide la línea en `Method`, `RequestTarget` y `HttpVersion`.
- **Validaciones**:
    - El método debe ser puramente alfabético y en mayúsculas.
    - La versión debe seguir el formato `HTTP/1.1`.
    - La línea debe contener exactamente 3 partes separadas por espacios.
- **Pruebas**: Se añadieron casos de prueba para peticiones válidas (GET, POST con rutas) y errores (versiones no soportadas, métodos mal formados, etc.).

### 10. Integración del Parser en el Servidor TCP
Se actualizó el servidor `tcplistener` para utilizar el nuevo parser HTTP.
- Se eliminó la lógica antigua basada en líneas de texto plano.
- El servidor ahora utiliza `request.RequestFromReader(conn)` para procesar la entrada.
- Al recibir una petición válida, imprime la información estructurada de la línea de solicitud:
    ```text
    Request line:
    - Method: GET
    - Target: /prime/agen
    - Version: 1.1
    ```
- Se actualizaron las pruebas de integración (CLI tests) para validar este nuevo comportamiento enviando peticiones HTTP reales.

### 11. Parser de Cabeceras (Headers)
Se creó un nuevo paquete `internal/headers` para manejar el parsing de las cabeceras HTTP (field-lines).
- **Tipo `Headers`**: Un mapa `map[string]string` para almacenar los pares clave-valor.
- **Insensibilidad a Mayúsculas**: Las claves se convierten automáticamente a minúsculas para cumplir con el estándar HTTP.
- **Múltiples Valores**: Si una cabecera aparece varias veces, los valores se concatenan en una sola cadena separados por comas (ej. `Set-Person: v1, v2`).
- **Validación de Caracteres**: Se implementó la validación de `token` según RFC 9110 (solo caracteres permitidos en `tchar`).
- **Método `Parse`**:
    - Procesa los datos byte a byte buscando la secuencia `\r\n`.
    - Valida la sintaxis de las cabeceras: `field-name ":" OWS field-value OWS`.
    - **Regla Crítica**: No se permiten espacios entre el nombre del campo y los dos puntos (`Host :` es inválido).
    - Soporta espacios en blanco opcionales (OWS) antes y después del valor.
    - Detecta el final de las cabeceras cuando encuentra una línea vacía (`\r\n`).
- **Integración en `Request`**:
    - Se actualizó la máquina de estados del parser para incluir `stateParsingHeaders`.
    - Se refactorizó el método `parse` para usar `parseSingle`, permitiendo procesar múltiples cabeceras en un solo fragmento de datos.
- **Pruebas**: Se implementaron tests para casos válidos, con espacios extra, múltiples cabeceras, insensibilidad a mayúsculas, concatenación de valores y errores por caracteres inválidos.

### 12. Máquina de Estados y Streaming
Se implementó un parser basado en estados para manejar la naturaleza fragmentada de TCP.
- **Estados**: `stateInitialized`, `stateParsingHeaders`, `stateDone`.
- **Buffer Interno**: El parser mantiene un buffer para acumular datos hasta que se completa una unidad lógica (línea de solicitud o cabecera).
- **Robustez**: Capaz de procesar peticiones incluso si se reciben byte a byte, garantizando que no se pierda información entre lecturas.

### 13. Verificación en Vivo de Cabeceras
Se actualizó el servidor `tcplistener` para imprimir tanto la línea de solicitud como todas las cabeceras recibidas.
- Al ejecutar `curl http://localhost:42069/use-neovim-btw`, el servidor ahora muestra:
    ```text
    Request line:
    - Method: GET
    - Target: /use-neovim-btw
    - Version: 1.1
    Headers:
    - host: localhost:42069
    - user-agent: curl/7.81.0
    - accept: */*
    ```

### 14. Parser del Cuerpo (Body)
Se implementó el parsing del cuerpo del mensaje HTTP.
- **Campo `Body`**: Se añadió un campo `[]byte` a la estructura `Request`.
- **Estado `stateParsingBody`**: Nueva fase en la máquina de estados.
- **Validación de `Content-Length`**:
    - Si no hay cabecera `Content-Length`, el parser termina después de las cabeceras.
    - Si existe, el parser acumula bytes en `Body` hasta alcanzar la longitud especificada.
    - **Errores**: Se retorna un error si el cuerpo recibido es más largo que lo reportado en `Content-Length` o si la conexión se cierra antes de completar la lectura.

### 15. Arquitectura de Handler y Response Writer
Se refactorizó el servidor para proporcionar una API más flexible y profesional, similar a la de la biblioteca estándar de Go.
- **`response.Writer`**: Una estructura que encapsula la escritura de respuestas HTTP.
    - Implementa una máquina de estados interna para garantizar que la línea de estado, las cabeceras y el cuerpo se escriban en el orden correcto (RFC 9112).
    - Métodos: `WriteStatusLine`, `WriteHeaders`, `WriteBody`.
- **Nuevo Tipo `Handler`**: `func(w *response.Writer, req *request.Request)`.
- **Control Total**: Los handlers ahora tienen control total sobre el código de estado, las cabeceras (incluyendo `Content-Type`) y el cuerpo de la respuesta.
- **Soporte HTML**: Se actualizó el servidor de ejemplo para responder con plantillas HTML personalizadas para diferentes rutas y estados de error.

### 16. Enrutador (Router)
Se implementó un enrutador modular para gestionar múltiples rutas y métodos HTTP.
- **`router.Router`**: Permite registrar handlers para combinaciones específicas de método (GET, POST, etc.) y ruta.
- **Soporte de Prefijos**: El enrutador ahora soporta coincidencia por prefijo para rutas que terminan en `/`, permitiendo la creación de proxies y manejadores de sub-rutas.
- **Manejo de Errores**:
    - **404 Not Found**: Retornado automáticamente si la ruta no existe.
    - **405 Method Not Allowed**: Retornado si la ruta existe pero no para el método solicitado.

### 17. Respuestas Fragmentadas (Chunked Transfer Encoding)
Se añadió soporte para `Transfer-Encoding: chunked`, permitiendo enviar respuestas de tamaño desconocido en tiempo real.
- **Nuevos Métodos en `Writer`**:
    - `WriteChunkedBody(p []byte)`: Escribe un fragmento con su tamaño en hexadecimal.
    - `WriteChunkedBodyDone()`: Envía el fragmento final de tamaño cero.
    - `WriteTrailers(h headers.Headers)`: Permite enviar cabeceras adicionales (Trailers) después del cuerpo fragmentado.
- **Proxy HTTP con Trailers**: El manejador `/httpbin/` ahora calcula el hash SHA256 y la longitud total del cuerpo en tiempo real, enviándolos como trailers (`X-Content-SHA256` y `X-Content-Length`) al finalizar la transmisión.

### 18. Datos Binarios (Video)
Se demostró la capacidad del servidor para servir contenido binario.
- **Endpoint `/video`**: Sirve un archivo de video MP4 (`assets/vim.mp4`).
- **Cabecera `Content-Type`**: Se utiliza `video/mp4` para que el navegador identifique y reproduzca el video correctamente.

## Cómo ejecutar

### TCP Listener
```bash
go run ./cmd/tcplistener
```

### UDP Sender
```bash
go run ./cmd/udpsender
```

### Ejecutar Pruebas
```bash
go test ./... -v
```
go run ./cmd/tcplistener
```

### UDP Sender
```bash
go run ./cmd/udpsender
```

### Ejecutar Pruebas
```bash
go test ./... -v
```

## Captura de HTTP
Se capturó con éxito una petición HTTP básica:
```http
GET /coffee HTTP/1.1
Host: localhost:42069
User-Agent: curl/7.81.0
Accept: */*
```
