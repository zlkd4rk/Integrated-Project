package main

import (
	"app-go/internal/cliente"
	"app-go/internal/interfaz"
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

func main() {
	auth := env("AUTH_URL", "http://127.0.0.1:8000")
	api := env("SERVER_URL", "http://127.0.0.1:8080")
	in := bufio.NewReader(os.Stdin)
	for {
		fmt.Println("\nSISTEMA DE CORREOS INTERNOS\n1 Iniciar sesión\n0 Salir")
		fmt.Print("Opción: ")
		op, _ := in.ReadString('\n')
		if strings.TrimSpace(op) == "0" {
			return
		}
		if strings.TrimSpace(op) != "1" {
			fmt.Println("Opción inválida")
			continue
		}
		email := read(in, "Correo: ")
		password := read(in, "Contraseña: ")
		var challenge struct {
			ChallengeID string `json:"challenge_id"`
		}
		if e := post(auth+"/login", map[string]string{"email": email, "password": password}, &challenge); e != nil {
			fmt.Println("No se pudo iniciar sesión:", e)
			continue
		}
		code := read(in, "Código de seis dígitos enviado al correo: ")
		var result struct {
			AccessToken string `json:"access_token"`
		}
		if e := post(auth+"/verify-otp", map[string]string{"challenge_id": challenge.ChallengeID, "code": code}, &result); e != nil {
			fmt.Println("Verificación rechazada:", e)
			continue
		}
		c := cliente.Nuevo(api)
		c.Token = result.AccessToken
		interfaz.New(c).Run()
	}
}
func env(k, d string) string {
	if x := os.Getenv(k); x != "" {
		return x
	}
	return d
}
func read(r *bufio.Reader, p string) string {
	fmt.Print(p)
	s, _ := r.ReadString('\n')
	return strings.TrimSpace(s)
}
func post(url string, in, out any) error {
	b, _ := json.Marshal(in)
	c := http.Client{Timeout: 6 * time.Second}
	r, e := c.Post(url, "application/json", bytes.NewReader(b))
	if e != nil {
		return e
	}
	defer r.Body.Close()
	if r.StatusCode >= 300 {
		var x map[string]any
		_ = json.NewDecoder(r.Body).Decode(&x)
		return fmt.Errorf("HTTP %d: %v", r.StatusCode, x)
	}
	return json.NewDecoder(r.Body).Decode(out)
}
