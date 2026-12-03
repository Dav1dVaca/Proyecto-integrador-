package main

import (
	"fmt"
	"net"
	"os"

	"golang.org/x/term"
)

func pedirDato(pregunta string, valorPorDefecto string) string {
	var respuesta string
	fmt.Print(pregunta + " (Enter para " + valorPorDefecto + "): ")
	fmt.Scanln(&respuesta)
	if respuesta == "" {
		return valorPorDefecto
	}
	return respuesta
}

func terminaCon(texto string, final string) bool {
	if len(texto) < len(final) {
		return false
	}
	return texto[len(texto)-len(final):] == final
}

func enviarDatos(conexion net.Conn, solicitud string) (string, error) {
	_, err := fmt.Fprint(conexion, solicitud)
	if err != nil {
		return "", err
	}
	marcaFin := "\n<FIN>"
	respuesta := ""
	datosRecibidos := make([]byte, 1024)
	for !terminaCon(respuesta, marcaFin) {
		cantidadBytes, err := conexion.Read(datosRecibidos)
		if err != nil {
			return "", err
		}
		respuesta = respuesta + string(datosRecibidos[:cantidadBytes])
	}
	return respuesta[:len(respuesta)-len(marcaFin)], nil
}

func leerMensaje() string {
	texto := ""
	var letra rune
	for {
		_, err := fmt.Scanf("%c", &letra)
		if err != nil || letra == '\n' {
			return texto
		}
		if letra != '\r' {
			texto = texto + string(letra)
		}
	}
}

func main() {
	fmt.Println("CLIENTE DE CHAT")
	ip := pedirDato("Ingrese IP", "127.0.0.1")
	puerto := pedirDato("Ingrese Puerto", "9000")

	conexion, err := net.Dial("tcp", ip+":"+puerto)
	if err != nil {
		fmt.Println("Error al conectar con el servidor:", err)
		return
	}
	defer conexion.Close()

	cuentaActual := ""

	for {
		var cuentaIngresada string
		var opcion string
		var solicitud string

		if cuentaActual == "" {
			fmt.Print("\nUsuario (josue, david, adrian) o salir: ")
			fmt.Scanln(&cuentaIngresada)
			if cuentaIngresada == "salir" {
				return
			}
			fmt.Print("Contraseña: ")
			claveEnBytes, err := term.ReadPassword(int(os.Stdin.Fd()))
			fmt.Println()
			if err != nil {
				fmt.Println("ERROR: no se pudo leer la contraseña")
				continue
			}
			solicitud = "LOGIN|" + cuentaIngresada + "|" + string(claveEnBytes)
		} else {
			fmt.Println("\nMENU (" + cuentaActual + ")")
			fmt.Println("1. Enviar mensaje")
			fmt.Println("2. Ver historial")
			fmt.Println("3. Cerrar sesion")
			fmt.Println("4. Borrar historial (solo Administrador)")
			fmt.Print("Opcion: ")
			fmt.Scanln(&opcion)

			switch opcion {
			case "1":
				fmt.Print("Mensaje: ")
				solicitud = "ENVIAR|" + cuentaActual + "|" + leerMensaje()
			case "2":
				solicitud = "HISTORIAL|" + cuentaActual
			case "3":
				solicitud = "SALIR|" + cuentaActual
			case "4":
				solicitud = "BORRAR|" + cuentaActual
			default:
				fmt.Println("ERROR: Opcion no valida")
				continue
			}
		}

		respuesta, err := enviarDatos(conexion, solicitud)
		if err != nil {
			fmt.Println("Error de red:", err)
			return
		}
		fmt.Println(respuesta)

		if cuentaActual == "" && respuesta[:3] == "OK:" {
			cuentaActual = cuentaIngresada
		} else if opcion == "3" {
			cuentaActual = ""
		}
	}
}