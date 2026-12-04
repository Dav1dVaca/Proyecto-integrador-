package main

import (
	"chat/internal/protocolo"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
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

func enviarSolicitud(escritor *json.Encoder, lector *json.Decoder, solicitud protocolo.Solicitud) (protocolo.Respuesta, error) {
	var respuesta protocolo.Respuesta
	err := escritor.Encode(solicitud)
	if err != nil {
		return respuesta, err
	}
	err = lector.Decode(&respuesta)
	return respuesta, err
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

	certificado, err := os.ReadFile("servidor.crt")
	if err != nil {
		fmt.Println("Error al leer el certificado:", err)
		return
	}
	confianza := x509.NewCertPool()
	confianza.AppendCertsFromPEM(certificado)

	conexion, err := tls.Dial("tcp", ip+":"+puerto, &tls.Config{RootCAs: confianza, ServerName: "varga-chat"})
	if err != nil {
		fmt.Println("Error al conectar con el servidor:", err)
		return
	}
	defer conexion.Close()
	escritor := json.NewEncoder(conexion)
	lector := json.NewDecoder(conexion)

	cuentaActual := ""

	for {
		var cuentaIngresada string
		var opcion string
		var solicitud protocolo.Solicitud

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
			solicitud = protocolo.Solicitud{Comando: "LOGIN", Cuenta: cuentaIngresada, Dato: string(claveEnBytes)}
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
				solicitud = protocolo.Solicitud{Comando: "ENVIAR", Dato: leerMensaje()}
			case "2":
				solicitud = protocolo.Solicitud{Comando: "HISTORIAL"}
			case "3":
				solicitud = protocolo.Solicitud{Comando: "SALIR"}
			case "4":
				solicitud = protocolo.Solicitud{Comando: "BORRAR"}
			default:
				fmt.Println("ERROR: Opcion no valida")
				continue
			}
		}

		respuesta, err := enviarSolicitud(escritor, lector, solicitud)
		if err != nil {
			fmt.Println("Error de red:", err)
			return
		}

		if !respuesta.Correcto {
			fmt.Println("ERROR: " + respuesta.Mensaje)
		} else {
			fmt.Println("OK: " + respuesta.Mensaje)
			if cuentaActual == "" {
				cuentaActual = cuentaIngresada
			} else if opcion == "3" {
				cuentaActual = ""
			}
		}
	}
}
