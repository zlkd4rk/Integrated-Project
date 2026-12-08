package main

import (
	"app-go/internal/config"
	"app-go/internal/handler"
	"app-go/internal/repositorio"
	"log"
	"net/http"
)

func main() {
	c := config.Load()
	r, e := repositorio.Nuevo(c.DataFile)
	if e != nil {
		log.Fatal(e)
	}
	h := handler.New(r, c)
	log.Printf("Servidor escuchando en %s", c.ServerAddr)
	log.Fatal(http.ListenAndServe(c.ServerAddr, h.Router()))
}
