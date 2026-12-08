package modelo

import "time"

type Correo struct {
	ID             int       `json:"id"`
	RemitenteID    int       `json:"remitente_id"`
	Remitente      string    `json:"remitente"`
	DestinatarioID int       `json:"destinatario_id"`
	Destinatario   string    `json:"destinatario"`
	Asunto         string    `json:"asunto"`
	Contenido      string    `json:"contenido"`
	Fecha          time.Time `json:"fecha"`
	Leido          bool      `json:"leido"`
	Eliminado      bool      `json:"eliminado"`
}
type Usuario struct {
	ID     int    `json:"id"`
	Nombre string `json:"nombre"`
	Email  string `json:"email"`
	Rol    string `json:"rol"`
	Activo bool   `json:"activo"`
}
type FiltroCorreo struct {
	Remitente string `json:"remitente"`
	Asunto    string `json:"asunto"`
	Fecha     string `json:"fecha"`
	Leido     *bool  `json:"leido"`
}
type Estadisticas struct {
	MensajesEnviados int `json:"mensajes_enviados"`
	UsuariosActivos  int `json:"usuarios_activos"`
	Leidos           int `json:"leidos"`
	NoLeidos         int `json:"no_leidos"`
}
