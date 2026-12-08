package repositorio

import (
	"app-go/internal/modelo"
	"path/filepath"
	"testing"
)

func TestGuardarPersisteCorreo(t *testing.T) {
	p := filepath.Join(t.TempDir(), "correos.json")
	r, e := Nuevo(p)
	if e != nil {
		t.Fatal(e)
	}
	if e = r.Guardar(modelo.Correo{RemitenteID: 1, DestinatarioID: 2, Asunto: "Prueba", Contenido: "Contenido"}); e != nil {
		t.Fatal(e)
	}
	r2, e := Nuevo(p)
	if e != nil {
		t.Fatal(e)
	}
	a := r2.Todos()
	if len(a) != 1 || a[0].ID != 1 {
		t.Fatalf("persistencia incorrecta: %+v", a)
	}
}
func TestActualizar(t *testing.T) {
	r, e := Nuevo(filepath.Join(t.TempDir(), "correos.json"))
	if e != nil {
		t.Fatal(e)
	}
	_ = r.Guardar(modelo.Correo{RemitenteID: 1, DestinatarioID: 2})
	if e = r.Actualizar(1, func(c *modelo.Correo) error { c.Leido = true; return nil }); e != nil {
		t.Fatal(e)
	}
	if !r.Todos()[0].Leido {
		t.Fatal("se esperaba correo leído")
	}
}
