package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

var secretKey = []byte("clavedeprueba_hola1234567890")

type contextKey string
const userIDKey contextKey = "user_id"

type Correo struct {
	ID            int    `json:"id"`
	PropietarioID int    `json:"propietario_id"`
	Asunto        string `json:"asunto"`
	Contenido     string `json:"contenido"`
}

var correosDB = map[int]Correo{
	1: {ID: 1, PropietarioID: 1, Asunto: "Reporte Q3", Contenido: "Datos confidenciales del Usuario 1"},
	2: {ID: 2, PropietarioID: 2, Asunto: "Claves Admin", Contenido: "Datos confidenciales del Usuario 2"},
}

// Control C-01: Middleware de validación JWT
func authMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if !strings.HasPrefix(authHeader, "Bearer ") {
			http.Error(w, "Token requerido", http.StatusUnauthorized) // 401
			return
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
		token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("algoritmo inesperado")
			}
			return secretKey, nil
		})

		if err != nil || !token.Valid {
			http.Error(w, "Token inválido o expirado", http.StatusUnauthorized) // 401
			return
		}

		claims := token.Claims.(jwt.MapClaims)
		userID := int(claims["user_id"].(float64))

		ctx := context.WithValue(r.Context(), userIDKey, userID)
		next(w, r.WithContext(ctx))
	}
}

// Control C-03: Endpoint protegido con validación Anti-IDOR
func leerCorreoHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	correoID, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	correo, existe := correosDB[correoID]
	if !existe {
		http.Error(w, "Correo no encontrado", http.StatusNotFound)
		return
	}

	// Extraemos el user_id que inyectó el middleware
	userID := r.Context().Value(userIDKey).(int)

	// Validación de propietario (RF-SEC-02)
	if correo.PropietarioID != userID {
		http.Error(w, "Acceso denegado: este correo no te pertenece", http.StatusForbidden) // 403
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(correo)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /correo/{id}", authMiddleware(leerCorreoHandler))

	fmt.Println("Servidor Go corriendo en http://localhost:8080")
	http.ListenAndServe(":8080", mux)
}