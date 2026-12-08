package handler

import (
	"app-go/internal/config"
	"app-go/internal/middleware"
	"app-go/internal/modelo"
	"app-go/internal/repositorio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type Handler struct {
	Repo   *repositorio.RepositorioCorreo
	Config config.Config
	HTTP   *http.Client
}

func New(r *repositorio.RepositorioCorreo, c config.Config) *Handler {
	return &Handler{r, c, &http.Client{Timeout: 5 * time.Second}}
}
func (h *Handler) Router() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})
	protected := http.NewServeMux()
	protected.HandleFunc("POST /correos", h.enviar)
	protected.HandleFunc("GET /bandeja", h.bandeja)
	protected.HandleFunc("GET /enviados", h.enviados)
	protected.HandleFunc("GET /correos/{id}", h.leer)
	protected.HandleFunc("PATCH /correos/{id}/leido", h.marcar)
	protected.HandleFunc("DELETE /correos/{id}", h.eliminar)
	protected.HandleFunc("GET /estadisticas", h.stats)
	protected.HandleFunc("GET /usuarios", h.usuarios)
	protected.HandleFunc("POST /usuarios", h.usuarios)
	protected.HandleFunc("PATCH /usuarios/{id}", h.usuarios)
	protected.HandleFunc("DELETE /usuarios/{id}", h.usuarios)
	m.Handle("/", middleware.Auth(h.Config.JWTSecret, protected))
	return m
}
func write(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func body(r *http.Request, v any) error {
	d := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	d.DisallowUnknownFields()
	return d.Decode(v)
}
func (h *Handler) enviar(w http.ResponseWriter, r *http.Request) {
	c := middleware.Current(r)
	var in struct {
		DestinatarioID int    `json:"destinatario_id"`
		Destinatario   string `json:"destinatario"`
		Asunto         string `json:"asunto"`
		Contenido      string `json:"contenido"`
	}
	if body(r, &in) != nil || in.Asunto == "" || in.Contenido == "" || (in.Destinatario == "" && in.DestinatarioID == 0) {
		http.Error(w, "Destinatario, asunto y contenido son obligatorios", 400)
		return
	}
	if in.DestinatarioID == 0 {
		var id int
		err := h.authLookup(in.Destinatario, &id)
		if err != nil {
			http.Error(w, "Destinatario no registrado", 400)
			return
		}
		in.DestinatarioID = id
	}
	senderEmail := ""
	_ = h.authEmail(c.UserID, &senderEmail)
	msg := modelo.Correo{RemitenteID: c.UserID, Remitente: senderEmail, DestinatarioID: in.DestinatarioID, Destinatario: in.Destinatario, Asunto: strings.TrimSpace(in.Asunto), Contenido: strings.TrimSpace(in.Contenido)}
	if err := h.Repo.Guardar(msg); err != nil {
		http.Error(w, "No se pudo guardar el correo", 500)
		return
	}
	write(w, 201, map[string]string{"mensaje": "Correo enviado"})
}
func (h *Handler) authLookup(email string, id *int) error {
	var v struct {
		ID int `json:"id"`
	}
	e := h.proxy("GET", "/users/lookup?email="+url.QueryEscape(email), nil, &v)
	*id = v.ID
	return e
}
func (h *Handler) authEmail(id int, email *string) error {
	var v struct {
		Email string `json:"email"`
	}
	e := h.proxy("GET", "/users/"+strconv.Itoa(id), nil, &v)
	*email = v.Email
	return e
}
func (h *Handler) bandeja(w http.ResponseWriter, r *http.Request) {
	c := middleware.Current(r)
	out := []modelo.Correo{}
	for _, x := range h.Repo.Todos() {
		if x.DestinatarioID == c.UserID && !x.Eliminado {
			out = append(out, x)
		}
	}
	write(w, 200, h.filtrar(out, r))
}
func (h *Handler) enviados(w http.ResponseWriter, r *http.Request) {
	c := middleware.Current(r)
	out := []modelo.Correo{}
	for _, x := range h.Repo.Todos() {
		if x.RemitenteID == c.UserID && !x.Eliminado {
			out = append(out, x)
		}
	}
	write(w, 200, out)
}
func (h *Handler) leer(w http.ResponseWriter, r *http.Request) {
	c := middleware.Current(r)
	id, e := strconv.Atoi(r.PathValue("id"))
	if e != nil {
		http.Error(w, "ID inválido", 400)
		return
	}
	for _, x := range h.Repo.Todos() {
		if x.ID == id && !x.Eliminado {
			if x.DestinatarioID != c.UserID {
				http.Error(w, "Acceso denegado", 403)
				return
			}
			write(w, 200, x)
			return
		}
	}
	http.Error(w, "Correo no encontrado", 404)
}
func (h *Handler) marcar(w http.ResponseWriter, r *http.Request) {
	c := middleware.Current(r)
	id, e := strconv.Atoi(r.PathValue("id"))
	if e != nil {
		http.Error(w, "ID inválido", 400)
		return
	}
	e = h.Repo.Actualizar(id, func(x *modelo.Correo) error {
		if x.DestinatarioID != c.UserID || x.Eliminado {
			return fmt.Errorf("forbidden")
		}
		x.Leido = true
		return nil
	})
	if e != nil {
		if e.Error() == "forbidden" {
			http.Error(w, "Acceso denegado", 403)
		} else {
			http.Error(w, "Correo no encontrado", 404)
		}
		return
	}
	write(w, 200, map[string]string{"mensaje": "Correo marcado como leído"})
}
func (h *Handler) eliminar(w http.ResponseWriter, r *http.Request) {
	c := middleware.Current(r)
	id, e := strconv.Atoi(r.PathValue("id"))
	if e != nil {
		http.Error(w, "ID inválido", 400)
		return
	}
	e = h.Repo.Actualizar(id, func(x *modelo.Correo) error {
		if x.RemitenteID != c.UserID && x.DestinatarioID != c.UserID {
			return fmt.Errorf("forbidden")
		}
		x.Eliminado = true
		return nil
	})
	if e != nil {
		if e.Error() == "forbidden" {
			http.Error(w, "Acceso denegado", 403)
		} else {
			http.Error(w, "Correo no encontrado", 404)
		}
		return
	}
	write(w, 200, map[string]string{"mensaje": "Correo eliminado"})
}
func (h *Handler) stats(w http.ResponseWriter, r *http.Request) {
	c := middleware.Current(r)
	if c.Role != "admin" {
		http.Error(w, "Se requiere rol administrador", 403)
		return
	}
	s := modelo.Estadisticas{}
	for _, x := range h.Repo.Todos() {
		if !x.Eliminado {
			s.MensajesEnviados++
			if x.Leido {
				s.Leidos++
			} else {
				s.NoLeidos++
			}
		}
	}
	var users []modelo.Usuario
	_ = h.proxyAuth(r, "GET", "/admin/users", nil, &users)
	for _, u := range users {
		if u.Activo {
			s.UsuariosActivos++
		}
	}
	write(w, 200, s)
}
func (h *Handler) usuarios(w http.ResponseWriter, r *http.Request) {
	c := middleware.Current(r)
	if c.Role != "admin" {
		http.Error(w, "Se requiere rol administrador", 403)
		return
	}
	path := "/admin/users"
	if r.PathValue("id") != "" {
		path += "/" + r.PathValue("id")
	}
	var raw json.RawMessage
	if r.Body != nil {
		raw, _ = io.ReadAll(r.Body)
	}
	var out any
	method := r.Method
	if e := h.proxyAuth(r, method, path, raw, &out); e != nil {
		http.Error(w, "Error en servicio de usuarios: "+e.Error(), 502)
		return
	}
	write(w, 200, out)
}
func (h *Handler) proxyAuth(r *http.Request, method, path string, in any, out any) error {
	var b []byte
	var e error
	if in != nil {
		b, e = json.Marshal(in)
		if e != nil {
			return e
		}
	}
	req, e := http.NewRequest(method, strings.TrimRight(h.Config.AuthURL, "/")+path, bytes.NewReader(b))
	if e != nil {
		return e
	}
	req.Header.Set("Content-Type", "application/json")
	if token := r.Header.Get("Authorization"); token != "" {
		req.Header.Set("Authorization", token)
	}
	resp, e := h.HTTP.Do(req)
	if e != nil {
		return e
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		data, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(data))
	}
	if out != nil {
		return json.NewDecoder(resp.Body).Decode(out)
	}
	return nil
}

