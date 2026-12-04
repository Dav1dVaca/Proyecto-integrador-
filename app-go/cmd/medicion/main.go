package main

import (
	"chat/internal/protocolo"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"os"
	"time"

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

func medirSolicitud(escritor *json.Encoder, lector *json.Decoder, solicitud protocolo.Solicitud) (float64, bool, error) {
	inicio := time.Now()
	err := escritor.Encode(solicitud)
	if err != nil {
		return 0, false, err
	}
	var respuesta protocolo.Respuesta
	err = lector.Decode(&respuesta)
	if err != nil {
		return 0, false, err
	}
	milisegundos := float64(time.Since(inicio).Microseconds()) / 1000
	return milisegundos, respuesta.Correcto, nil
}

func main() {
	fmt.Println("MEDICION DE TIEMPOS DE RESPUESTA")
	ip := pedirDato("Ingrese IP", "127.0.0.1")
	puerto := pedirDato("Ingrese Puerto", "9000")
	sede := pedirDato("Sede desde donde se mide", "Quito")

	var cantidad int
	fmt.Print("Cantidad de repeticiones: ")
	fmt.Scanln(&cantidad)
	if cantidad <= 0 {
		fmt.Println("ERROR: la cantidad debe ser mayor que cero")
		return
	}

	var cuenta string
	fmt.Print("Usuario: ")
	fmt.Scanln(&cuenta)
	fmt.Print("Contraseña: ")
	claveEnBytes, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if err != nil {
		fmt.Println("ERROR: no se pudo leer la contraseña")
		return
	}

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

	archivo, err := os.Create("mediciones.csv")
	if err != nil {
		fmt.Println("Error al crear el archivo:", err)
		return
	}
	defer archivo.Close()
	fmt.Fprintln(archivo, "numero,sede,comando,milisegundos,correcto")

	milisegundos, correcto, err := medirSolicitud(escritor, lector, protocolo.Solicitud{Comando: "LOGIN", Cuenta: cuenta, Dato: string(claveEnBytes)})
	if err != nil || !correcto {
		fmt.Println("ERROR: no se pudo iniciar sesion, revise el usuario y la contraseña")
		return
	}
	fmt.Fprintf(archivo, "%d,%s,%s,%.3f,%t\n", 0, sede, "LOGIN", milisegundos, correcto)

	comandos := []string{"ENVIAR", "HISTORIAL"}
	for numero := 1; numero <= cantidad; numero++ {
		for _, comando := range comandos {
			solicitud := protocolo.Solicitud{Comando: comando, Dato: fmt.Sprintf("Mensaje de prueba %d", numero)}
			milisegundos, correcto, err := medirSolicitud(escritor, lector, solicitud)
			if err != nil {
				fmt.Println("Error de red:", err)
				return
			}
			fmt.Fprintf(archivo, "%d,%s,%s,%.3f,%t\n", numero, sede, comando, milisegundos, correcto)
		}
	}

	medirSolicitud(escritor, lector, protocolo.Solicitud{Comando: "SALIR"})
	fmt.Println("Listo: se guardaron", cantidad*2+1, "mediciones en mediciones.csv")
}
