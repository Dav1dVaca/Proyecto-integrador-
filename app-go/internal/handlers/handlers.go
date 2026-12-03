package handlers

import (
	"chat/internal/services"
	"fmt"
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

func separarSolicitud(solicitud string) (string, string, string) {
	comando := ""
	cuenta := ""
	dato := ""
	parte := 1
	for indice := 0; indice < len(solicitud); indice++ {
		letra := string(solicitud[indice])
		if letra == "|" && parte < 3 {
			parte++
		} else if parte == 1 {
			comando = comando + letra
		} else if parte == 2 {
			cuenta = cuenta + letra
		} else {
			dato = dato + letra
		}
	}
	return comando, cuenta, dato
}

func (manejador *ManejadorRed) procesarSolicitud(comando string, cuenta string, dato string) string {
	switch comando {
	case "LOGIN":
		usuarioConectado, err := manejador.servicio.IniciarSesion(cuenta, dato)
		if err != nil {
			return "ERROR: " + err.Error()
		}
		return "OK: Bienvenido " + usuarioConectado.ObtenerNombre() + " (" + usuarioConectado.ObtenerSede() + ")"
	case "ENVIAR":
		mensajeEnviado, err := manejador.servicio.EnviarMensaje(cuenta, dato)
		if err != nil {
			return "ERROR: " + err.Error()
		}
		return "OK: " + mensajeEnviado.Mostrar()
	case "HISTORIAL":
		historial, err := manejador.servicio.ConsultarHistorial(cuenta)
		if err != nil {
			return "ERROR: " + err.Error()
		}
		return historial
	case "BORRAR":
		err := manejador.servicio.BorrarHistorial(cuenta)
		if err != nil {
			return "ERROR: " + err.Error()
		}
		return "OK: Historial borrado"
	case "SALIR":
		err := manejador.servicio.CerrarSesion(cuenta)
		if err != nil {
			return "ERROR: " + err.Error()
		}
		return "OK: Sesion cerrada"
	default:
		return "ERROR: Opcion no valida"
	}
}

func (manejador *ManejadorRed) AtenderCliente(conexion net.Conn) {
	defer conexion.Close()

	if atomic.LoadInt64(&manejador.conexionesActivas) >= manejador.maximoConexiones {
		fmt.Fprint(conexion, "ERROR: servidor lleno, intente mas tarde\n<FIN>")
		return
	}
	atomic.AddInt64(&manejador.conexionesActivas, 1)
	defer atomic.AddInt64(&manejador.conexionesActivas, -1)

	datosRecibidos := make([]byte, 1024)

	for {
		conexion.SetReadDeadline(time.Now().Add(manejador.tiempoInactividad))
		cantidadBytes, err := conexion.Read(datosRecibidos)
		if err != nil {
			fmt.Fprint(conexion, "ERROR: conexion cerrada por inactividad\n<FIN>")
			return
		}
		comando, cuenta, dato := separarSolicitud(string(datosRecibidos[:cantidadBytes]))
		respuesta := manejador.procesarSolicitud(comando, cuenta, dato)
		fmt.Fprint(conexion, respuesta+"\n<FIN>")
	}
}