func (h *Handler) proxy(method, path string, in any, out any) error {
	var b []byte
	var e error
	if in != nil {
		b, e = json.Marshal(in)
		if e != nil {
			return e
		}
	}
	req, e := http.NewRequest(method, strings.TrimRight(h.Config.AuthURL, "/")+path, bytes.NewReader(b))
	if e != nil {
		return e
	}
	req.Header.Set("Content-Type", "application/json")
	resp, e := h.HTTP.Do(req)
	if e != nil {
		return e
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		data, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(data))
	}
	if out != nil {
		return json.NewDecoder(resp.Body).Decode(out)
	}
	return nil
}
func (h *Handler) filtrar(in []modelo.Correo, r *http.Request) []modelo.Correo {
	f := r.URL.Query()
	out := []modelo.Correo{}
	for _, x := range in {
		if v := f.Get("remitente"); v != "" && !strings.Contains(strings.ToLower(x.Remitente), strings.ToLower(v)) {
			continue
		}
		if v := f.Get("asunto"); v != "" && !strings.Contains(strings.ToLower(x.Asunto), strings.ToLower(v)) {
			continue
		}
		if v := f.Get("fecha"); v != "" && x.Fecha.Format("2006-01-02") != v {
			continue
		}
		if v := f.Get("leido"); v != "" && strconv.FormatBool(x.Leido) != v {
			continue
		}
		out = append(out, x)
	}
	return out
}
