package middleware

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"testing"
	"time"
)

func TestParseToken(t *testing.T) {
	secret := "test-secret"
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	payload := base64.RawURLEncoding.EncodeToString([]byte(fmt.Sprintf(`{"user_id":7,"rol":"empleado","exp":%d}`, time.Now().Add(time.Minute).Unix())))
	m := hmac.New(sha256.New, []byte(secret))
	m.Write([]byte(header + "." + payload))
	token := header + "." + payload + "." + base64.RawURLEncoding.EncodeToString(m.Sum(nil))
	if _, ok := Parse(token, secret); !ok {
		t.Fatal("token válido rechazado")
	}
	if _, ok := Parse(token, "incorrecta"); ok {
		t.Fatal("token con clave incorrecta aceptado")
	}
}
