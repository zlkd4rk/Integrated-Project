package middleware

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type Claims struct {
	UserID int    `json:"user_id"`
	Role   string `json:"rol"`
	Exp    int64  `json:"exp"`
}
type ctxKey string

const userKey ctxKey = "user"

func Parse(token, secret string) (Claims, bool) {
	var c Claims
	p := strings.Split(token, ".")
	if len(p) != 3 {
		return c, false
	}
	m := hmac.New(sha256.New, []byte(secret))
	m.Write([]byte(p[0] + "." + p[1]))
	sig := base64.RawURLEncoding.EncodeToString(m.Sum(nil))
	if !hmac.Equal([]byte(sig), []byte(p[2])) {
		return c, false
	}
	b, e := base64.RawURLEncoding.DecodeString(p[1])
	if e != nil || json.Unmarshal(b, &c) != nil || c.UserID < 1 || c.Exp <= time.Now().Unix() {
		return c, false
	}
	return c, true
}
func Auth(secret string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := strings.TrimSpace(r.Header.Get("Authorization"))
		if !strings.HasPrefix(h, "Bearer ") {
			http.Error(w, "Token requerido", 401)
			return
		}
		c, ok := Parse(strings.TrimPrefix(h, "Bearer "), secret)
		if !ok {
			http.Error(w, "Token inválido o expirado", 401)
			return
		}
		ctx := context.WithValue(r.Context(), userKey, c)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
func Current(r *http.Request) Claims { c, _ := r.Context().Value(userKey).(Claims); return c }
func Admin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if Current(r).Role != "admin" {
			http.Error(w, "Se requiere rol administrador", 403)
			return
		}
		next.ServeHTTP(w, r)
	})
}

var _ = strconv.Itoa
