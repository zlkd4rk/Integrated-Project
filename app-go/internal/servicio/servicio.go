package servicio

import (
	"app-go/internal/modelo"
	"errors"
	"strings"
)

func ValidarCorreo(c modelo.Correo) error {
	if c.DestinatarioID < 1 {
		return errors.New("destinatario inválido")
	}
	if strings.TrimSpace(c.Asunto) == "" || strings.TrimSpace(c.Contenido) == "" {
		return errors.New("asunto y contenido son obligatorios")
	}
	return nil
}
