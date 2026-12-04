package services

import (
	"chat/internal/models"
	"chat/internal/storage"
	"errors"
)

type ServicioChat struct {
	almacenamiento *storage.Almacenamiento
	autenticador   Autenticador
}

func NuevoServicioChat(almacenamiento *storage.Almacenamiento, autenticador Autenticador) *ServicioChat {
	return &ServicioChat{
		almacenamiento: almacenamiento,
		autenticador:   autenticador,
	}
}

func (servicio *ServicioChat) IniciarSesion(cuenta string, clave string) (*models.Usuario, error) {
	usuarioEncontrado, err := servicio.almacenamiento.BuscarUsuario(cuenta)
	if err != nil {
		return nil, err
	}
	if clave == "" {
		return nil, errors.New("la contraseña no puede estar vacia")
	}
	rol, err := servicio.autenticador.Verificar(cuenta, clave)
	if err != nil {
		return nil, err
	}
	if usuarioEncontrado.ObtenerActivo() {
		return nil, errors.New("el usuario ya tiene una sesion activa")
	}
	err = usuarioEncontrado.CambiarRol(rol)
	if err != nil {
		return nil, err
	}
	usuarioEncontrado.CambiarActivo(true)
	return usuarioEncontrado, nil
}

func (servicio *ServicioChat) CerrarSesion(cuenta string) error {
	usuarioEncontrado, err := servicio.almacenamiento.BuscarUsuario(cuenta)
	if err != nil {
		return err
	}
	usuarioEncontrado.CambiarActivo(false)
	return nil
}

func (servicio *ServicioChat) buscarUsuarioActivo(cuenta string) (*models.Usuario, error) {
	usuarioEncontrado, err := servicio.almacenamiento.BuscarUsuario(cuenta)
	if err != nil {
		return nil, err
	}
	if !usuarioEncontrado.ObtenerActivo() {
		return nil, errors.New("el usuario no tiene sesion activa")
	}
	return usuarioEncontrado, nil
}

func (servicio *ServicioChat) EnviarMensaje(cuenta string, texto string) (*models.Mensaje, error) {
	usuarioEncontrado, err := servicio.buscarUsuarioActivo(cuenta)
	if err != nil {
		return nil, err
	}
	return servicio.almacenamiento.GuardarMensaje(usuarioEncontrado.ObtenerNombre(), usuarioEncontrado.ObtenerSede(), texto)
}

func (servicio *ServicioChat) ConsultarHistorial(cuenta string) (string, error) {
	_, err := servicio.buscarUsuarioActivo(cuenta)
	if err != nil {
		return "", err
	}
	listaMensajes := servicio.almacenamiento.ObtenerHistorial()
	if len(listaMensajes) == 0 {
		return "No hay mensajes en el historial.", nil
	}
	textoHistorial := "HISTORIAL DE MENSAJES:"
	for _, mensajeActual := range listaMensajes {
		textoHistorial = textoHistorial + "\n" + mensajeActual.Mostrar()
	}
	return textoHistorial, nil
}

func (servicio *ServicioChat) BorrarHistorial(cuenta string) error {
	usuarioEncontrado, err := servicio.buscarUsuarioActivo(cuenta)
	if err != nil {
		return err
	}
	if usuarioEncontrado.ObtenerRol() != "Administrador" {
		return errors.New("acceso denegado para su rol")
	}
	servicio.almacenamiento.BorrarHistorial()
	return nil
}
