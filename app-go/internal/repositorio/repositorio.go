package repositorio

import (
	"app-go/internal/modelo"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Almacenamiento interface{ Ejecutar(string) error }
type Estado struct {
	Correos []modelo.Correo `json:"correos"`
	NextID  int             `json:"next_id"`
}
type RepositorioCorreo struct {
	mu     sync.Mutex
	ruta   string
	estado Estado
}

func Nuevo(ruta string) (*RepositorioCorreo, error) {
	r := &RepositorioCorreo{ruta: ruta, estado: Estado{NextID: 1}}
	if err := os.MkdirAll(filepath.Dir(ruta), 0755); err != nil {
		return nil, err
	}
	b, e := os.ReadFile(ruta)
	if e == nil {
		if err := json.Unmarshal(b, &r.estado); err != nil {
			return nil, err
		}
		if r.estado.NextID < 1 {
			r.estado.NextID = 1
		}
	} else if !errors.Is(e, os.ErrNotExist) {
		return nil, e
	}
	return r, nil
}
func (r *RepositorioCorreo) Ejecutar(q string) error { return nil }
func (r *RepositorioCorreo) persistir() error {
	b, e := json.MarshalIndent(r.estado, "", "  ")
	if e != nil {
		return e
	}
	tmp := r.ruta + ".tmp"
	if e = os.WriteFile(tmp, b, 0600); e != nil {
		return e
	}
	return os.Rename(tmp, r.ruta)
}
func (r *RepositorioCorreo) Guardar(c modelo.Correo) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	c.ID = r.estado.NextID
	r.estado.NextID++
	if c.Fecha.IsZero() {
		c.Fecha = time.Now()
	}
	r.estado.Correos = append(r.estado.Correos, c)
	return r.persistir()
}
func (r *RepositorioCorreo) Todos() []modelo.Correo {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]modelo.Correo, len(r.estado.Correos))
	copy(out, r.estado.Correos)
	return out
}
func (r *RepositorioCorreo) Actualizar(id int, fn func(*modelo.Correo) error) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := range r.estado.Correos {
		if r.estado.Correos[i].ID == id {
			returnErr := fn(&r.estado.Correos[i])
			if returnErr != nil {
				return returnErr
			}
			return r.persistir()
		}
	}
	return os.ErrNotExist
}
