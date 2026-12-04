package main

import (
	"chat/internal/handlers"
	"chat/internal/services"
	"chat/internal/storage"
	"crypto/tls"
	"fmt"
	"time"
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

func main() {
	fmt.Println("SERVIDOR DE CHAT")
	ip := pedirDato("Ingrese IP", "127.0.0.1")
	puerto := pedirDato("Ingrese Puerto", "9000")
	direccionFastAPI := pedirDato("Ingrese direccion de FastAPI", "127.0.0.1:8000")

	certificado, err := tls.LoadX509KeyPair("servidor.crt", "servidor.key")
	if err != nil {
		fmt.Println("Error al cargar el certificado:", err)
		return
	}

	direccion := ip + ":" + puerto
	escucha, err := tls.Listen("tcp", direccion, &tls.Config{Certificates: []tls.Certificate{certificado}})
	if err != nil {
		fmt.Println("Error al iniciar servidor:", err)
		return
	}
	defer escucha.Close()

	fmt.Println("Servidor activo en", direccion)

	almacenamiento := storage.NuevoAlmacenamiento()
	autenticador := services.NuevoAutenticadorFastAPI(direccionFastAPI)
	servicio := services.NuevoServicioChat(almacenamiento, autenticador)
	manejador := handlers.NuevoManejadorRed(servicio, 20, 5*time.Minute)

	for {
		conexion, err := escucha.Accept()
		if err != nil {
			fmt.Println("Error de conexion:", err)
			continue
		}
		fmt.Println("Cliente conectado")
		go manejador.AtenderCliente(conexion)
	}
}
