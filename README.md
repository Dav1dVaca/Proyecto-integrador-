# VARGA Chat – Plataforma Empresarial Distribuida

Proyecto Integrador de Tercer Semestre de Ingeniería en Sistemas de Información (UIDE).  
Sistema interno de mensajería, control de acceso y red entre dos sedes para la organización **VARGA Solutions**.

## 1. Descripción del Sistema

VARGA Chat es una aplicación cliente-servidor desarrollada en Go para resolver los problemas de comunicación, fuga de datos importantes y pérdida de historial entre la sede matriz (Quito) y la sucursal (Cuenca) de VARGA Solutions S.A.

El sistema tiene dos partes que trabajan juntas:

* **`app-go/`**: chat cliente-servidor sobre sockets TCP cifrados con TLS. Aplica Programación Orientada a Objetos (structs, constructores, getters y setters, composición, interfaces y manejo de errores) y envía los datos en formato JSON.
* **`auth-service/`**: servicio de autenticación en FastAPI (Python). Guarda los usuarios en SQLite con contraseñas cifradas con bcrypt, devuelve el rol del usuario y bloquea un usuario por un minuto después de 5 intentos fallidos.

El servidor de Go consulta al servicio FastAPI cada vez que alguien inicia sesión, por lo que la contraseña nunca se guarda en Go.

## 2. Integrantes del Equipo y Contribuciones

| Integrante | Responsabilidades y Contribuciones |
| :--- | :--- |
| **Josue Ramírez** | Modelos POO (`internal/models`), validaciones, interfaz `Autenticador` y conexión con FastAPI, diseño de seguridad y plan de pruebas de seguridad. |
| **David Vaca** | Almacenamiento en memoria (`internal/storage`), lógica del servicio de chat (`internal/services`) y cliente en Go (`cmd/client`). |
| **Adrian Garcia** | Manejador de red TCP (`internal/handlers`), protocolo JSON (`internal/protocolo`), servidor en Go (`cmd/server`) y diseño de red entre sedes. |

## 3. Estado del Proyecto

### Completado
- [x] Descripción del problema entre Quito y Cuenca y justificación tecnológica.
- [x] Requisitos funcionales y de seguridad, casos de uso y matriz de trazabilidad.
- [x] Diseño de seguridad: flujo de autenticación, matriz de autorización por roles, protección de credenciales, controles y plan de pruebas.
- [x] Prototipo cliente-servidor en Go con IP y puerto configurables.
- [x] Protocolo de aplicación en JSON con los comandos `LOGIN`, `ENVIAR`, `HISTORIAL`, `BORRAR` y `SALIR`.
- [x] Integración con el servicio de autenticación FastAPI (SQLite y contraseñas con bcrypt).
- [x] Control de acceso por rol: solo el `Administrador` puede borrar el historial.
- [x] Límite de intentos de inicio de sesión, máximo de conexiones simultáneas y cierre por inactividad.
- [x] Contraseña oculta al escribirla en el cliente.
- [x] Comunicación cifrada con TLS entre el cliente y el servidor.
- [x] Sesión ligada a cada conexión y registro de usuarios protegido.
- [x] Programa de medición de tiempos de respuesta (genera un archivo CSV).

### Pendiente
- [ ] Pruebas de comunicación sobre la topología de red entre Quito y Cuenca (VLAN, OSPF y NAT).
- [ ] Toma de mediciones entre sedes, análisis estadístico y encuesta de usabilidad.

## 4. Estructura del Repositorio

```text
Proyecto-integrador-/
├── app-go/                         # Chat cliente-servidor en Go
│   ├── cmd/
│   │   ├── client/main.go          # Programa del cliente
│   │   ├── server/main.go          # Programa del servidor
│   │   └── medicion/main.go        # Medición de tiempos de respuesta
│   ├── internal/
│   │   ├── models/models.go        # Structs Persona, Usuario y Mensaje
│   │   ├── services/
│   │   │   ├── services.go         # Reglas del chat y control por rol
│   │   │   └── autenticacion.go    # Interfaz Autenticador y conexión con FastAPI
│   │   ├── protocolo/protocolo.go  # Structs Solicitud y Respuesta (JSON)
│   │   ├── handlers/handlers.go    # Atención de cada cliente conectado
│   │   └── storage/storage.go      # Almacenamiento en memoria (map y slice)
│   ├── data/usuarios.txt           # Usuarios de prueba
│   ├── go.mod
│   ├── go.sum
│   └── README.md                   # Manual detallado del chat en Go
├── auth-service/                   # Servicio de autenticación en FastAPI
│   ├── main.py
│   └── requirements.txt
├── .gitignore                      # Excluye la base de datos y archivos temporales
├── LICENSE                         # Licencia MIT
└── README.md                       # Descripción general del proyecto
```

## 5. Ejecución Rápida

Se necesitan tres terminales, abiertas en este orden. Los detalles completos y el registro de usuarios están en [`app-go/README.md`](./app-go/README.md).

1. **Servicio de autenticación** (Terminal 1):
   ```bash
   cd auth-service
   pip install -r requirements.txt
   uvicorn main:app --port 8000
   ```
2. **Servidor de chat** (Terminal 2). Solo la primera vez se genera el certificado TLS:
   ```bash
   cd app-go
   openssl req -x509 -newkey rsa:2048 -nodes -keyout servidor.key -out servidor.crt -days 365 -subj "/CN=varga-chat" -addext "subjectAltName=DNS:varga-chat"
   go run ./cmd/server
   ```
3. **Cliente** (Terminal 3):
   ```bash
   cd app-go
   go run ./cmd/client
   ```
   *Valores por defecto:* servidor `127.0.0.1:9000` y FastAPI `127.0.0.1:8000`.  
   *Usuarios de prueba:* `josue` (Administrador), `david` (Desarrollo) y `adrian` (Soporte).

## 6. Licencia

Este proyecto se distribuye bajo la **Licencia MIT**. Consulta el archivo [`LICENSE`](./LICENSE).

## 7. Créditos y Declaración del Uso de Herramientas de IA

* **Créditos Académicos:** Proyecto desarrollado para las asignaturas de *Programación Orientada a Objetos*, *Fundamentos de la Seguridad de los Sistemas* y *Tecnologías de Comunicación de Información en Red* del Tercer Semestre de Ingeniería en Sistemas de Información en la Universidad Internacional del Ecuador (UIDE).
* **Librerías de terceros:** `golang.org/x/term` (BSD-3-Clause) en el cliente de Go; `fastapi`, `uvicorn` y `bcrypt` en el servicio de autenticación.
* **Declaración del uso de herramientas de Inteligencia Artificial:** Durante el desarrollo se emplearon herramientas de inteligencia artificial como apoyo de consulta para organizar el repositorio, revisar buenas prácticas en Go y dar formato a la documentación. Todo el código fuente, validaciones y pruebas fueron implementados, verificados y comprendidos por los miembros del equipo.