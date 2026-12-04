# Prototipo Funcional - VARGA Chat (Go)

## 1. Descripción de la Aplicación
VARGA Chat es una aplicación de mensajería empresarial cliente-servidor desarrollada en Go para la organización VARGA Solutions. Permite la comunicación interna entre las sedes de Quito (Matriz) y Cuenca (Sucursal). Aplica Programación Orientada a Objetos (structs, constructores, getters y setters, composición, interfaces y manejo de errores) y se integra con el servicio de autenticación desarrollado en FastAPI (`auth-service`).

## 2. Funcionalidades Implementadas
* Configuración de IP y puerto en el servidor y en el cliente, y de la dirección del servicio FastAPI en el servidor.
* Inicio de sesión con usuario y contraseña validados por el servicio FastAPI (la contraseña nunca se guarda en Go y no se muestra en pantalla al escribirla).
* Envío de mensajes de texto entre sedes a través de sockets TCP.
* Consulta del historial de conversaciones (solo con sesión activa).
* Borrado del historial permitido únicamente al rol `Administrador`.
* Cierre de sesión.
* Sesión ligada a cada conexión: después del inicio de sesión el servidor usa la cuenta de esa conexión, no permite iniciar sesión dos veces con el mismo usuario y cierra la sesión si el cliente se desconecta.
* Validación de entradas (usuario inexistente, contraseña o mensaje vacío, opción no válida, solicitud que no es JSON válido) y manejo de errores con `errors.New`, sin uso de `panic`.
* Serialización y deserialización de los datos transmitidos en formato JSON.
* Comunicación cifrada entre el cliente y el servidor con TLS (`crypto/tls`).
* Programa de medición de tiempos de respuesta que guarda los resultados en un archivo CSV para el análisis estadístico.

## 3. Requisitos de Software y Versión de Go
* **Sistema Operativo:** Windows, Linux, macOS o GitHub Codespaces.
* **Versión de Go:** Go 1.22 o superior.
* **Librerías de Go:** la librería estándar (`fmt`, `net`, `os`, `errors`, `net/http`, `encoding/json`, `io/ioutil`, `strings`, `sync/atomic`, `time`, `crypto/tls`, `crypto/x509`) y una librería oficial del proyecto Go: `golang.org/x/term` (v0.27.0), que el cliente usa para que la contraseña no se vea en pantalla al escribirla. Go la descarga automáticamente la primera vez que se ejecuta `go run` o `go build` (requiere conexión a Internet).
* **Servicio de autenticación:** Python 3 con `fastapi`, `uvicorn` y `bcrypt` (ver `auth-service/requirements.txt`).
* **Certificado TLS:** `openssl` (viene instalado en Linux, macOS y GitHub Codespaces).

## 4. Instrucciones de Instalación
1. Clonar el repositorio o abrirlo en GitHub Codespaces:
   ```bash
   git clone https://github.com/Dav1dVaca/Proyecto-integrador-.git
   cd Proyecto-integrador-
   ```
2. Instalar las librerías del servicio de autenticación:
   ```bash
   cd auth-service
   pip install -r requirements.txt
   ```

## 5. Instrucciones para Iniciar el Servidor
**Solo la primera vez, generar el certificado TLS** dentro de `app-go`:
```bash
cd app-go
openssl req -x509 -newkey rsa:2048 -nodes -keyout servidor.key -out servidor.crt -days 365 -subj "/CN=varga-chat" -addext "subjectAltName=DNS:varga-chat"
```
Se crean dos archivos: `servidor.key` (clave privada, solo la usa el servidor) y `servidor.crt` (certificado público, lo usan el servidor, el cliente y el programa de medición). Ninguno se sube al repositorio.

Se necesitan tres terminales y deben abrirse en este orden.

**Terminal 1 – Servicio de autenticación (FastAPI):**
```bash
cd auth-service
uvicorn main:app --port 8000
```
Solo la primera vez, registrar los usuarios de prueba desde otra terminal (cada equipo define sus propias contraseñas; no se publican en el repositorio):
```bash
curl -X POST localhost:8000/registro -H "Content-Type: application/json" -d '{"usuario":"josue","rol":"Administrador","clave":"CLAVE_JOSUE"}'
curl -X POST localhost:8000/registro -H "Content-Type: application/json" -d '{"usuario":"david","rol":"Desarrollo","clave":"CLAVE_DAVID"}'
curl -X POST localhost:8000/registro -H "Content-Type: application/json" -d '{"usuario":"adrian","rol":"Soporte","clave":"CLAVE_ADRIAN"}'
```

