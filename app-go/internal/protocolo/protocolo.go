package protocolo

type Solicitud struct {
	Comando string `json:"comando"`
	Cuenta  string `json:"cuenta"`
	Dato    string `json:"dato"`
}

type Respuesta struct {
	Correcto bool   `json:"correcto"`
	Mensaje  string `json:"mensaje"`
}
