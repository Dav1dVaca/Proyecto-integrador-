package handlers

import (
	"chat/internal/protocolo"
	"chat/internal/services"
	"encoding/json"
	"net"
	"sync/atomic"
	"time"
)

type ManejadorRed struct {
	servicio          *services.ServicioChat
	conexionesActivas int64
	maximoConexiones  int64
	tiempoInactividad time.Duration
}

func NuevoManejadorRed(servicio *services.ServicioChat, maximoConexiones int64, tiempoInactividad time.Duration) *ManejadorRed {
	return &ManejadorRed{
		servicio:          servicio,
		conexionesActivas: 0,
		maximoConexiones:  maximoConexiones,
		tiempoInactividad: tiempoInactividad,
	}
}

func respuestaCorrecta(mensaje string) protocolo.Respuesta {
	return protocolo.Respuesta{Correcto: true, Mensaje: mensaje}
}

func respuestaError(err error) protocolo.Respuesta {
	return protocolo.Respuesta{Correcto: false, Mensaje: err.Error()}
}

func (manejador *ManejadorRed) procesarSolicitud(solicitud protocolo.Solicitud, cuentaConectada string) protocolo.Respuesta {
	if solicitud.Comando != "LOGIN" && cuentaConectada == "" {
		return protocolo.Respuesta{Correcto: false, Mensaje: "debe iniciar sesion primero"}
	}

	switch solicitud.Comando {
	case "LOGIN":
		if cuentaConectada != "" {
			return protocolo.Respuesta{Correcto: false, Mensaje: "ya existe una sesion en esta conexion"}
		}
		usuarioConectado, err := manejador.servicio.IniciarSesion(solicitud.Cuenta, solicitud.Dato)
		if err != nil {
			return respuestaError(err)
		}
		return respuestaCorrecta("Bienvenido " + usuarioConectado.ObtenerNombre() + " (" + usuarioConectado.ObtenerSede() + ")")
	case "ENVIAR":
		mensajeEnviado, err := manejador.servicio.EnviarMensaje(cuentaConectada, solicitud.Dato)
		if err != nil {
			return respuestaError(err)
		}
		return respuestaCorrecta(mensajeEnviado.Mostrar())
	case "HISTORIAL":
		historial, err := manejador.servicio.ConsultarHistorial(cuentaConectada)
		if err != nil {
			return respuestaError(err)
		}
		return respuestaCorrecta(historial)
	case "BORRAR":
		err := manejador.servicio.BorrarHistorial(cuentaConectada)
		if err != nil {
			return respuestaError(err)
		}
		return respuestaCorrecta("Historial borrado")
	case "SALIR":
		err := manejador.servicio.CerrarSesion(cuentaConectada)
		if err != nil {
			return respuestaError(err)
		}
		return respuestaCorrecta("Sesion cerrada")
	default:
		return protocolo.Respuesta{Correcto: false, Mensaje: "Opcion no valida"}
	}
}

func (manejador *ManejadorRed) AtenderCliente(conexion net.Conn) {
	defer conexion.Close()
	lector := json.NewDecoder(conexion)
	escritor := json.NewEncoder(conexion)

	if atomic.LoadInt64(&manejador.conexionesActivas) >= manejador.maximoConexiones {
		escritor.Encode(protocolo.Respuesta{Correcto: false, Mensaje: "servidor lleno, intente mas tarde"})
		return
	}
	atomic.AddInt64(&manejador.conexionesActivas, 1)
	defer atomic.AddInt64(&manejador.conexionesActivas, -1)

	cuentaConectada := ""

	for {
		conexion.SetReadDeadline(time.Now().Add(manejador.tiempoInactividad))
		var solicitud protocolo.Solicitud
		err := lector.Decode(&solicitud)
		if err != nil {
			escritor.Encode(protocolo.Respuesta{Correcto: false, Mensaje: "conexion cerrada por inactividad o solicitud no valida"})
			break
		}

		respuesta := manejador.procesarSolicitud(solicitud, cuentaConectada)
		if respuesta.Correcto && solicitud.Comando == "LOGIN" {
			cuentaConectada = solicitud.Cuenta
		}
		if respuesta.Correcto && solicitud.Comando == "SALIR" {
			cuentaConectada = ""
		}

		err = escritor.Encode(respuesta)
		if err != nil {
			break
		}
	}

	if cuentaConectada != "" {
		manejador.servicio.CerrarSesion(cuentaConectada)
	}
}