**Terminal 2 – Servidor de chat (Go):**
```bash
cd app-go
go run ./cmd/server
```
* El programa pide la IP, el puerto y la dirección de FastAPI. Presione `Enter` para usar los valores por defecto (`127.0.0.1`, `9000` y `127.0.0.1:8000`).

**Despliegue en la red de las sedes:** FastAPI y el servidor de chat se ejecutan en el mismo equipo de la VLAN de servidores, así la contraseña que el servidor envía a FastAPI nunca sale de ese equipo. FastAPI se inicia igual (`uvicorn main:app --port 8000`, solo escucha en `127.0.0.1`) y en el servidor de chat se ingresa como IP la dirección del equipo en la VLAN de servidores. El archivo `servidor.crt` se copia a la carpeta `app-go` de cada equipo cliente.

## 6. Instrucciones para Ejecutar el Cliente
**Terminal 3 – Cliente (Go):**
```bash
cd app-go
go run ./cmd/client
```
* Ingrese la IP y el puerto del servidor (o `Enter` para `127.0.0.1:9000`), luego el usuario y la contraseña registrada en FastAPI.
* El cliente necesita el archivo `servidor.crt` en la carpeta `app-go`; con él comprueba que se conecta al servidor verdadero.

### Medición de tiempos de respuesta
Para el análisis estadístico (RNF-01) se usa un programa aparte que inicia sesión, envía la cantidad de solicitudes `ENVIAR` y `HISTORIAL` indicada y guarda el tiempo de cada respuesta en `mediciones.csv` (columnas `numero,sede,comando,milisegundos,correcto`):
```bash
cd app-go
go run ./cmd/medicion
```
El programa pide la IP y el puerto del servidor, la sede desde donde se mide, la cantidad de repeticiones, el usuario y la contraseña. Se puede repetir desde cada sede o VLAN para comparar los resultados.

## 7. Dirección IP, Puerto y Parámetros Configurables
* **IP del servidor por defecto:** `127.0.0.1`.
* **Puerto del servidor por defecto:** `9000`.
* **Dirección de FastAPI por defecto:** `127.0.0.1:8000`.
* **Máximo de conexiones simultáneas:** 20 (si se supera, el servidor responde `ERROR: servidor lleno, intente mas tarde`).
* **Tiempo máximo de inactividad:** 5 minutos sin enviar nada; después el servidor cierra la conexión con `ERROR: conexion cerrada por inactividad o solicitud no valida`.
* Estos dos valores se cambian en `cmd/server/main.go`, en la línea `handlers.NuevoManejadorRed(servicio, 20, 5*time.Minute)`.
* **Comunicación cliente-servidor:** TCP cifrado con TLS (`tls.Listen` y `tls.Dial`) con mensajes en JSON (`encoding/json`). El cliente envía una `Solicitud` y el servidor contesta con una `Respuesta`, ambas definidas en `internal/protocolo`:
  ```json
  {"comando":"LOGIN","cuenta":"david","dato":"<clave>"}
  {"correcto":true,"mensaje":"Bienvenido David_Vaca (Quito)"}
  ```
  Comandos: `LOGIN` (cuenta y dato = contraseña), `ENVIAR` (dato = texto del mensaje), `HISTORIAL`, `BORRAR` y `SALIR`. Después del `LOGIN` el servidor recuerda la cuenta de esa conexión, por eso los demás comandos no necesitan enviarla.
* **Comunicación servidor-FastAPI:** HTTP `POST /login` con datos en JSON (`net/http` y `encoding/json`).

## 8. Datos y Archivos de Prueba
Los nombres y sedes de los usuarios están en `data/usuarios.txt`. Los roles y contraseñas los administra el servicio FastAPI.

