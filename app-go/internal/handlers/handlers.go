package handlers

import (
	"chat/internal/services"
	"fmt"
	"net"
)

type ManejadorRed struct {
	servicio *services.ServicioChat
}

func NuevoManejadorRed(servicio *services.ServicioChat) *ManejadorRed {
	return &ManejadorRed{
		servicio: servicio,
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
	datosRecibidos := make([]byte, 1024)

	for {
		cantidadBytes, err := conexion.Read(datosRecibidos)
		if err != nil {
			return
		}
		comando, cuenta, dato := separarSolicitud(string(datosRecibidos[:cantidadBytes]))
		respuesta := manejador.procesarSolicitud(comando, cuenta, dato)
		fmt.Fprint(conexion, respuesta+"\n<FIN>")
	}
}