package services

import (
	"encoding/json"
	"errors"
	"io/ioutil"
	"net/http"
	"strings"
)

type Autenticador interface {
	Verificar(cuenta string, clave string) (string, error)
}

type AutenticadorFastAPI struct {
	direccion string
}

type datosLogin struct {
	Usuario string `json:"usuario"`
	Clave   string `json:"clave"`
}

type respuestaLogin struct {
	Rol string `json:"rol"`
}

func NuevoAutenticadorFastAPI(direccion string) *AutenticadorFastAPI {
	return &AutenticadorFastAPI{
		direccion: direccion,
	}
}

func (autenticador *AutenticadorFastAPI) Verificar(cuenta string, clave string) (string, error) {
	datosJSON, err := json.Marshal(datosLogin{Usuario: cuenta, Clave: clave})
	if err != nil {
		return "", err
	}

	respuesta, err := http.Post("http://"+autenticador.direccion+"/login", "application/json", strings.NewReader(string(datosJSON)))
	if err != nil {
		return "", errors.New("el servicio de autenticacion no responde")
	}
	defer respuesta.Body.Close()

	switch respuesta.StatusCode {
	case 200:
		cuerpo, err := ioutil.ReadAll(respuesta.Body)
		if err != nil {
			return "", err
		}
		var resultado respuestaLogin
		err = json.Unmarshal(cuerpo, &resultado)
		if err != nil {
			return "", err
		}
		return resultado.Rol, nil
	case 401:
		return "", errors.New("credenciales invalidas")
	case 429:
		return "", errors.New("demasiados intentos fallidos, espere un minuto")
	default:
		return "", errors.New("no se pudo iniciar sesion")
	}
}