**Escenarios de prueba recomendados:**
1. **Contraseña incorrecta:** iniciar sesión con `adrian` y una contraseña errónea → `ERROR: credenciales invalidas`.
2. **Inicio de sesión válido:** `adrian` con su contraseña → mensaje de bienvenida con su sede.
3. **Mensaje vacío:** opción `1` y `Enter` sin texto → `ERROR: el mensaje no puede estar vacio`.
4. **Envío e historial:** enviar un mensaje con la opción `1` y consultarlo con la opción `2`.
5. **Acceso denegado:** con `adrian` (Soporte), opción `4` → `ERROR: acceso denegado para su rol`.
6. **Acceso permitido:** con `josue` (Administrador), opción `4` → `OK: Historial borrado`.
7. **Límite de intentos:** 6 contraseñas incorrectas seguidas para el mismo usuario → `ERROR: demasiados intentos fallidos, espere un minuto`; los demás usuarios pueden seguir entrando.
8. **Servicio caído:** con FastAPI apagado → `ERROR: el servicio de autenticacion no responde`.
9. **Sesión duplicada:** con `david` conectado en un cliente, iniciar sesión con `david` desde otro cliente → `ERROR: el usuario ya tiene una sesion activa`.
10. **Canal cifrado:** conectarse al puerto 9000 con `nc` (sin TLS) → el servidor no responde; capturar el tráfico con `tcpdump` → la contraseña y los mensajes no se pueden leer.
11. **Registro protegido:** intentar registrar un usuario desde otro equipo de la red → `El registro solo se permite desde el servidor de autenticacion` (403); con un rol que no existe → `Rol no valido`; con una clave de menos de 8 caracteres → rechazado.

## 9. Estructura de Carpetas
```text
app-go/
├── cmd/
│   ├── client/
│   │   └── main.go             # Cliente con menú interactivo y contraseña oculta
│   ├── server/
│   │   └── main.go             # Servidor TCP concurrente
│   └── medicion/
│       └── main.go             # Medición de tiempos de respuesta (genera mediciones.csv)
├── internal/
│   ├── models/
│   │   └── models.go           # Structs Persona, Usuario y Mensaje con constructores, getters y setters
│   ├── services/
│   │   ├── services.go         # ServicioChat con las reglas del chat y control por rol
│   │   └── autenticacion.go    # Interfaz Autenticador y conexión con FastAPI
│   ├── protocolo/
│   │   └── protocolo.go        # Structs Solicitud y Respuesta que viajan en JSON
│   ├── handlers/
│   │   └── handlers.go         # ManejadorRed: comandos del cliente, tope de conexiones e inactividad
│   └── storage/
│       └── storage.go          # Almacenamiento en memoria (map y slice)
├── data/
│   └── usuarios.txt            # Usuarios de prueba
├── go.mod
├── go.sum
├── servidor.crt / servidor.key # Certificado TLS (se generan localmente, no se suben)
└── README.md
```

## 10. Limitaciones Conocidas
* **Mensajes en memoria:** los mensajes se guardan en un `slice`; si el servidor se apaga, el historial se reinicia.
* **Usuarios en dos lugares:** los nombres y sedes están en Go y las contraseñas y roles en FastAPI, por lo que un usuario nuevo debe agregarse en ambos.
* **Acceso simultáneo:** varios clientes comparten el mismo `map` y `slice` sin mecanismo de bloqueo; es suficiente para las pruebas del prototipo.

## 11. Autores y Contribuciones
* **Josue Ramírez:** Implementación de modelos POO (`Persona`, `Usuario`, `Mensaje`), constructores, encapsulamiento, validaciones de entrada, interfaz `Autenticador` y conexión con el servicio FastAPI.
* **David Vaca:** Implementación del almacenamiento en memoria (`Almacenamiento`), lógica del servicio (`ServicioChat`) y cliente interactivo.
* **Adrian Garcia:** Implementación del manejador de red TCP (`ManejadorRed`), protocolo JSON entre cliente y servidor, servidor concurrente y pruebas de comunicación.

## 12. Créditos, Licencia y Declaración de Uso de IA
* **Licencia:** Proyecto distribuido bajo la **Licencia MIT** (consultar el archivo `LICENSE` en la raíz del repositorio).
* **Créditos:** Universidad Internacional del Ecuador (UIDE) - Facultad de Ingenierías y Ciencias Aplicadas - Carrera de Ingeniería en Sistemas de Información.
* **Librerías de terceros:** `golang.org/x/term` (The Go Authors, licencia BSD-3-Clause), usada para leer la contraseña sin mostrarla en pantalla.
* **Declaración del uso de herramientas de Inteligencia Artificial:** Se utilizó herramientas de inteligencia artificial como apoyo para la organización modular de paquetes, consulta de sintaxis básica en Go y formato de documentación. Todo el código fue revisado, probado y explicado por los integrantes del equipo.