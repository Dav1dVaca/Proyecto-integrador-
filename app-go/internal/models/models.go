package models

import (
	"errors"
)

type Persona struct {
	nombre string
	sede   string
}

func NuevaPersona(nombre string, sede string) (*Persona, error) {
	if nombre == "" {
		return nil, errors.New("el nombre no puede estar vacio")
	}
	if sede == "" {
		return nil, errors.New("la sede no puede estar vacia")
	}
	return &Persona{
		nombre: nombre,
		sede:   sede,
	}, nil
}

func (persona *Persona) ObtenerNombre() string {
	return persona.nombre
}

func (persona *Persona) ObtenerSede() string {
	return persona.sede
}

type Usuario struct {
	Persona
	cuenta string
	rol    string
	activo bool
}

func NuevoUsuario(cuenta string, nombre string, sede string) (*Usuario, error) {
	if cuenta == "" {
		return nil, errors.New("el usuario no puede estar vacio")
	}
	nuevaPersona, err := NuevaPersona(nombre, sede)
	if err != nil {
		return nil, err
	}
	return &Usuario{
		Persona: *nuevaPersona,
		cuenta:  cuenta,
		rol:     "",
		activo:  false,
	}, nil
}

func (usuario *Usuario) ObtenerCuenta() string {
	return usuario.cuenta
}

func (usuario *Usuario) ObtenerRol() string {
	return usuario.rol
}

func (usuario *Usuario) CambiarRol(rol string) error {
	if rol == "" {
		return errors.New("el rol no puede estar vacio")
	}
	usuario.rol = rol
	return nil
}

func (usuario *Usuario) ObtenerActivo() bool {
	return usuario.activo
}

func (usuario *Usuario) CambiarActivo(estado bool) {
	usuario.activo = estado
}

type Mensaje struct {
	autor string
	sede  string
	texto string
}

func NuevoMensaje(autor string, sede string, texto string) (*Mensaje, error) {
	if autor == "" {
		return nil, errors.New("el autor no puede estar vacio")
	}
	if texto == "" {
		return nil, errors.New("el mensaje no puede estar vacio")
	}
	return &Mensaje{
		autor: autor,
		sede:  sede,
		texto: texto,
	}, nil
}

func (mensaje *Mensaje) Mostrar() string {
	return "[" + mensaje.sede + "] " + mensaje.autor + ": " + mensaje.texto
}
