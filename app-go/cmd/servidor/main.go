package main

import (
	"app-go/internal/config"
	"app-go/internal/gui"
	"app-go/internal/handler"
	"app-go/internal/repositorio"
	"log"
	"net/http"
)

func main() {
	c := config.Load()
	r, err := repositorio.Nuevo(c.DataFile)
	if err != nil {
		log.Fatal(err)
	}
	api := handler.New(r, c)
	mux := http.NewServeMux()
	mux.Handle("/app", gui.New(c).Handler())
	mux.Handle("/app/", gui.New(c).Handler())
	mux.Handle("/ui/auth/", gui.New(c).Handler())
	mux.Handle("/", api.Router())
	log.Printf("Servidor Go escuchando en %s", c.ServerAddr)
	log.Printf("Interfaz gráfica disponible en http://localhost%s/app", c.ServerAddr)
	log.Fatal(http.ListenAndServe(c.ServerAddr, mux))
}
